# w-world-address-bar-verbs-v4 — S10c sprint plan

## 0. Scope and outcome

Row 243, iteration 454. Design r1 with its r2 quorum verdict (PROCEED 3/3) stays in force and is not reopened. This plan is the runner's read-back of the linked V3 finish card that S10b issues, the F6 pre-dispatch fence, and the one durable outcome a verified read-back writes, together with every finding iteration 453's judge carried. Every fixture is local: stores from the real migrations under `t.TempDir()`, the repo's test SSH signer (`approvaltest.NewSigner(54)`, the route test's enrolled `finish-operator-fixture` key), V3 bytes from `approval.CanonicalVerb` through the runner's own freeze, the key's confirmation POSTed to `/surface/confirm/<id>` on an `httptest` server over the daemon's real mux (the same server serves the world decision objects the runner reads back), real `git` on temporary repositories with a bare local remote, a FAKE `gh` and the existing fake agent child. Nothing reaches GitHub, pushes, labels, opens a PR, records, detaches, revokes, enrols a real key or touches a real store.

**Outcome B.** S10c lands **M1 + M2** (735 changed lines under `cmd host docs app`; cap 1,400). The remainder is **S10d** (§8): the linked card in Chrome as the second key gesture on the one stable action URL, with expiry. It is not compiled here.

- **M1 — the carried findings (88 lines).**
  - `m3-link-err` (judge-453 r2 item 4) is closed **structurally and by a row**. `putFinishCard` now reads the link receipt back in its own writer (`OperatorFinishCard` at the linked CAS) and puts *that* receipt's row, so a put without a landed link is impossible. The new row `card/link-conflict` forces a link-only failure through an existing seam (a concurrent writer moves the action's generation while the runner fetches the report during the freeze), so the link refuses with `ErrOperatorConflict` while the put could otherwise succeed. `m3-link-err` is **KILLED** there; its sibling (`s10c-put-read-err`) is measured alone and as a double (§5.3).
  - **Protected** (judge-453 r1 N4 / r2 item 5): `card/protected-freeze` drives `freezeFinishCard` on the committed action with a manifest naming a protected path. The row fails if the card's `Protected` field, its prompt or its body drops or alters it (`s10c-protected-prompt`, `s10c-protected-body` KILLED). No claim admits such a manifest (`operator_finish_runner.go:282`), so this is the only reachable fixture; it writes nothing.
  - **Schema-9 put** (judge-453 r2 item 3, UNMEASURED): `TestOperatorFinishLinkedCardSchema9` now puts two requests for one episode on a real schema-9 store through `PutVerbRequest`'s `c.version >= 10` guard and pins V3's standalone S3 (the older one is superseded). `s10c-guard-v9` (`>= 9`) is KILLED there.
  - **Second runner process** (judge-453 r2 item 2): stays **UNMEASURED by a real second OS process**, for the reasons and with the bound in §1.5.
- **M2 — read-back, F6 and the durable outcome, together (657 lines).**
  - **The durable outcome is (i), the push reservation** (§1.5, decided first with evidence). `ReserveOperatorFinishPush` is one store transaction under the episode lock: the awaiting action at its CAS, under its recorded owner, whose `v3-card` receipt is exactly the frozen card and whose V3 row holds that card's own bytes, digest, challenge and expiry, approved by the named key with the named decision, gets its one `push` step in phase `reserved` (identity `<request>@<decision>`), and its generation advances. Schema 10 already has the `push` step kind; no migration.
  - **Read-back** (`readBackFinishCard`): on an awaiting action whose linked row was approved, the runner calls `pollVerbRequest` with a `verbOwn` built only from `OperatorFinishCard` (never the served row), which runs `authority.RecheckVerb` against the current enrolled key, then `readBackFinishDecision` over the card's own scope text. It never calls `finishReusableApproval`.
  - **F6** (`finishPreDispatchFence`), in the same turn and immediately before the reservation, under the episode lock: the worktree's remote, its branch, HEAD equal to the card's commit, HEAD's subject equal to the card's title, and the body recomputed from the journal, start and live report equal to the card's body. A change keeps the commit, admits nothing and asks for fresh review.
  - **Once:** the selector `NextOperatorFinishCard` offers an approved card for read-back only until its push is reserved, so the read-back never re-runs once its outcome is durable (`readback/once`).
  - The action card and `finish-status` print the verified state; QUICKSTART gains it as a printed line, run exactly as printed.
- **Why stop at M2.** The Chrome second gesture needs a finish flow in the live-Chrome harness (today it drives only a start, `operator_browser_chrome_test.go`), a confirm link on the action card (`card.js` and a status field, asset-hash and CSP covered) and judge-447 C-01's on-page form. It is independently useful only as a browser surface over M2's read-back, and it is the riskiest piece to compile in one slot. §8 sizes it from this sprint's measured rates.

S10c stops before every remote write. There is no new production caller of `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR, the finish record, detach or revoke (§1.4, base vs head with a firing positive control). The push reservation is local and durable; S11 is the first sprint that may act on it.

## 1. Measurements

### 1.1 Base and provenance

- Base `d32a3bf96647c206f91250048ec957af2a822baa` (origin/dev). Re-measured by this planner: `fb2d1a1c` (the S10b merge) is an ancestor (`git merge-base --is-ancestor fb2d1a1c d32a3bf9` rc 0), and `git diff --stat fb2d1a1c d32a3bf9 -- cmd host docs app` is **empty** (0 lines). The later commits are the iteration-453 record.
- The sprint worktree `/Users/voightkampff/dev/sunholo-data/.wt-world-iter454-row243-v4s10c` was clean at `d32a3bf9`. This planner wrote only the two plan files there. No git write anywhere.
- Every stage is a `git archive d32a3bf9` export under `$S/st-M1` and `$S/st-M2` with cumulative changes; `$S/base-tree` is the pristine export.
- Iteration 453's scratch was read only. `bounded.py`, `failset.py` and `mkpatch.py` are byte-for-byte copies. `mutate.py` now classifies a mutant that does not compile as `INSTRUMENT-FAILURE` (it said `NOT-A-MUTANT`), per this iteration's instrument rule. `named-mutants.sh` gains milestone-only ids (`M1-only`, `M2-only`) and compares the private copy with a hash list of the tree taken at the end, both written to the log directory. The other tools are re-based for this sprint's files and selectors.
- The controller's pristine base fail sets are complete: `baseline.done` ends `ALL_DONE for d32a3bf96647c206f91250048ec957af2a822baa`. Base fail sets: cmd-plain 11 (the row-271 e2e tests), daemon-plain 3, daemon-race 4 (the three SeTools reds plus `TestSeToolsRunBenchmarkTasksEndToEnd`), every other leg 0.

### 1.2 Size and cut

| Milestone | Cumulative added | Cumulative deleted | Cumulative changed | Increment |
|---|---:|---:|---:|---:|
| M1 carried findings | 78 | 10 | 88 | 88 |
| M2 read-back + F6 + push reservation | 705 | 30 | 735 | 657 |
| S10d (not compiled, §8) | — | — | — | estimate ≈ 330 |

- Measure: `git diff -M --numstat d32a3bf96647c206f91250048ec957af2a822baa HEAD -- cmd host docs app`. No renames. M2's increment is its own patch against M1; the cumulative count is base-relative and lower by the lines M2 rewrites in M1's own hunks.
- Production (non-test) lines, cumulative after M2: 250 changed lines in non-test Go. The rest are tests and the QUICKSTART addition.
- Expected after the M1 commit:

````text numstat-M1
13	9	cmd/ailang-worldd/operator_finish_card.go
51	0	cmd/ailang-worldd/operator_finish_issue_test.go
6	1	cmd/ailang-worldd/operator_finish_route_test.go
8	0	host/store/operator_finish_card_test.go
````

- Expected after the M2 commit (cumulative, base-relative):

````text numstat-M2
38	14	cmd/ailang-worldd/operator_finish_card.go
55	3	cmd/ailang-worldd/operator_finish_issue_test.go
119	0	cmd/ailang-worldd/operator_finish_readback.go
248	0	cmd/ailang-worldd/operator_finish_readback_test.go
20	1	cmd/ailang-worldd/operator_finish_route_test.go
4	2	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_runner.go
19	4	docs/QUICKSTART.md
4	1	host/daemon/surface_operator_read.go
4	1	host/store/operator_finish.go
58	3	host/store/operator_finish_card.go
8	0	host/store/operator_finish_card_test.go
127	0	host/store/operator_finish_push_test.go
````

- Unfiltered sum with the two plan files committed as new files: **4297** (735 product + 3111 plan + 451 JSON lines, all additions).

### 1.3 Baseline, race budgets and timings

- **Primary base.** The controller's pristine TEXT fail sets in `$STATE/base` (complete, `ALL_DONE for d32a3bf9…`): cmd-plain 11, daemon-plain 3, daemon-race 4, every other leg 0. `outside.sh whole` records its own skip-11 cmd race on `$S/base-tree` before it compares, because the base records cmd plain only.
- **Paired `-race` readings** (`accept.sh … outside-race`, inside `outside.sh <M> focused`). Each reading runs the base tree, then the stage, on the same named tests (cmd: `TestOperatorFinishRouteWorker|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness|TestOperatorFinishAuth` with the 11-test skip; daemon: `TestOperatorFinishLinkedCard` and `DAEMON_STEM`); the verdict is the minimum added total over three readings, and a test absent from the base counts its whole stage time. The rig was loaded by this planner's concurrent mutant ledger (load per reading below). Per-test lines are in each log's `legs.txt`.
- M2 (`accept.M2.outside-race.tXTv7T`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=0.00s base_load=[6.96 9.29 8.49] stage_load=[7.02 9.04 8.43]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=0.15s base_load=[7.24 8.88 8.39] stage_load=[6.86 8.63 8.32]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=2.16s base_load=[5.84 8.26 8.19] stage_load=[5.58 8.04 8.11]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.00s cap=15s readings=0.00,0.15,2.16`
  - `RACE_READING host/daemon reading=1 added=0.00s base_load=[5.30 7.78 8.02] stage_load=[5.38 7.68 7.98]`
  - `RACE_READING host/daemon reading=2 added=0.05s base_load=[5.40 7.61 7.95] stage_load=[6.10 7.68 7.97]`
  - `RACE_READING host/daemon reading=3 added=0.20s base_load=[6.25 7.69 7.97] stage_load=[6.29 7.65 7.95]`
  - `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.00,0.05,0.20`
- M1 (`accept.M1.outside-race.7ebkDr`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=1.03s base_load=[6.75 9.29 9.05] stage_load=[5.69 8.88 8.91]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=1.82s base_load=[4.86 8.38 8.72] stage_load=[4.44 8.00 8.57]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=0.00s base_load=[4.32 7.74 8.47] stage_load=[4.92 7.60 8.40]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.00s cap=15s readings=1.03,1.82,0.00`
  - `RACE_READING host/daemon reading=1 added=0.34s base_load=[4.66 7.36 8.29] stage_load=[4.78 7.30 8.26]`
  - `RACE_READING host/daemon reading=2 added=0.93s base_load=[4.66 7.19 8.21] stage_load=[4.25 7.02 8.14]`
  - `RACE_READING host/daemon reading=3 added=0.00s base_load=[4.39 7.00 8.12] stage_load=[4.41 6.92 8.08]`
  - `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.34,0.93,0.00`
- **New or changed tests with measured `-race` seconds.** S10c adds no new top-level test function in `cmd/ailang-worldd` or `host/daemon`: every new cmd row is a subtest of `TestOperatorFinishRouteWorker` (`card/link-conflict`, `card/protected-freeze`, the 24 `readback/*` rows), and no daemon test changes.
  - `TestOperatorFinishRouteWorker` M2: stage 13.92/13.21/13.51 s vs base 16.15/13.69/11.81 s (readings 1/2/3); minimum stage minus minimum base = **+1.40 s** (13.21 − 11.81). M1: stage 11.13/11.30/11.02 s vs base 10.86/10.90/11.72 s, **+0.16 s** by minima.
  - `TestOperatorFinishLinkedCard` (daemon, unchanged): M2 1.41/1.45/1.40 s vs 1.51/1.45/1.41 s.
  - `host/store`: the new `TestOperatorFinishPushReservation` and the changed schema-9 test are in the store race leg (`LEG store-race OK`, 8–10 s for the whole selector).
- **Totals.** By the minimum-reading rule: cmd **+0.00 s** (M2 readings 0.00, 0.15, 2.16; M1 1.03, 1.82, 0.00; cap 15 s) and daemon **+0.00 s** (M2 0.00, 0.05, 0.20; M1 0.34, 0.93, 0.00; cap 12 s). The most conservative reading is cmd +2.16 s and daemon +0.93 s, both far inside the caps. Whole-package race at S10b's merge was cmd 302.7 s and daemon 372.3 s on GitHub; S10c adds one subtest family of ≈ 2 s. **PENDING — controller to measure:** `/bin/bash $S/outside.sh $S/st-M2 M2 whole` (whole cmd/daemon/store/verifygate/broker/surfacepage TEXT fail-set compares and the 900 s race bound).
- **Chrome walkthrough.** M2 changes no browser input (no `app/`, `host/surfacepage` or start-path file). Eight paired runs on the loaded rig (`$S/chrome-M2.out`, load 9–17): `st-M2` **6/8 PASS** (6.99, 7.38, 7.61, 8.10, 8.52, 10.68 s); base **7/8 PASS** (6.83, 6.87, 7.19, 7.41, 7.46, 8.83, 9.43 s). Every failure, on the stage (twice, load 13–17) **and on the base** (once, load 10.5), is the same step: the walkthrough's first bar entry (`operator_browser_chrome_test.go:224`, `driver waitFor: timed out waiting for … 'terminal'`), which reads `/surface/verb.json` before any runner tick or finish code runs. So it is a load-sensitive step of the existing test, not S10c. Added seconds on passing runs, by minima: **+0.16 s** (6.99 vs 6.83). **PENDING — controller to measure on a quiet rig:** `/bin/bash $S/outside.sh $S/st-M2 M2 chrome`.
- **No new test depends on wall time.** The read-back rows use the injected `f.now` clock (`at(…)`): the confirmation at `CreatedAt+10`, refusals at `CreatedAt+20`, the reservation at `ExpiresAt-1`, expiry at `ExpiresAt`. No sleep, no `time.After`; the daemon's confirm route uses the rig's `ApprovalClock` (`f.src.clock`).

### 1.4 Production callers

`callers.sh` (§6) re-measured every row on the base export and on each stage, and printed `CALLER_CENSUS_CONTROL injected=1` (one injected `PutVerbRequest` line in a scratch tree moves the count by exactly one) and the hook control (`+var testSeam = func() {}` counts 1).

| Census row (non-test Go call sites; `func` and comment lines excluded) | Pattern | Base | M1 | M2 | Note |
|---|---|---:|---:|---:|---|
| `request` | `\.RequestOperatorAction\(` | 1 | 1 | 1 |  |
| `judge` | `\.JudgeOperatorAction\(` | 1 | 1 | 1 |  |
| `store-confirm` | `db\.ConfirmOperatorAction\(\|\.ConfirmOperatorAction\(ctx` | 1 | 1 | 1 |  |
| `claim` | `\.ClaimOperatorAction\(` | 2 | 2 | 2 |  |
| `private-entry` | `runEpisodeFinishWithPrep\(` | 1 | 1 | 1 |  |
| `local-commit` | `(\.git\|in\.git)\.commit\(` | 1 | 1 | 1 |  |
| `attended-commit` | `worktree\.CommitWithCommitter\(` | 1 | 1 | 1 |  |
| `worktree-push` | `worktree\.Push\(` | 1 | 1 | 1 |  |
| `dispatch-push` | `seam\.Push\(` | 1 | 1 | 1 |  |
| `dispatch-label` | `seam\.CreateLabel\(` | 1 | 1 | 1 |  |
| `dispatch-view-pr` | `seam\.ViewPR\(` | 1 | 1 | 1 |  |
| `dispatch-create-pr` | `seam\.CreatePR\(` | 1 | 1 | 1 |  |
| `finish-record` | `Phase: "record"` | 1 | 1 | 1 |  |
| `finish-detach` | `finishDetach\(` | 2 | 2 | 2 |  |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 |  |
| `v3-put` | `\.PutVerbRequest\(` | 2 | 2 | 2 | unchanged (the one runner site is `putFinishCard`) |
| `v3-consume` | `\.ConsumeVerbRequest\b` | 1 | 1 | 1 |  |
| `card-live-read` | `\.OperatorCardLive\(` | 1 | 1 | 1 |  |
| `card-live-guard` | `operatorCardLive\(` | 3 | 3 | 3 |  |
| `card-link` | `\.LinkOperatorFinishCard\(` | 1 | 1 | 1 |  |
| `card-read` | `\.OperatorFinishCard\(` | 1 | 1 | 2 | M2: `issueFinishCard` awaiting branch pre-read (read-back dispatch); M1 moves the re-put read into `putFinishCard` |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 |  |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 |  |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 |  |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 |  |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 | unchanged: the runner never calls it |
| `poll-verb` | `pollVerbRequest\(` | 1 | 1 | 2 | +1 `readBackFinishCard` |
| `recheck-verb` | `authority\.RecheckVerb\(` | 1 | 1 | 1 | one site; the runner reaches it through `pollVerbRequest` |
| `decision-read-back` | `readBackFinishDecision\(` | 1 | 1 | 2 | +1 `readBackFinishCard` |
| `live-runner` | `liveRunner\(` | 2 | 2 | 3 | +1 the reservation writer |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 0 | 0 | 1 | NEW durable outcome (`readBackFinishCard`) |
| `read-back-turn` | `readBackFinishCard\(` | 0 | 0 | 1 | `issueFinishCard` |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 0 | 0 | 1 | `readBackFinishCard` |
| `production-test-hooks` | `hook fields` | — | 0 | 0 |  |
| subprocess and context-root sites (`exec.Command*`, `.RunIsolated`, `context.Background/TODO/WithoutCancel`) | — | 90 | 90 (identical list) | 90 (identical list) | |

- **Activation.** Every new function has a production caller in M2: `runnerLoop` (`operator_runner.go`, every tick with readiness `both`) → `runFinishTurn` → `consumeFinish` (when `NextOperatorFinish` finds no local work) → `issueFinishCard` → for an awaiting action whose linked row exists, `readBackFinishCard` → `finishPreDispatchFence` → `ReserveOperatorFinishPush`. The reservation has no production reader beyond the status projection (`ReadOperatorFinishJournal`'s new `Push` field, read by `finish-status` and the daemon's action status) until S11, which is the sprint that acts on it.
- No `.ail` change, no new subprocess site (F6's three `git` reads run through the existing `operatorFinishGit.git` → `worktree.RunIsolated` site), no new context root (`pollVerbRequest` keeps its own existing bounded root), no schema change and no migration. `SUBPROCESS_AND_CONTEXT_SITE_CENSUS_OK 90` on both stages, identical to base.

### 1.5 Decisions and premises, settled first

**The durable outcome: (i), the push reservation.** Evidence, at this base:

- Schema 10 already reserves the slot. `operator_action_steps.kind` admits `'push'` (`host/store/operator_schema.sql:49-50`), `phase` is `reserved` or `observed` (`:53`), and a reserved step carries no receipt (`CHECK (phase <> 'reserved' OR receipt IS NULL)`, `:61`). Design §3.3 names exactly this effect ("Git push: Reserve approved remote URL, exact SHA, full branch ref …") and §4.3 step 6 needs it ("the daemon checks the recorded outbound reservation began under a live key"). So (i) needs no migration.
- (ii) needs one. A `pr-approval-verified` kind is not in the `kind` CHECK (`:49-50`); SQLite cannot alter a CHECK in place, so it is a table rebuild (schema 11) with fresh/upgrade/legacy-reader/rollback parity tests, and a receipt the design does not name.
- The existing reservation writer cannot be reused. `ReserveOperatorStep` requires `state IN ('claimed','running') AND expires_at > now` (`host/store/operator_steps.go:36`): an awaiting action's signed preparation expiry (600 s) has normally passed, and design §4.3 step 4 says a confirmed V3 action dispatches after the preparation proof expires "only for the exact durable commit, as authorized by the independent V3 proof". So the new writer is bound to the frozen card and its approved V3 row instead, and it keeps the action in `awaiting-pr-confirmation` (no new state transition; S11 moves it to `running` when it reserves its first effect beyond this one).
- The reservation's identity is `<request id>@<decision ref>`: unique per card (`PRIMARY KEY (kind, identity)`), and self-contained for S11's record step (§4.3 step 6) even though a reserved step has no receipt. The remote URL, SHA, branch and scope it admits are the card's own frozen bytes, which the transaction compares byte for byte.
- **Write admission deadline: the card's own expiry** (`now < card.ExpiresAt`, inside the store writer). The selector offers only fresh cards. This is "the earlier applicable deadline, never grace" (§4.3 step 4).

**Premise found false (S10b plan §8 item 0, judge-453 N3).** "Read-back must accept an approval whose recorded scope (+900 s) is older than the card." At this base the card lives **600 s** (`approval.VerbRequestLifetime = 10 * time.Minute`, `host/approval/verb.go:25`; `card/issued` pins `frozen.ExpiresAt == frozen.CreatedAt+600`) and the scope **900 s** from the same freeze clock (`scope.ExpiresAt == frozen.CreatedAt+900`). So the scope always outlives the card, and an admitted reservation always begins before the scope's expiry. What item 0 needs is still true and is now pinned: the read-back never rejects an approval for its age (`approval.CheckConfirmation` has no expiry admission, `host/approval/verb_signed.go:121-148`; `readBackFinishDecision` compares the scope text, not its expiry), so a key that confirmed 10 s into the card is read back and reserved in the card's last second, 589 s later (`readback/reserved`, at `ExpiresAt-1`). After the card's expiry nothing is selected or written (`readback/expired`); a fresh review is required. And it acts whatever runner process linked the card: every read-back row runs after `restart("restarted-runner-4")` (a new nonce in the live heartbeat and in `f.h`), and the reservation keeps the action's recorded owner with no owner or generation rewrite (`after.Owner == awaiting.Owner`, generation +1 from the reservation only).

**Second runner process: UNMEASURED by a real second OS process.** A re-exec'd test binary holding the kernel lock would add a test subprocess site and would not exercise the writers' check: the link, put and reservation writers refuse on the **heartbeat row** (`liveRunner`: the store's `operator_runner_state.owner` must be this process's nonce), which is cross-process state by construction (one SQLite file). That refusal is pinned in-process by `card/replaced-runner`, `card/live-claim-owner`, `card/live-owner-not-stolen` and `readback/live-owner`. The kernel lock is `flock(LOCK_EX|LOCK_NB)` on an open file description (`cmd/ailang-worldd/operator_runner.go:51-65`), so two descriptors in one process conflict exactly as two processes do; `TestOperatorRunnerKernelLock` (`operator_service_test.go:401`) pins that. **Bound:** the residual is the narrow window between `liveRunner`'s read and the write in one writer turn (judge-453 r2 item 2); only a heartbeat compare inside each store transaction closes it, which is an S11 candidate when the push itself lands.

**Two premises measured while compiling M2.**

- `ReadOperatorFinishJournal` filtered `kind IN ('checks','commit')` (`host/store/operator_finish.go:44`), so a reserved push would have been invisible to the status projection; M2 adds `push` to the projection as `Push` (identity), before the reserved-check branch so a push reservation is never mistaken for an open check (`s10c-journal-push`).
- `finishRefusal` (`operator_runner.go:187-195`) printed "operator finish blocked; inspect action status and durable evidence" for every new class. M2 lists the two new classes first, so the runner's line names the read-back or F6 refusal (design §5.4 "Visible specific blocker").

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | `changed-M1` (4 files) and `changed-M2` (13 files) must equal the snapshot STATUS exactly. The census (§1.4) must be unchanged except the named rows. Nothing may push, label, open a PR, record, detach or revoke; every read-back row asserts the bare remote, the fake `gh` trace and the effect trace unchanged (`p.state`). |
| 2. Refusals with unchanged state | Each refusal row asserts the class (and, where several rows share a class, the reason text and the runner's printed refusal line), and that the eight-part state (`finishRechecks.state`) and the card witness (`cardRows`: action state, generation and `v3_id`, every `v3-card` receipt, every V3 row and, from M2, every push reservation) are equal before and after. Store rows use `cardState`. |
| 3. Operating envelope | The 1777-parent run, whole `host/verifygate` and the broker subprocess-site test on every gate leg, and the paired race budgets cmd ≤ 15 s and daemon ≤ 12 s. |
| 4. Product verification and hand-off | gofmt, build, native and Linux vet, test compile, pinned `verify_ail.sh`, the census, scope, the semantic-law inventory overlap, `scripts/semantic_share.sh` on the committed tree, and TEXT fail-set compares. The §7 replay must print `FINAL_APPLY_RC 0`. |
| 5. Mutation disposition | Every new branch has a named mutant, run against its row on the whole affected test function. KILLED needs the named subtest's failure. An edit that did not apply, or a mutant that does not compile, is `INSTRUMENT-FAILURE`. Equivalences need a killing multi-mutant with each sibling measured alone. Must-live controls must survive. |

The controller may commit M1 alone if any M2 gate fails (`PLAN_LAST_MILESTONE=M1`). M1 has no dependency on M2.

## 3. Operator output

- **M1.** No visible change on any success path. A runner whose link refuses (a concurrent writer moved the action) now never stores a V3 row for it; the runner prints its existing refusal line and the next turn retries from the durable commit.
- **M2.** The issued-card line changes from "… the runner does not read it back yet" to
  `local commit <sha> retained; PR confirmation vr-<16 hex> issued at /surface/confirm/vr-<16 hex>; the runner reads it back after a key confirms it`
  (true before and after a key confirms it). After a key confirms the card, the runner's next turn reads it back, runs F6 and admits the push; the action card and `ailang-worldd service runner finish-status ACTION-ID` then print
  `local commit <sha> retained; PR confirmation vr-<16 hex> verified; the push is admitted, and the runner does not push yet`.
  - A confirmation that does not verify prints `the PR confirmation does not verify; the local commit is retained` on each runner tick; a change to the worktree, remote, title or body prints `finish inputs changed after the PR confirmation (F6); the local commit is retained, request fresh review`. Nothing is written either way.
  - A card that expires before the runner admits the push is never read back.
- **QUICKSTART** §"Prepare a local finish in the World app" keeps the issued-card fixture line (now with the new wording) and gains the read-back paragraph and the fixture line `<!-- operator-finish-readback-fixture -->`. `TestOperatorFinishRouteWorker` · `card/issued` and · `readback/reserved` each run the printed `finish-status` command and compare its output with the printed line, with only `COMMIT-SHA` and `REQUEST-ID` substituted (rule 3k).

## 4. Acceptance, timing and fail sets

All commands run outside a sandbox with the pinned tools from `env.sh`. Every Go test run gets its own isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`. Each wrapper prints `LEG` lines, a firing parser control and `GATE_RESULT`, then `ALL_DONE` last. Return code 1 is an issue, 2 an instrument failure, 77 pending evidence.

````bash outside-commands
STATE="$HOME/.ailang/state/world-iter454"
S="$STATE/plan-scratch"
for M in M1 M2; do
  /bin/bash "$S/gates.sh" "$S/st-$M" "$M" local
  OUTSIDE_SKIP_NAMED=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
done
# The named ledgers, each with a fresh log directory:
/bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/named-repeat-M2-$(date +%s)" M2
/bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/named-repeat-M1-$(date +%s)" M1
# PENDING for the controller (whole packages, 30+ min each on this rig):
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
/bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome
````

Measured receipts (raw logs beside each `legs.txt`; `$S` = `$HOME/.ailang/state/world-iter454/plan-scratch`):

- `gates.sh st-M1 M1 local`, `gates.M1.Eh5aYd`:

````text
LEG scope OK 4 files
LEG gofmt OK 0s
LEG build OK 2s
LEG vet OK 1s
LEG linux-vet OK 2s
LEG test-compile OK 3s
LEG verify-ail OK 73s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 6s
LEG accept-fast OK 37s
GATE_RESULT issue=0
ALL_DONE
````

- `gates.sh st-M2 M2 local`, `gates.M2.VtRJgf`:

````text
LEG scope OK 13 files
LEG gofmt OK 0s
LEG build OK 3s
LEG vet OK 3s
LEG linux-vet OK 6s
LEG test-compile OK 5s
LEG verify-ail OK 62s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 7s
LEG accept-fast OK 23s
GATE_RESULT issue=0
ALL_DONE
````

- `outside.sh st-M1 M1 focused` (`OUTSIDE_SKIP_NAMED=1`; the ledger ran separately), `outside.M1.focused.UeDRMY`:

````text
LEG accept rc=0 ACCEPT_OK M1 outside
LEG accept-race rc=0 ACCEPT_OK M1 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M1 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 276s load=[6.55 7.14 8.11]
LEG broker-subprocess recorded rc=0 fails=0 8s load=[9.65 9.30 8.99]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- `outside.sh st-M2 M2 focused` (`OUTSIDE_SKIP_NAMED=1`), `outside.M2.focused.XTZvbs`:

````text
LEG accept rc=0 ACCEPT_OK M2 outside
LEG accept-race rc=0 ACCEPT_OK M2 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M2 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 343s load=[8.39 7.94 8.04]
LEG broker-subprocess recorded rc=0 fails=0 9s load=[9.79 10.33 9.35]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- The focused `accept.sh outside` legs (both stages) ran `CMD_ROUTE|CMD_ADDED|CMD_STEM|CMD_QUICKSTART|CMD_CHROME_STEM|CLI_GUARDS`, `STORE_ADDED|STORE_STEM|STORE_GUARDS` (+ `STORE_M2` on M2) and `DAEMON_ADDED|DAEMON_STEM|DAEMON_QUICKSTART|DAEMON_GUARDS`, every named result present; `outside-1777` ran the route, store and daemon card tests with `TMPDIR` under a 1777 parent.
- QUICKSTART readers outside the focused selectors, once on `st-M2`: `TestOperatorFilesReconcile|TestOperatorWorktreeWindow` (load-sensitive) `ok   github.com/sunholo-data/ailang-world/cmd/ailang-worldd 35.616s`; whole `host/broker` (`exec_quickstart_test.go`) and `host/appmanifest`: `ok   github.com/sunholo-data/ailang-world/host/broker 248.869s;ok   github.com/sunholo-data/ailang-world/host/appmanifest 0.496s`.
- `scripts/semantic_share.sh --check` and `scripts/test_semantic_share.sh` on `st-M2`, run read-only against the sprint worktree's git index (`GIT_DIR`=its git dir, `GIT_WORK_TREE`=the stage, `GIT_OPTIONAL_LOCKS=0`; the worktree stayed clean): **rc 0**, and `# semantic_share arms: 10 passed, 0 failed`. No changed file is named by `design_docs/semantic-laws.json` (`gates.sh` `semantic-inventory-overlap OK` on both stages). `commit-guards.sh` runs both scripts again on the committed worktree.
- `commit-guards.sh st-M2` rehearsal (`$S/commit-guards-rehearsal-M2`): whole `host/verifygate` + `host/broker` in one `go test -timeout 20m`, TEXT fail set equal to base (0), the subprocess-site test rc 0, `SEMANTIC_SHARE_NOT_A_WORKTREE` on the export, `COMMIT_GUARDS_OK`.
- **`/bin/bash` 3.2.57 rehearsal of every script** (rc): `env.sh` and `selectors.sh` (sourced by every run) 0; `gates.sh` M1 0, M2 0; `accept.sh` fast/outside/outside-race/outside-1777 on M1 and M2 0; `outside.sh` focused M1 0, M2 0; `snapshot.sh` 0 (inside §7); `callers.sh` M1 0, M2 0; `commit-guards.sh` 0; `named-mutants.sh` M1 0, M2 1 (the one mislabelled kind, §5.6), the corrected re-run 0; the §7 `bash apply` block 0 (`FINAL_APPLY_RC 0`).
- **PENDING — controller to measure** (whole packages, 30+ min each on this rig; the base sets are recorded): `/bin/bash $S/outside.sh $S/st-M2 M2 whole` — cmd plain and skip-11 race (with its own base-tree race leg), daemon plain and race, store, verifygate, broker, surfacepage, TEXT fail sets against `$STATE/base`, and the 900 s race bound.

## 5. Branch traces and mutation gates

Every id below is in `named-mutant-ids.txt` and `mutants.json` (§6), anchored to the diff, and run by `named-mutants.sh` on the whole named test function. A double (or triple) mutant applies its siblings' exact edits together; each sibling is also measured alone.

### 5.1 M1 — the carried findings

| Branch (file) | Killing row | Mutant(s) |
|---|---|---|
| `issueFinishCard` returns the link's error before any put (`operator_finish_card.go`) | `card/link-conflict`: the fake report handler (`reportFetched`) bumps the action's generation while the runner freezes; the link refuses `ErrOperatorConflict`; no `v3-card` step, no V3 row, no supersede; every other witness unchanged | `m3-link-err` KILLED (the put then reads no awaiting card: `ErrOperatorMissing`, the wrong class) |
| `putFinishCard` reads the link receipt at the linked CAS and puts that receipt's row | M1: `card/receipt-forged` (the re-put path has no pre-read in M1). M2: equivalent alone (issuance reads right after its own link; the awaiting branch pre-reads), killed with `m3-link-err` at `card/link-conflict` | `s10c-put-read-err-m1` (M1-only) KILLED; `s10c-put-read-err` (M2-only) SURVIVED alone; `double-link-err-put-read` EQUIVALENT-PROVEN |
| The put's CAS is the link's (`cas.Generation++`) | first issuance beside a live competitor (the main body of `TestOperatorFinishRouteWorker`): it must refuse with `ErrVerbRequestCompetitor` | `s10c-link-gen` KILLED |
| Read the receipt, then prove the live heartbeat (order) | — | `s10c-put-order-live` must-live (swapping two refusals with the same outcome) |
| Protected into the prompt and the body | `card/protected-freeze` | `s10c-protected-prompt`, `s10c-protected-body` KILLED |
| `PutVerbRequest`'s guard is schema 10's (`c.version >= 10`) | `TestOperatorFinishLinkedCardSchema9`: a real schema-9 store; standalone S3 supersedes the older request | `s10c-guard-v9` KILLED |

### 5.2 M2 — read-back, F6 and the push reservation

| Branch (file) | Killing row | Mutant(s) |
|---|---|---|
| Selector offers an awaiting card for read-back only when its row is **approved** (`host/store/operator_finish_card.go`) | `TestOperatorFinishPushReservation/superseded-not-offered`; cmd `readback/superseded` | `s10c-sel-approved`, `s10c-sel-approved-cmd` |
| …and only until the push is reserved | `…/admitted-once`; cmd `readback/once` | `s10c-sel-push`, `s10c-sel-push-cmd` |
| Reservation: the `v3-card` receipt is exactly the card; its owner is the action's | `card-receipt`, `card-owner` | `s10c-res-receipt`, `s10c-res-card-owner` |
| …the V3 row's own bytes, digest, challenge, expiry | `request-bytes`, `row-digest`, `row-challenge`, `row-expiry` | `s10c-res-bytes`, `-digest`, `-challenge`, `-expiry` |
| …approved by the named key with the named decision | `approver`, `decision`, `row-superseded` | `s10c-res-approver`, `-decision`; `s10c-res-outcome` alone is equivalent by the table's CHECK (approved ⇔ approver, artifact and decision non-null), `double-res-outcome` (outcome + approver + decision) |
| …the action's CAS (id, digest, generation), owner and state | `owner`, `digest-cas`, `generation`, `not-awaiting` | `s10c-res-owner`, `-digest-cas`, `-state`; `s10c-res-gen-select` and `s10c-res-gen-update` each alone equivalent (the other refuses), `double-res-gen` |
| …once (no push step yet), generation advances, identity `<request>@<decision>` | `reserved`, `admitted-once` | `s10c-res-push-exists`, `-advance`, `-identity` |
| …inputs and the card's deadline (`now < card.ExpiresAt`, never before the card) | `expired`, `before-card`, `no-approver`, `no-decision`, `no-owner` | `s10c-res-deadline`, `-before`, `-no-approver`, `-no-decision` |
| Journal projects the reservation as `Push`, never as an open check | `…/admitted-once` (`j.Push`, `!j.OpenCheck`) | `s10c-journal-push`, `s10c-journal-kinds` |
| Dispatch: a row that exists or cannot be read goes to the read-back, never a re-put (`operator_finish_card.go`) | `readback/failed-read`, `readback/reserved` | `s10c-dispatch-found`, `s10c-dispatch-reput` |
| Own bytes: `verbOwn` from `OperatorFinishCard` only (`operator_finish_readback.go`) | `readback/reserved`; `readback/wrong-digest`, `-challenge`, `-expiry` (served row changed: "is not the one this finish made") | `s10c-own-expiry`, `s10c-own-swap`, `s10c-poll-refusal`; `s10c-own-id` must-live (`row.V3ID` equals `card.Request` by `OperatorFinishCard`'s own check) |
| Poll error, refusal and outcome | `readback/failed-read`, `readback/wrong-key`, `readback/revoked-key` | `s10c-poll-refusal-key`; `s10c-poll-err` and `s10c-outcome` each alone equivalent (the other refuses), `double-poll-err-outcome` |
| World decision read back over the card's own scope | `readback/decision-not-approval`; `readback/reserved` | `s10c-decision`, `s10c-decision-scope` |
| Episode lock | `readback/episode-busy`, `readback/episode-lock-unsafe` | `s10c-lock-busy`, `s10c-lock-err` |
| Live heartbeat inside the reservation writer; the writer's error returned | `readback/live-owner` | `s10c-live-reserve`, `s10c-reserve-err` |
| F6 runs, and each final comparison | `readback/f6-body`, `-f6-report`, `-f6-remote`, `-f6-branch`, `-f6-head-same-title`, `-f6-head-new-title` | `s10c-fence-call`, `s10c-f6-body-err`, `-f6-config`, `-f6-branch`, `-f6-head`, `-f6-body`; `s10c-f6-title` alone equivalent (a new subject is a new HEAD), `double-f6-head-title` |
| The runner's refusal line names the new classes (`operator_runner.go`) | `readback/f6-report` (F6 joined with eligibility prints F6), `readback/failed-read` | `s10c-refusal-f6`, `s10c-refusal-approval` |
| Status: CLI and daemon lines, before and after the read-back | `card/issued`, `readback/reserved` (both run the QUICKSTART lines as printed) | `s10c-status-cli`, `-cli-cond`, `-daemon`, `-daemon-cond`, `-issued` |

TestOperatorFinishRejectReuse is `readback/other-approval` (another request's approval for the same episode is not this card's: nothing is selected or written) plus the census row `reusable-approval` = 1 (the runner never calls `finishReusableApproval`). TestOperatorFinishCardRefusal is `readback/pending`, `superseded`, `expired`, `wrong-v3-id` (all `ErrOperatorMissing`: not selected, nothing written), `failed-read`, `revoked-key`, `wrong-key`, `decision-not-approval`, `live-owner`, `episode-busy`, `episode-lock-unsafe`, `stale-generation`. TestOperatorFinishOwnBytes is `wrong-digest`, `wrong-challenge`, `wrong-expiry` and the `s10c-own-*` mutants. TestOperatorFinishPreDispatchFence is the six `f6-*` rows. "Missing": a consumed V3 row is never pruned (`verb_requests.go`, S4 prunes only unconsumed rows), so a missing row is the S10b re-put case (`card/restart-absent-row`), and an unreadable one is `failed-read`.

### 5.3 Equivalence and must-live

| Id | Alone | With its sibling | Why it is equivalent alone |
|---|---|---|---|
| `s10c-put-read-err` (M2) | SURVIVED | `double-link-err-put-read` EQUIVALENT-PROVEN at `card/link-conflict` | the link that precedes the put in the same turn, or the awaiting branch's pre-read, refuses first |
| `s10c-res-outcome` | SURVIVED | `double-res-outcome` (+ approver + decision) at `row-superseded` | `CHECK ((outcome IS 'approved') = (approved_by … AND decision_ref IS NOT NULL))`, `verb_requests.go` |
| `s10c-res-gen-select` / `-gen-update` | SURVIVED each | `double-res-gen` at `generation` | the SELECT and the UPDATE each compare the generation |
| `s10c-poll-err` / `s10c-outcome` | SURVIVED each | `double-poll-err-outcome` at `failed-read` | an unreadable row also is not approved |
| `s10c-f6-title` | SURVIVED | `double-f6-head-title` at `f6-head-new-title` | a commit with another subject is another HEAD |
| `s10c-put-order-live`, `s10c-own-id` | must-live (SURVIVED) | — | reordered refusals with one outcome; an id equal by construction |

### 5.4 Existing tests and helpers edited

| Test / helper | Change | Strength |
|---|---|---|
| `TestOperatorFinishRouteWorker` (`operator_finish_route_test.go`) | The fake daemon's report handler calls an optional `reportFetched` hook (nil except in two rows); a `GET /v1/objects/…` is answered from the real daemon (read-only, for the decision read-back) before the switch whose default still fails every remote, V3 or finish-record operation; `finishRechecks` gains `fetched`, `request`, `signVerb`; `probe.readBack` runs after `probe.card` | no assertion removed. The one relaxation is that an objects GET no longer reaches the default arm's error; it is a read of the daemon's own world store |
| `finishRechecks.cardRows` (`operator_finish_issue_test.go`) | adds every push reservation to the witness | stronger (every card row now also proves no reservation) |
| `card/issued` | expects the new issued-card wording (product text change) | same assertion |
| `TestOperatorFinishLinkedCardSchema9` | two more puts on the schema-9 store and the supersede outcome | stronger |
| none deleted | — | — |

### 5.5 Stem selectors and asset inventories

`selectors.sh` (§6) holds every list. For each touched file, the tests in its package whose file stem matches, plus every test that reads `docs/QUICKSTART.md`:

| Touched file | Stem-matched and asset tests |
|---|---|
| `cmd/ailang-worldd/operator_finish_card.go` | `TestOperatorFinishVerbArgv`, `TestOperatorFinishBodyChecks` |
| `cmd/ailang-worldd/operator_finish_runner.go` | `TestOperatorFinishReadiness` |
| `cmd/ailang-worldd/operator_runner.go`, `operator_finish_readback.go` | none by stem; `TestOperatorFinishRouteWorker` (the route, issue and read-back rows) |
| `docs/QUICKSTART.md` | cmd `CMD_QUICKSTART` (15 tests) and daemon `DAEMON_QUICKSTART` (7 tests), run in `accept.sh outside`; `host/broker` (`exec_quickstart_test.go`) and `host/appmanifest` run whole in the commit guards and below. The row-271 reds that read it stay skipped; the load-sensitive `TestOperatorFilesReconcile` and `TestOperatorWorktreeWindow` were run once on `st-M2` (§4 receipts) |
| `host/store/operator_finish_card.go`, `operator_finish.go` | `TestOperatorFinishCardLink`, `TestOperatorFinishLinkedCard`, `TestOperatorFinishLinkedCardSchema9`, `TestNextOperatorFinishCard`, `TestPutLinkedVerbRequest`, `TestOperatorFinishCompletedLaunch`, new `TestOperatorFinishPushReservation`; the PutVerbRequest stems `STORE_STEM` |
| `host/daemon/surface_operator_read.go` | no stem test; the daemon line is asserted through the real mux by `readback/reserved` and `card/issued`; `DAEMON_STEM` and `TestOperatorFinishLinkedCard` |

No surfacepage asset, CSP or index-shell input changes (no `app/` or `host/surfacepage` file is touched).

### 5.6 Named mutation ledger

Ledgers: `$S/final-ledger-M2` (from `$S/final-M2/`, every M1 and M2 id on `st-M2`; `UNEXPECTED 1`, `MUTANT_TREE_RESTORED`, `ALL_DONE`) and `$S/final-ledger-M1` (from `$S/final-M1/`, the M1 ids on `st-M1`; `UNEXPECTED 0`, `MUTANT_TREE_RESTORED`, `ALL_DONE`). The one unexpected line on `st-M2` was `s10c-res-gen-select`, labelled `kill` in the run although it is one half of `double-res-gen`; its kind was corrected to `equivalent-single` and the pair re-run alone (`$S/final-M2-rerun/`: `s10c-res-gen-select SURVIVED`, `double-res-gen EQUIVALENT-PROVEN`, `UNEXPECTED 0`). Every line also carries its log (`<id>.log`) beside the ledger. Both ledgers print `MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON` first (the classifier's firing control).

**69 ids, final verdicts:** EQUIVALENT-PROVEN 5, KILLED 55, SURVIVED 7, SURVIVED(must-live) 2. No survivor is unexplained: every SURVIVED id is the measured-alone half of an EQUIVALENT-PROVEN multi-mutant (§5.3), and both must-live controls survived. **0 INSTRUMENT-FAILURE** in the final ledgers. A first run (`$S/named-M2-run1/`, superseded) had eight compile-failing mutants (`INSTRUMENT-FAILURE`: edits that left a variable unused); each was rewritten to compile and is measured above. The S10b ledger (94 ids) was not re-run, except `m3-link-err`. S10c moves the freeze body into `finishCardBody` byte for byte and rewrites `putFinishCard`; the S10b rows that pin them (`card/replaced-runner`, `card/live-owner-not-stolen`, `card/receipt-forged`, `card/restart-*`) pass on both stages. **PENDING — controller may re-run:** `/bin/bash $HOME/.ailang/state/world-iter453/plan-scratch/named-mutants.sh $S/st-M2 $S/s10b-ids-on-M2 M3` (iteration 453's tools; anchors S10c moved report `INSTRUMENT-FAILURE`, never a verdict).

| Exact id | Source anchor | Named test · required subtest | Kind | M1 stage | M2 stage |
|---|---|---|---|---|---|
| `m3-link-err` | `cmd/ailang-worldd/operator_finish_card.go:113` | `TestOperatorFinishRouteWorker` · `card/link-conflict` | kill | KILLED | KILLED |
| `s10c-put-read-err-m1` | `cmd/ailang-worldd/operator_finish_card.go:188` | `TestOperatorFinishRouteWorker` · `card/receipt-forged` | kill | KILLED | SKIPPED |
| `s10c-put-read-err` | `cmd/ailang-worldd/operator_finish_card.go:208` | `TestOperatorFinishRouteWorker` · `card/link-conflict` | equivalent-single | SKIPPED | SURVIVED |
| `double-link-err-put-read` | `cmd/ailang-worldd/operator_finish_card.go:113` | `TestOperatorFinishRouteWorker` · `card/link-conflict` | multi: `m3-link-err` + `s10c-put-read-err` | EQUIVALENT-PROVEN | EQUIVALENT-PROVEN |
| `s10c-link-gen` | `cmd/ailang-worldd/operator_finish_card.go:116` | `TestOperatorFinishRouteWorker` | kill | KILLED | KILLED |
| `s10c-put-order-live` | `cmd/ailang-worldd/operator_finish_card.go:188` | `TestOperatorFinishRouteWorker` | live | SURVIVED(must-live) | SURVIVED(must-live) |
| `s10c-protected-prompt` | `cmd/ailang-worldd/operator_finish_card.go:163` | `TestOperatorFinishRouteWorker` · `card/protected-freeze` | kill | KILLED | KILLED |
| `s10c-protected-body` | `cmd/ailang-worldd/operator_finish_card.go:152` | `TestOperatorFinishRouteWorker` · `card/protected-freeze` | kill | KILLED | KILLED |
| `s10c-guard-v9` | `host/store/verb_requests.go:136` | `TestOperatorFinishLinkedCardSchema9` | kill | KILLED | KILLED |
| `s10c-sel-approved` | `host/store/operator_finish_card.go:164` | `TestOperatorFinishPushReservation` · `superseded-not-offered` | kill | SKIPPED | KILLED |
| `s10c-sel-approved-cmd` | `host/store/operator_finish_card.go:164` | `TestOperatorFinishRouteWorker` · `readback/superseded` | kill | SKIPPED | KILLED |
| `s10c-sel-push` | `host/store/operator_finish_card.go:164` | `TestOperatorFinishPushReservation` · `admitted-once` | kill | SKIPPED | KILLED |
| `s10c-sel-push-cmd` | `host/store/operator_finish_card.go:164` | `TestOperatorFinishRouteWorker` · `readback/once` | kill | SKIPPED | KILLED |
| `s10c-res-receipt` | `host/store/operator_finish_card.go:222` | `TestOperatorFinishPushReservation` · `card-receipt` | kill | SKIPPED | KILLED |
| `s10c-res-bytes` | `host/store/operator_finish_card.go:223` | `TestOperatorFinishPushReservation` · `request-bytes` | kill | SKIPPED | KILLED |
| `s10c-res-digest` | `host/store/operator_finish_card.go:223` | `TestOperatorFinishPushReservation` · `row-digest` | kill | SKIPPED | KILLED |
| `s10c-res-challenge` | `host/store/operator_finish_card.go:223` | `TestOperatorFinishPushReservation` · `row-challenge` | kill | SKIPPED | KILLED |
| `s10c-res-expiry` | `host/store/operator_finish_card.go:223` | `TestOperatorFinishPushReservation` · `row-expiry` | kill | SKIPPED | KILLED |
| `s10c-res-approver` | `host/store/operator_finish_card.go:224` | `TestOperatorFinishPushReservation` · `approver` | kill | SKIPPED | KILLED |
| `s10c-res-decision` | `host/store/operator_finish_card.go:224` | `TestOperatorFinishPushReservation` · `decision` | kill | SKIPPED | KILLED |
| `s10c-res-owner` | `host/store/operator_finish_card.go:225` | `TestOperatorFinishPushReservation` · `owner` | kill | SKIPPED | KILLED |
| `s10c-res-state` | `host/store/operator_finish_card.go:225` | `TestOperatorFinishPushReservation` · `not-awaiting` | kill | SKIPPED | KILLED |
| `s10c-res-card-owner` | `host/store/operator_finish_card.go:222` | `TestOperatorFinishPushReservation` · `card-owner` | kill | SKIPPED | KILLED |
| `s10c-res-push-exists` | `host/store/operator_finish_card.go:225` | `TestOperatorFinishPushReservation` · `reserved` | kill | SKIPPED | KILLED |
| `s10c-res-deadline` | `host/store/operator_finish_card.go:208` | `TestOperatorFinishPushReservation` · `expired` | kill | SKIPPED | KILLED |
| `s10c-res-before` | `host/store/operator_finish_card.go:208` | `TestOperatorFinishPushReservation` · `before-card` | kill | SKIPPED | KILLED |
| `s10c-res-no-approver` | `host/store/operator_finish_card.go:208` | `TestOperatorFinishPushReservation` · `no-approver` | kill | SKIPPED | KILLED |
| `s10c-res-no-decision` | `host/store/operator_finish_card.go:208` | `TestOperatorFinishPushReservation` · `no-decision` | kill | SKIPPED | KILLED |
| `s10c-res-gen-select` | `host/store/operator_finish_card.go:225` | `TestOperatorFinishPushReservation` · `generation` | equivalent-single | SKIPPED | SURVIVED (re-run, kind corrected) |
| `s10c-res-digest-cas` | `host/store/operator_finish_card.go:225` | `TestOperatorFinishPushReservation` · `digest-cas` | kill | SKIPPED | KILLED |
| `s10c-res-gen-update` | `host/store/operator_finish_card.go:239` | `TestOperatorFinishPushReservation` · `generation` | sibling | SKIPPED | SURVIVED |
| `double-res-gen` | `host/store/operator_finish_card.go:225` | `TestOperatorFinishPushReservation` · `generation` | multi: `s10c-res-gen-select` + `s10c-res-gen-update` | SKIPPED | EQUIVALENT-PROVEN |
| `s10c-res-outcome` | `host/store/operator_finish_card.go:223` | `TestOperatorFinishPushReservation` · `row-superseded` | equivalent-single | SKIPPED | SURVIVED |
| `double-res-outcome` | `host/store/operator_finish_card.go:223` | `TestOperatorFinishPushReservation` · `row-superseded` | multi: `s10c-res-outcome` + `s10c-res-approver` + `s10c-res-decision` | SKIPPED | EQUIVALENT-PROVEN |
| `s10c-res-advance` | `host/store/operator_finish_card.go:239` | `TestOperatorFinishPushReservation` · `admitted-once` | kill | SKIPPED | KILLED |
| `s10c-res-identity` | `host/store/operator_finish_card.go:236` | `TestOperatorFinishPushReservation` · `admitted-once` | kill | SKIPPED | KILLED |
| `s10c-journal-push` | `host/store/operator_finish.go:71` | `TestOperatorFinishPushReservation` · `admitted-once` | kill | SKIPPED | KILLED |
| `s10c-journal-kinds` | `host/store/operator_finish.go:45` | `TestOperatorFinishPushReservation` · `admitted-once` | kill | SKIPPED | KILLED |
| `s10c-dispatch-found` | `cmd/ailang-worldd/operator_finish_card.go:84` | `TestOperatorFinishRouteWorker` · `readback/failed-read` | kill | SKIPPED | KILLED |
| `s10c-dispatch-reput` | `cmd/ailang-worldd/operator_finish_card.go:84` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-own-expiry` | `cmd/ailang-worldd/operator_finish_readback.go:43` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-own-swap` | `cmd/ailang-worldd/operator_finish_readback.go:43` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-own-id` | `cmd/ailang-worldd/operator_finish_readback.go:43` | `TestOperatorFinishRouteWorker` | live | SKIPPED | SURVIVED(must-live) |
| `s10c-poll-err` | `cmd/ailang-worldd/operator_finish_readback.go:46` | `TestOperatorFinishRouteWorker` · `readback/failed-read` | equivalent-single | SKIPPED | SURVIVED |
| `s10c-outcome` | `cmd/ailang-worldd/operator_finish_readback.go:50` | `TestOperatorFinishRouteWorker` · `readback/failed-read` | equivalent-single | SKIPPED | SURVIVED |
| `double-poll-err-outcome` | `cmd/ailang-worldd/operator_finish_readback.go:46` | `TestOperatorFinishRouteWorker` · `readback/failed-read` | multi: `s10c-poll-err` + `s10c-outcome` | SKIPPED | EQUIVALENT-PROVEN |
| `s10c-poll-refusal` | `cmd/ailang-worldd/operator_finish_readback.go:48` | `TestOperatorFinishRouteWorker` · `readback/wrong-digest` | kill | SKIPPED | KILLED |
| `s10c-poll-refusal-key` | `cmd/ailang-worldd/operator_finish_readback.go:48` | `TestOperatorFinishRouteWorker` · `readback/wrong-key` | kill | SKIPPED | KILLED |
| `s10c-decision` | `cmd/ailang-worldd/operator_finish_readback.go:53` | `TestOperatorFinishRouteWorker` · `readback/decision-not-approval` | kill | SKIPPED | KILLED |
| `s10c-decision-scope` | `cmd/ailang-worldd/operator_finish_readback.go:53` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-lock-busy` | `cmd/ailang-worldd/operator_finish_readback.go:57` | `TestOperatorFinishRouteWorker` · `readback/episode-busy` | kill | SKIPPED | KILLED |
| `s10c-lock-err` | `cmd/ailang-worldd/operator_finish_readback.go:60` | `TestOperatorFinishRouteWorker` · `readback/episode-lock-unsafe` | kill | SKIPPED | KILLED |
| `s10c-live-reserve` | `cmd/ailang-worldd/operator_finish_readback.go:70` | `TestOperatorFinishRouteWorker` · `readback/live-owner` | kill | SKIPPED | KILLED |
| `s10c-reserve-err` | `cmd/ailang-worldd/operator_finish_readback.go:75` | `TestOperatorFinishRouteWorker` · `readback/live-owner` | kill | SKIPPED | KILLED |
| `s10c-fence-call` | `cmd/ailang-worldd/operator_finish_readback.go:64` | `TestOperatorFinishRouteWorker` · `readback/f6-body` | kill | SKIPPED | KILLED |
| `s10c-f6-body-err` | `cmd/ailang-worldd/operator_finish_readback.go:88` | `TestOperatorFinishRouteWorker` · `readback/f6-report` | kill | SKIPPED | KILLED |
| `s10c-f6-config` | `cmd/ailang-worldd/operator_finish_readback.go:100` | `TestOperatorFinishRouteWorker` · `readback/f6-remote` | kill | SKIPPED | KILLED |
| `s10c-f6-branch` | `cmd/ailang-worldd/operator_finish_readback.go:104` | `TestOperatorFinishRouteWorker` · `readback/f6-branch` | kill | SKIPPED | KILLED |
| `s10c-f6-head` | `cmd/ailang-worldd/operator_finish_readback.go:108` | `TestOperatorFinishRouteWorker` · `readback/f6-head-same-title` | kill | SKIPPED | KILLED |
| `s10c-f6-title` | `cmd/ailang-worldd/operator_finish_readback.go:112` | `TestOperatorFinishRouteWorker` · `readback/f6-head-new-title` | equivalent-single | SKIPPED | SURVIVED |
| `double-f6-head-title` | `cmd/ailang-worldd/operator_finish_readback.go:108` | `TestOperatorFinishRouteWorker` · `readback/f6-head-new-title` | multi: `s10c-f6-head` + `s10c-f6-title` | SKIPPED | EQUIVALENT-PROVEN |
| `s10c-f6-body` | `cmd/ailang-worldd/operator_finish_readback.go:115` | `TestOperatorFinishRouteWorker` · `readback/f6-body` | kill | SKIPPED | KILLED |
| `s10c-refusal-f6` | `cmd/ailang-worldd/operator_runner.go:188` | `TestOperatorFinishRouteWorker` · `readback/f6-report` | kill | SKIPPED | KILLED |
| `s10c-refusal-approval` | `cmd/ailang-worldd/operator_runner.go:188` | `TestOperatorFinishRouteWorker` · `readback/failed-read` | kill | SKIPPED | KILLED |
| `s10c-status-cli` | `cmd/ailang-worldd/operator_finish_runner.go:387` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-status-cli-cond` | `cmd/ailang-worldd/operator_finish_runner.go:386` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-status-daemon` | `host/daemon/surface_operator_read.go:145` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-status-daemon-cond` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `readback/reserved` | kill | SKIPPED | KILLED |
| `s10c-status-issued` | `cmd/ailang-worldd/operator_finish_runner.go:389` | `TestOperatorFinishRouteWorker` · `card/issued` | kill | SKIPPED | KILLED |

## 6. Files, guards and gate scripts

| File | M1 | M2 |
|---|---|---|
| `cmd/ailang-worldd/operator_finish_card.go` | put reads and puts the link receipt | read-back dispatch; `finishCardBody` shared by freeze and F6 |
| `cmd/ailang-worldd/operator_finish_readback.go` (new) | — | `readBackFinishCard`, `finishPreDispatchFence` |
| `cmd/ailang-worldd/operator_runner.go`, `operator_finish_runner.go` | — | refusal classes; `finish-status` lines |
| `host/store/operator_finish_card.go`, `operator_finish.go` | — | selector disjunct, `ReserveOperatorFinishPush`, journal `Push` |
| `host/daemon/surface_operator_read.go` | — | the action status lines |
| `docs/QUICKSTART.md` | — | the read-back paragraph and fixture line |
| tests | `operator_finish_issue_test.go`, `operator_finish_route_test.go`, `host/store/operator_finish_card_test.go` | new `operator_finish_readback_test.go`, `host/store/operator_finish_push_test.go` |

Guards on every gate leg: whole `host/verifygate` and the broker subprocess-site test (`outside.sh` `guards`); at commit time `commit-guards.sh` runs `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` (TEXT fail set against `$STATE/base`), the subprocess-site test by name, and `scripts/semantic_share.sh --check` plus `scripts/test_semantic_share.sh` on the committed worktree.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter454"
S="$STATE/plan-scratch"
B=d32a3bf96647c206f91250048ec957af2a822baa
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
````

````bash selectors.sh
# Exact selection fragments for iteration 454 (row 243 V4 S10c). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b) and, from M2, the read-back, F6 and the push reservation.
CMD_ROUTE='TestOperatorFinishRouteWorker'
# Stem tests of the touched cmd files: operator_finish_card (VerbArgv, BodyChecks), operator_finish_runner
# (Readiness); operator_runner, operator_finish_readback and the route/issue files have no other test.
CMD_ADDED='TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness'
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce|TestReadBackFinishDecision'
# Every cmd test that reads docs/QUICKSTART.md and needs no real-binary e2e (the row-271 reds and the
# load-sensitive TestOperatorFilesReconcile/TestOperatorWorktreeWindow are run once, see the plan §5.5).
CMD_QUICKSTART='TestProfileInitQuickstartLineMatchesTheCLI|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartServiceSectionMatchesTheCLIHelp|TestServeExecFlagsReachTheDaemonConfig|TestWhoamiServiceMessages|TestFinishPromptIsTheGolden'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
STORE_ADDED='TestNextOperatorFinishCard|TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestPutLinkedVerbRequest|TestOperatorFinishCompletedLaunch'
# M2's new store test (the push reservation); accept.sh adds it from M2 on.
STORE_M2='TestOperatorFinishPushReservation'
STORE_STEM='TestCredentialsSchema9VerbRequests|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards'
DAEMON_ADDED='TestOperatorFinishLinkedCard'
DAEMON_STEM='TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_QUICKSTART='TestAGUIQuickstartControl|TestMCPQuickstartPayloadsVerbatim|TestQuickstartDecisionPacketSection|TestCommitBudgetAndUncertainReconcile|TestExecStartupRefusalTable|TestWorkspaceExecEpisodeSelectsItsProfile|TestWorkspacePackageCacheCoversLock'
DAEMON_GUARDS='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
BROKER_SUBPROCESS='TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential'
````

````bash accept.sh
#!/bin/bash
# TREE M1|M2 [fast|outside|outside-race|outside-1777]. Prints LEG lines and ACCEPT_OK <M> <mode> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-fast}
case "$M" in M1|M2) ;; *) exit 2;; esac
root=${REHEARSAL_ROOT:-"$S"}
if [ "$M" = M2 ]; then STORE_ADDED="$STORE_ADDED|$STORE_M2"; fi
BASE_TREE=${ACCEPT_BASE_TREE:-"$TOOLS/base-tree"}
L=$(mktemp -d "$root/accept.$M.$mode.XXXXXX") || exit 2
export AILANG_STATE_DIR="$L/state" AILANG_CACHE_DIR="$L/cache"
mkdir "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR" || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
result=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
named() {
  local tag=$1 pkg=$2 selector=$3 tree=$4 rc=0 parser=0 started name
  shift 4
  started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && python3 "$TOOLS/bounded.py" 680 go test -v -count=1 -timeout 10m "$@" "./$pkg/" -run "^($selector)\$") > "$L/$tag.raw" 2>&1 || rc=$?
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" 2> "$L/$tag.parser" || parser=$?
  if [ "$parser" -eq 77 ]; then note "LEG $tag UNINFORMATIVE UNDER SANDBOX ($L/$tag.raw)"; [ "$result" -ne 0 ] || result=77; return; fi
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE ($L/$tag.raw)"; result=2; return; fi
  if [ "$rc" -ne 0 ]; then note "LEG $tag FAILED $(paste -sd, "$L/$tag.fails")"; result=1; return; fi
  for name in $(printf '%s\n' "$selector" | tr '|' ' '); do
    if [ "$tree" = "$T" ] && ! grep -Fq -- "--- PASS: $name (" "$L/$tag.raw" && ! grep -Fq -- "--- SKIP: $name (" "$L/$tag.raw"; then
      note "LEG $tag INSTRUMENT FAILURE missing named result $name"; result=2
    fi
  done
  note "LEG $tag OK $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
compile() {
  local rc=0
  (cd "$T" && go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/) > "$L/compile.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then note "LEG test-compile OK"; else note "LEG test-compile FAILED"; result=1; fi
}
# Paired -race readings: base tree then stage, three readings, decide on the minimum added total.
# A test absent on the base tree counts its whole stage time as added.
budget() {
  local pkg=$1 selector=$2 cap=$3 attempt totals="$L/${pkg##*/}.totals" min sum
  shift 3
  : > "$totals"
  for attempt in 1 2 3; do
    named "${pkg##*/}-race-$attempt-base" "$pkg" "$selector" "$BASE_TREE" -race "$@"
    named "${pkg##*/}-race-$attempt-stage" "$pkg" "$selector" "$T" -race "$@"
    [ "$result" -eq 0 ] || return
    sum=$(awk -v pkg="$pkg" -v sel="^($selector)\$" -v n="$attempt" '
      $1=="---" && $2=="PASS:" && $3 ~ sel { t=$4; gsub(/[()s]/,"",t); if (FILENAME ~ /-base\.raw$/) b[$3]=t; else s[$3]=t }
      END { for (k in s) { d=s[k]-(k in b ? b[k] : 0); if (d<0) d=0; sum+=d
              printf "RACE_TEST %s reading=%s %s base=%.2fs stage=%.2fs added=%.2fs\n", pkg, n, k, (k in b ? b[k] : 0), s[k], d > "/dev/stderr" }
            printf "%.2f\n", sum }' "$L/${pkg##*/}-race-$attempt-base.raw" "$L/${pkg##*/}-race-$attempt-stage.raw" 2>> "$L/legs.txt")
    echo "$sum" >> "$totals"
    note "RACE_READING $pkg reading=$attempt added=${sum}s base_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-base.load" | sed 's/.*averages: //')] stage_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-stage.load" | sed 's/.*averages: //')]"
  done
  min=$(sort -n "$totals" | head -1)
  note "RACE_BUDGET $pkg added_min=${min}s cap=${cap}s readings=$(paste -sd, "$totals")"
  awk -v r="$min" -v c="$cap" 'BEGIN { exit !(r<=c) }' || result=1
}
case "$mode" in
  fast)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM" "$T"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|$CMD_STEM|$CMD_QUICKSTART|$CMD_CHROME_STEM|$CLI_GUARDS" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM|$DAEMON_QUICKSTART|$DAEMON_GUARDS" "$T"
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" 15 -skip "$CMD_SKIP"
    budget host/daemon "$DAEMON_ADDED|$DAEMON_STEM" 12
    named store-race host/store "$STORE_ADDED|$STORE_STEM" "$T" -race
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    TMPDIR="$L/t1777/inside" named store-1777 host/store "$STORE_ADDED" "$T"
    TMPDIR="$L/t1777/inside" named daemon-1777 host/daemon "$DAEMON_ADDED" "$T"
    ;;
  *) exit 2;;
esac
[ "$result" -eq 0 ] || exit "$result"
echo "ACCEPT_OK $M $mode"
````

````bash gates.sh
#!/bin/bash
# TREE M1|M2 [local|outside]. Static, census, scope and acceptance gates on one stage; LEG lines,
# GATE_RESULT and ALL_DONE last. Whole-package compares are outside.sh whole.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-local}
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "$S/gates.$M.XXXXXX") || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
echo "GATE_LOGS $L"
issue=0
leg() { local tag=$1 started rc=0; shift; started=$(date +%s); (cd "$T" && "$@") > "$L/$tag.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then echo "LEG $tag OK $(( $(date +%s)-started ))s"; else echo "LEG $tag FAILED rc=$rc ($L/$tag.raw)"; issue=1; fi; }
SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$L/snap" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M" > "$L/snapshot.raw" 2>&1 || issue=1
if diff -u "$TOOLS/changed-$M" <(awk '{print $2}' "$L/snap/$M/STATUS") > "$L/scope.diff"; then echo "LEG scope OK $(grep -c . "$TOOLS/changed-$M") files"
else echo "LEG scope FAILED ($L/scope.diff)"; issue=1; fi
gofiles=$(grep '\.go$' "$TOOLS/changed-$M" | tr '\n' ' ')
leg gofmt bash -c "test -z \"\$(gofmt -l $gofiles)\""
leg build go build ./...
leg vet go vet ./...
leg linux-vet env GOOS=linux go vet ./...
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
leg verify-ail ./scripts/verify_ail.sh
# semantic_share.sh needs git ls-files, so on an export it checks that no changed file is one the
# law inventory names; commit-guards.sh runs both scripts on the committed worktree.
leg semantic-inventory-overlap bash -c "! grep -Fq -f <(sed 's|.*/||' '$TOOLS/changed-$M') design_docs/semantic-laws.json"
leg caller-census /bin/bash "$TOOLS/callers.sh" "$TOOLS/base-tree" "$T" "$M"
if [ "$mode" = outside ]; then
  for a in outside outside-1777; do leg "accept-$a" /bin/bash "$TOOLS/accept.sh" "$T" "$M" "$a"; done
else
  leg accept-fast /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
fi
echo "GATE_RESULT issue=$issue"
echo ALL_DONE
exit "$issue"
````

````bash outside.sh
#!/bin/bash
# TREE M1|M2 [focused|whole|chrome]. Outside the sandbox. Prints LEG lines, a firing parser
# control, GATE_RESULT and ALL_DONE last. Whole legs compare TEXT fail sets with $STATE/base,
# or with this run's own base-tree leg when the controller has not recorded that leg.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-focused}
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "$S/outside.$M.$mode.XXXXXX") || exit 2
echo "OUTSIDE_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
issue=0 pending=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
iso() { export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX"); }
whole() {
  local tag=$1 bound=$2 pkg=$3 tree=$4 rc=0 parser=0 started
  shift 4
  iso; started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && python3 "$TOOLS/bounded.py" "$bound" go test -count=1 "$@" "./$pkg/") > "$L/$tag.raw" 2>&1 || rc=$?
  echo "$rc" > "$L/$tag.rc"
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" 2> "$L/$tag.parser" || parser=$?
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE rc=$rc parser=$parser"; issue=1; return; fi
  note "LEG $tag recorded rc=$rc fails=$(grep -c . "$L/$tag.fails") $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
compare() {
  local tag=$1 base=$2
  if [ ! -f "$base" ]; then note "LEG compare-$tag PENDING (no base fail set $base)"; pending=1; return; fi
  if [ ! -f "$L/$tag.fails" ]; then note "LEG compare-$tag SKIPPED (no stage evidence)"; issue=1; return; fi
  if grep -q 'INSTRUMENT FAILURE\|UNINFORMATIVE' "$L/$tag.parser"; then note "LEG compare-$tag INSTRUMENT FAILURE ($(cat "$L/$tag.parser"))"; issue=1; return; fi
  local new; new=$(comm -13 <(sort "$base") <(sort "$L/$tag.fails"))
  if [ -z "$new" ]; then note "LEG compare-$tag OK (stage $(grep -c . "$L/$tag.fails") base $(grep -c . "$base"))"
  else note "LEG compare-$tag NEW FAIL SET: $(echo $new)"; issue=1; fi
}
basefile() { if [ -f "$STATE/base/$1.fails" ]; then echo "$STATE/base/$1.fails"; else echo "$L/base-$1.fails"; fi; }
guards() {
  whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
  whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
  compare verifygate-plain "$(basefile verifygate-plain)"
  [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
}
case "$mode" in
  focused)
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside > "$L/accept.out" 2>&1; note "LEG accept rc=$? $(tail -1 "$L/accept.out")"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-race > "$L/race.out" 2>&1; note "LEG accept-race rc=$? $(tail -1 "$L/race.out")"
    grep -E '^(RACE_|LEG )' "$L/race.out" | sed 's/^/  /' | tee -a "$L/legs.txt"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-1777 > "$L/1777.out" 2>&1; note "LEG accept-1777 rc=$? $(tail -1 "$L/1777.out")"
    for f in accept race 1777; do tail -1 "$L/$f.out" | grep -q '^ACCEPT_OK' || issue=1; done
    if [ "${OUTSIDE_SKIP_NAMED:-0}" = 1 ]; then note "LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)"
    else
      /bin/bash "$TOOLS/named-mutants.sh" "$T" "$L/named" "$M" > "$L/named.out" 2>&1; note "LEG named rc=$? $(grep -c . "$L/named/ledger" 2>/dev/null) ids"
      tail -1 "$L/named.out" | grep -q ALL_DONE && grep -q '^UNEXPECTED 0$' "$L/named.out" || issue=1
    fi
    guards
    ;;
  chrome)
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    whole chrome 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_CHROME_STEM)\$"
    grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome.raw" && [ "$(cat "$L/chrome.rc")" = 0 ] || issue=1
    grep -E -- "^--- (PASS|FAIL): $CMD_CHROME" "$L/chrome.raw" | tee -a "$L/legs.txt"
    unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
    guards
    ;;
  whole)
    # Two lanes keep the rig below the load where the listed load-sensitive fixtures flake.
    (
      whole cmd-plain 2900 cmd/ailang-worldd "$T" -timeout 45m
      whole base-cmd-race 2900 cmd/ailang-worldd "$TOOLS/base-tree" -race -timeout 45m -skip "$CMD_SKIP"
      whole cmd-race 2900 cmd/ailang-worldd "$T" -race -timeout 45m -skip "$CMD_SKIP"
      whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
      whole broker-plain 1500 host/broker "$T" -timeout 20m
    ) &
    lane=$!
    whole daemon-plain 2900 host/daemon "$T" -timeout 45m
    [ -f "$STATE/base/daemon-race.fails" ] || whole base-daemon-race 2900 host/daemon "$TOOLS/base-tree" -race -timeout 45m
    whole daemon-race 2900 host/daemon "$T" -race -timeout 45m
    whole store-plain 1500 host/store "$T" -timeout 20m
    whole store-race 1500 host/store "$T" -race -timeout 20m
    whole surfacepage-plain 1500 host/surfacepage "$T" -timeout 18m
    wait "$lane"
    for leg in cmd-plain daemon-plain daemon-race store-plain store-race verifygate-plain broker-plain surfacepage-plain; do
      compare "$leg" "$(basefile "$leg")"
    done
    compare cmd-race "$L/base-cmd-race.fails"
    for leg in cmd-race daemon-race; do
      secs=$(awk '/^(ok|FAIL)[[:space:]]+github.com/{print $NF}' "$L/$leg.raw" | tr -d s | tail -1)
      if awk -v s="${secs:-0}" 'BEGIN{exit !(s>0 && s<=900)}'; then note "LEG $leg-race-bound OK ${secs}s<=900s"
      else note "LEG $leg-race-bound CHECK ${secs:-none}s (repeat quietly; merge CI decides)"; pending=1; fi
    done
    ;;
  *) exit 2;;
esac
note "GATE_RESULT issue=$issue pending=$pending"
echo ALL_DONE
[ "$issue" -eq 0 ] || exit 1
[ "$pending" -eq 0 ] || exit 77
````

````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$TOOLS/base-tree"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
rm -rf "$D" && mkdir -p "$D" || exit 2
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s10c-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s10c.json
list() (cd "$1" && find . -path ./.git -prune -o -type f -print | sed 's|^\./||' | grep -vxF -e "$PLAN1" -e "$PLAN2" | LC_ALL=C sort)
list "$BASE" > "$D/.base"
list "$T" > "$D/.tree"
: > "$D/STATUS"
comm -13 "$D/.base" "$D/.tree" | while IFS= read -r f; do echo "A $f" >> "$D/STATUS"; done
comm -12 "$D/.base" "$D/.tree" | while IFS= read -r f; do cmp -s "$BASE/$f" "$T/$f" || echo "M $f" >> "$D/STATUS"; done
comm -23 "$D/.base" "$D/.tree" > "$D/DELETED"
rm -f "$D/.base" "$D/.tree"
LC_ALL=C sort -k2 -o "$D/STATUS" "$D/STATUS"
while read -r st f; do
  mkdir -p "$D/$(dirname "$f")" && cp -p "$T/$f" "$D/$f" || exit 2
done < "$D/STATUS"
: > "$D/MANIFEST.sha256"
if [ -s "$D/STATUS" ]; then
  (cd "$D" && awk '{print $2}' STATUS | xargs shasum -a 256 > MANIFEST.sha256) || exit 2
  (cd "$D" && shasum -a 256 -c MANIFEST.sha256 > /dev/null) || { echo "manifest does not verify"; exit 2; }
fi
echo "SNAPSHOT_FILES $M status=$(grep -c . "$D/STATUS") deleted=$(grep -c . "$D/DELETED") manifest=$(grep -c . "$D/MANIFEST.sha256")"
echo "SNAPSHOT_OK $M"
````

````bash callers.sh
#!/bin/bash
# BASE_TREE STAGE_TREE M1|M2. Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2) ;; *) exit 2;; esac
all() { (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -E -nH "$2") | grep -vE ':[0-9]+:func |:[0-9]+:[[:space:]]*//' || true; }
n() { all "$1" "$2" | grep -c . || true; }
fail=0
row() { # name pattern base-want stage-want
  local b h; b=$(n "$B" "$2"); h=$(n "$H" "$2")
  echo "CALLERS $1 base=$b stage=$h want=$3/$4"
  [ "$b" = "$3" ] && [ "$h" = "$4" ] || { all "$H" "$2"; echo "UNEXPECTED $1"; fail=1; }
}
# Positive control: one injected caller line must move the count by one.
ctl=$(mktemp -d) || exit 2
mkdir -p "$ctl/cmd" "$ctl/host"
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL injected=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
rm -rf "$ctl"
# Base d32a3bf9 is S10b's head. M1 reads the link receipt back inside the put writer; M2 adds the
# read-back (pollVerbRequest and readBackFinishDecision gain the runner; RecheckVerb is reached
# through pollVerbRequest, its one site), F6 and the one durable writer, the push reservation.
if [ "$M" = M1 ]; then m2=0; else m2=1; fi
row request '\.RequestOperatorAction\(' 1 1
row judge '\.JudgeOperatorAction\(' 1 1
row store-confirm 'db\.ConfirmOperatorAction\(|\.ConfirmOperatorAction\(ctx' 1 1
row claim '\.ClaimOperatorAction\(' 2 2
row private-entry 'runEpisodeFinishWithPrep\(' 1 1
row local-commit '(\.git|in\.git)\.commit\(' 1 1
row attended-commit 'worktree\.CommitWithCommitter\(' 1 1
row worktree-push 'worktree\.Push\(' 1 1
row dispatch-push 'seam\.Push\(' 1 1
row dispatch-label 'seam\.CreateLabel\(' 1 1
row dispatch-view-pr 'seam\.ViewPR\(' 1 1
row dispatch-create-pr 'seam\.CreatePR\(' 1 1
row finish-record 'Phase: "record"' 1 1
row finish-detach 'finishDetach\(' 2 2
row finish-revoke 'revoke\(\)' 2 2
row v3-put '\.PutVerbRequest\(' 2 2
row v3-consume '\.ConsumeVerbRequest\b' 1 1
row card-live-read '\.OperatorCardLive\(' 1 1
row card-live-guard 'operatorCardLive\(' 3 3
row card-link '\.LinkOperatorFinishCard\(' 1 1
row card-read '\.OperatorFinishCard\(' 1 $((1 + m2))
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 1 $((1 + m2))
row recheck-verb 'authority\.RecheckVerb\(' 1 1
row decision-read-back 'readBackFinishDecision\(' 1 $((1 + m2))
row live-runner 'liveRunner\(' 2 $((2 + m2))
row push-reservation '\.ReserveOperatorFinishPush\(' 0 "$m2"
row read-back-turn 'readBackFinishCard\(' 0 "$m2"
row pre-dispatch-fence 'finishPreDispatchFence\(' 0 "$m2"
hooks=$(diff -ruN -x '*_test.go' "$B/cmd" "$H/cmd"; diff -ruN -x '*_test.go' "$B/host" "$H/host")
# A call that passes a closure (err = runnerWrite(..., func(db ...) is not a hook field.
hook_n=$(printf '%s\n' "$hooks" | grep -E '^\+[^+]' | grep -vE '^\+\t(defer|go|return|if|for) |^\+\t[a-z]+ :?= [A-Za-z.]+\([^)]*, func\(' | grep -cE '^\+(var [A-Za-z_]+ *=.*func|\t[A-Za-z_]+ +func\(|\t[A-Za-z_]+ += .*func)' || true)
ctl_n=$(printf '+var testSeam = func() {}\n' | grep -cE '^\+(var [A-Za-z_]+ *=.*func|\t[A-Za-z_]+ +func\(|\t[A-Za-z_]+ += .*func)' || true)
echo "CALLERS production-test-hooks added=$hook_n want=0 control=$ctl_n"
[ "$hook_n" = 0 ] && [ "$ctl_n" = 1 ] || fail=1
sites() (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -EH '(exec\.Command(Context)?|\.RunIsolated|context\.(Background|TODO|WithoutCancel))\(' | LC_ALL=C sort)
if diff -u <(sites "$B") <(sites "$H"); then echo "SUBPROCESS_AND_CONTEXT_SITE_CENSUS_OK $(sites "$H" | grep -c .)"; else fail=1; fi
[ "$fail" -eq 0 ] || { echo CALLER_CENSUS_FAILED; exit 1; }
echo CALLER_CENSUS_OK
````

````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR. Commit-time whole-repo guards: whole host/verifygate and host/broker (one go test
# call, as the directive names it) compared by TEXT fail set with $STATE/base, the broker
# subprocess-site test by name, and the semantic-share check. COMMIT_GUARDS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$2
mkdir -p "$L" || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
python3 "$TOOLS/failset.py" --control || exit 2
uptime | tee "$L/load"
rc=0
(cd "$T" && python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/) > "$L/guards.raw" 2>&1 || rc=$?
python3 "$TOOLS/failset.py" "$L/guards.raw" "$rc" host/verifygate host/broker > "$L/guards.fails" || { echo "INSTRUMENT FAILURE guards"; exit 2; }
cat "$STATE/base/verifygate-plain.fails" "$STATE/base/broker-plain.fails" 2>/dev/null | sort -u > "$L/base.fails"
new=$(comm -13 "$L/base.fails" <(sort -u "$L/guards.fails"))
if [ -n "$new" ]; then echo "COMMIT_GUARDS NEW FAIL SET: $new (load-sensitive list: attribute before retrying)"; exit 1; fi
src=0
(cd "$T" && go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/) > "$L/subprocess.raw" 2>&1 || src=$?
[ "$src" -eq 0 ] || { echo "COMMIT_GUARDS subprocess-site test rc=$src"; exit 1; }
# semantic_share.sh reads git ls-files: it runs on the committed worktree, never on an export.
if git -C "$T" rev-parse --is-inside-work-tree > /dev/null 2>&1; then
  (cd "$T" && ./scripts/semantic_share.sh --check && ./scripts/test_semantic_share.sh) > "$L/semantic.raw" 2>&1 || { echo "COMMIT_GUARDS semantic_share failed"; exit 1; }
  echo "SEMANTIC_SHARE_OK"
else
  echo "SEMANTIC_SHARE_NOT_A_WORKTREE (export rehearsal; the commit run measures it)"
fi
echo "COMMIT_GUARDS_OK"
````

````bash named-mutants.sh
#!/bin/bash
# TREE LOGDIR M1|M2 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
# One "<id> KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE|... <test>" line per id,
# each also appended to LOGDIR/ledger, then UNEXPECTED <n>, MUTANT_TREE_RESTORED and ALL_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
LOG=$2 M=$3 IDS=${4:-"$TOOLS/named-mutant-ids.txt"}
case "$M" in M1) want='M1|M1-only';; M2) want='M1|M2|M2-only';; *) exit 2;; esac
mkdir -p "$LOG" "$TOOLS/iso" || exit 2
W=$(mktemp -d "$TOOLS/iso/mutant-tree.XXXXXX") || exit 2
cp -R "$T/." "$W/" || exit 2
grep -E "^[^#[:space:]]+[[:space:]]+($want)\$" "$IDS" | awk '{print $1}' > "$LOG/ids"
grep -E '^[^#[:space:]]+[[:space:]]+M[0-9]+(-only)?$' "$IDS" | grep -Ev "[[:space:]]($want)\$" | awk '{print $1" SKIPPED (other milestone)"}' | tee -a "$LOG/ledger"
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$LOG/ids" "$LOG"
rc=$?
(cd "$T" && find . -type f \( -name '*.go' -o -name '*.js' \) | sort | xargs shasum -a 256) > "$LOG/tree.sha" || exit 2
(cd "$W" && find . -type f \( -name '*.go' -o -name '*.js' \) | sort | xargs shasum -a 256) > "$LOG/copy.sha" || exit 2
cmp -s "$LOG/tree.sha" "$LOG/copy.sha" \
  && echo "MUTANT_TREE_RESTORED" || { echo "INSTRUMENT FAILURE: mutant tree not restored"; rc=2; }
rm -rf "$W"
echo ALL_DONE
exit $rc
````

````python bounded.py
import os, signal, subprocess, sys
p = subprocess.Popen(sys.argv[2:], start_new_session=True)
try:
    sys.exit(p.wait(timeout=int(sys.argv[1])))
except subprocess.TimeoutExpired:
    os.killpg(p.pid, signal.SIGKILL)
    p.wait()
    print("BOUND EXCEEDED", file=sys.stderr)
    sys.exit(124)
````

````python failset.py
"""Parse package-qualified Go TEXT fail sets. Reject incomplete evidence."""
from pathlib import Path
import re
import sys

prefix = "github.com/sunholo-data/ailang-world/"
invalid = re.compile(r"panic: test timed out|BOUND EXCEEDED|\[(?:build|setup) failed\]", re.I)
deny = re.compile(r"(?:bind|listen tcp|launch.{0,30}chrome).*(?:operation not permitted|permission denied)|sandbox: deny", re.I)

def parse(text, rc):
    if invalid.search(text):
        raise ValueError("truncated or uncompiled test package")
    if deny.search(text):
        raise PermissionError("sandbox denial")
    pending, fails, results = [], set(), set()
    for line in text.splitlines():
        failed = re.match(r"^--- FAIL: ([^/\s]+) \(", line)
        if failed:
            pending.append(failed[1])
        pkg = re.match(r"^(ok|FAIL)\s+" + re.escape(prefix) + r"(\S+)", line)
        if pkg:
            results.add(pkg[2])
            if (pkg[1] == "FAIL") != bool(pending):
                raise ValueError("package summary and test failures disagree: " + pkg[2])
            fails.update((pkg[2], test) for test in pending)
            pending.clear()
    if pending or not results or rc != 0 and not fails or rc == 0 and fails:
        raise ValueError("missing package summary or unattributed text failure")
    return fails, results

def main():
    must = {("host/store", "TestParserPositive")}
    got, _ = parse("--- FAIL: TestParserPositive (0.00s)\nFAIL\t" + prefix + "host/store\t0.001s\n", 1)
    if got != must:
        raise ValueError("firing control did not fire")
    print("FAILSET_CONTROL host/store TestParserPositive", file=sys.stderr)
    if sys.argv[1:] == ["--control"]:
        return
    text, rc, *expected = sys.argv[1:]
    fails, results = parse(Path(text).read_text(errors="replace"), int(rc))
    if not set(expected) <= results:
        raise ValueError("missing whole package or named gate: " + ", ".join(sorted(set(expected)-results)))
    for pkg, name in sorted(fails):
        print(pkg, name)

if __name__ == "__main__":
    try:
        main()
    except PermissionError as error:
        print("UNINFORMATIVE UNDER SANDBOX:", error, file=sys.stderr)
        sys.exit(77)
    except ValueError as error:
        sys.exit("INSTRUMENT FAILURE: " + str(error))
````

````python mutate.py
"""Named-mutant runner: TREE MUTANTS.json IDFILE LOGDIR. One line per id, then ALL_DONE.
Each mutant edits exact old->new text (occurrence-checked) in TREE, proves the edit applied
(the file's sha256 changed), runs the named Go test function under an isolated state dir,
restores the file byte-identically, and classifies: KILLED (required subtest failed and, if
the mutant names one, its own assertion text appears), WRONG-ROW (failed elsewhere: not a
kill), SURVIVED or INSTRUMENT-FAILURE (the edit did not apply, the hash did not change, the
mutant does not compile, or the run timed out). Every line is also written to LOGDIR/ledger."""
import hashlib, json, os, re, subprocess, sys, tempfile
from pathlib import Path

def classify(text, rc, test, sub, expect=""):
    if re.search(r"\[build failed\]|\[setup failed\]|cannot use|undefined:|declared and not used", text):
        return "INSTRUMENT-FAILURE"  # a mutant that does not compile is not a mutant (iteration-454 rule)
    if re.search(r"panic: test timed out|BOUND EXCEEDED", text):
        return "INSTRUMENT-FAILURE"
    if rc == 0:
        return "SURVIVED"
    want = "--- FAIL: " + test + ("/" + sub if sub else "") + " ("
    return "KILLED" if want in text and expect in text else "WRONG-ROW"

def control():
    k = classify("--- FAIL: TestX/a (0.00s)\nFAIL\n", 1, "TestX", "a")
    s = classify("ok\n", 0, "TestX", "a")
    w = classify("--- FAIL: TestX/b (0.00s)\nFAIL\n", 1, "TestX", "a")
    e = classify("x.go:1: C-02: other\n--- FAIL: TestX (0.00s)\nFAIL\n", 1, "TestX", "", "C-01:")
    if (k, s, w, e) != ("KILLED", "SURVIVED", "WRONG-ROW", "WRONG-ROW"):
        sys.exit("INSTRUMENT FAILURE: classifier control did not fire")
    print("MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON", flush=True)

def main():
    tree, spec, idfile, logdir = sys.argv[1:5]
    control()
    tree, logdir = Path(tree), Path(logdir)
    logdir.mkdir(parents=True, exist_ok=True)
    mutants = {m["id"]: m for m in json.loads(Path(spec).read_text())}
    ids = [l.split()[0] for l in Path(idfile).read_text().splitlines() if l.strip() and not l.startswith("#")]
    state = Path(__file__).resolve().parent / "iso"
    bad = 0
    for mid in ids:
        m = mutants[mid]
        edits = m.get("edits") or [m]
        if "double" in m:
            edits = [mutants[x] for x in m["double"]]
        saved = {}
        ok, why = True, ""
        for e in edits:
            p = tree / e["path"]
            if p not in saved:
                saved[p] = p.read_bytes()
            s = p.read_text()
            if s.count(e["old"]) != 1:
                ok, why = False, "anchor count %d != 1 in %s" % (s.count(e["old"]), e["path"])
                break
            h0 = hashlib.sha256(p.read_bytes()).hexdigest()
            p.write_text(s.replace(e["old"], e["new"]))
            if hashlib.sha256(p.read_bytes()).hexdigest() == h0:
                ok, why = False, "edit left %s unchanged" % e["path"]
                break
        try:
            if not ok:
                verdict, text = "INSTRUMENT-FAILURE", why
            else:
                env = dict(os.environ)
                env["AILANG_STATE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mst.")
                env["AILANG_CACHE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mca.")
                env.update(m.get("env", {}))
                cmd = ["go", "test", "-count=1", "-timeout", "10m", "-run", "^" + m["test"] + "$", "-v", "./" + m["package"] + "/"]
                p = subprocess.run([sys.executable, str(Path(__file__).with_name("bounded.py")), "660"] + cmd,
                                   cwd=tree, env=env, capture_output=True, text=True)
                text, rc = p.stdout + p.stderr, p.returncode
                verdict = classify(text, rc, m["test"], m.get("subtest", ""), m.get("expect", ""))
        finally:
            for p, b in saved.items():
                p.write_bytes(b)
        (logdir / (mid + ".log")).write_text(text)
        kind = m.get("kind", "kill")
        good = verdict in (("SURVIVED",) if kind == "live" else ("KILLED",))
        if kind == "equivalent-single":
            good = verdict == "SURVIVED"
        if kind == "sibling":
            good = verdict != "INSTRUMENT-FAILURE"
        label = verdict
        if kind == "live" and verdict == "SURVIVED":
            label = "SURVIVED(must-live)"
        if "double" in m and verdict == "KILLED":
            label = "EQUIVALENT-PROVEN"
        bad += 0 if good else 1
        target = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
        line = "%s %s %s" % (mid, label, target)
        print(line, flush=True)
        with open(logdir / "ledger", "a") as f:
            f.write(line + "\n")
    print("UNEXPECTED %d" % bad, flush=True)
    if not os.environ.get("NO_ALL_DONE"):
        print("ALL_DONE", flush=True)
    sys.exit(1 if bad else 0)

if __name__ == "__main__":
    main()
````

````python mkpatch.py
"""mkpatch.py OLD_TREE NEW_TREE CHANGED_LIST OUT.patch: unified diffs (a/ b/ labels, -N for new
files) over the listed repo-relative files, and a numstat on stdout (added deleted path)."""
import subprocess, sys
from pathlib import Path
old, new, lst, out = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3]), Path(sys.argv[4])
parts, total = [], [0, 0]
for f in [l for l in lst.read_text().splitlines() if l]:
    a, b = old / f, new / f
    if a.exists() and b.exists() and a.read_bytes() == b.read_bytes():
        continue
    r = subprocess.run(["diff", "-u", "-N", "--label", "a/" + f, "--label", "b/" + f,
                        str(a) if a.exists() else "/dev/null", str(b)], capture_output=True, text=True)
    if r.returncode not in (0, 1):
        sys.exit("diff failed: " + f)
    if not r.stdout:
        continue
    add = sum(1 for l in r.stdout.splitlines() if l.startswith("+") and not l.startswith("+++ "))
    dele = sum(1 for l in r.stdout.splitlines() if l.startswith("-") and not l.startswith("--- "))
    total[0] += add; total[1] += dele
    print("%d\t%d\t%s" % (add, dele, f))
    parts.append(r.stdout)
out.write_text("".join(parts))
print("TOTAL\t%d\t%d\t%d" % (total[0], total[1], total[0] + total[1]))
````

````json mutants.json
[
 {
  "id": "m3-link-err",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishCard, err)\n\t}\n\tcas.Generation++",
  "new": "\t_ = err\n\tcas.Generation++",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/link-conflict",
  "kind": "kill"
 },
 {
  "id": "s10c-put-read-err-m1",
  "milestone": "M1-only",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tcard, err := db.OperatorFinishCard(write, cas)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}",
  "new": "\t\tcard, err := db.OperatorFinishCard(write, cas)\n\t\t_ = err",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/receipt-forged",
  "kind": "kill"
 },
 {
  "id": "s10c-put-read-err",
  "milestone": "M2-only",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tcard, err := db.OperatorFinishCard(write, cas)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}",
  "new": "\t\tcard, err := db.OperatorFinishCard(write, cas)\n\t\t_ = err",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/link-conflict",
  "kind": "equivalent-single"
 },
 {
  "id": "double-link-err-put-read",
  "milestone": "M1",
  "double": [
   "m3-link-err",
   "s10c-put-read-err"
  ],
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/link-conflict",
  "kind": "kill"
 },
 {
  "id": "s10c-link-gen",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tcas.Generation++ // LinkOperatorFinishCard",
  "new": "\t_ = 0 // LinkOperatorFinishCard",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10c-put-order-live",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tcard, err := db.OperatorFinishCard(write, cas)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}",
  "new": "\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\tcard, err := db.OperatorFinishCard(write, cas)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "live"
 },
 {
  "id": "s10c-protected-prompt",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "committer: m.Commit.Committer, protected: m.Protected})",
  "new": "committer: m.Commit.Committer})",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/protected-freeze",
  "kind": "kill"
 },
 {
  "id": "s10c-protected-body",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "Unattributed: m.Unattributed, Protected: m.Protected, Finish: true})",
  "new": "Unattributed: m.Unattributed, Finish: true})",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/protected-freeze",
  "kind": "kill"
 },
 {
  "id": "s10c-guard-v9",
  "milestone": "M1",
  "path": "host/store/verb_requests.go",
  "old": "if c.version >= 10 { // S2b",
  "new": "if c.version >= 9 { // S2b",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCardSchema9",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10c-sel-approved",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "v.request_id=operator_actions.v3_id AND v.outcome='approved')",
  "new": "v.request_id=operator_actions.v3_id AND v.consumed_at IS NOT NULL)",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "superseded-not-offered",
  "kind": "kill"
 },
 {
  "id": "s10c-sel-approved-cmd",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "v.request_id=operator_actions.v3_id AND v.outcome='approved')",
  "new": "v.request_id=operator_actions.v3_id AND v.consumed_at IS NOT NULL)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/superseded",
  "kind": "kill"
 },
 {
  "id": "s10c-sel-push",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push')))",
  "new": "))",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "admitted-once",
  "kind": "kill"
 },
 {
  "id": "s10c-sel-push-cmd",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push')))",
  "new": "))",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/once",
  "kind": "kill"
 },
 {
  "id": "s10c-res-receipt",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "s.owner=a.owner AND s.receipt=?",
  "new": "s.owner=a.owner AND ? IS NOT NULL",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "card-receipt",
  "kind": "kill"
 },
 {
  "id": "s10c-res-bytes",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "v.request=? AND",
  "new": "? IS NOT NULL AND",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "request-bytes",
  "kind": "kill"
 },
 {
  "id": "s10c-res-digest",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND v.digest=? AND",
  "new": "AND ? IS NOT NULL AND",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "row-digest",
  "kind": "kill"
 },
 {
  "id": "s10c-res-challenge",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND v.challenge=? AND",
  "new": "AND ? IS NOT NULL AND",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "row-challenge",
  "kind": "kill"
 },
 {
  "id": "s10c-res-expiry",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND v.expires_at=?\n",
  "new": "AND ? IS NOT NULL\n",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "row-expiry",
  "kind": "kill"
 },
 {
  "id": "s10c-res-approver",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND v.approved_by=? AND",
  "new": "AND ? IS NOT NULL AND",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "approver",
  "kind": "kill"
 },
 {
  "id": "s10c-res-decision",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND v.decision_ref=?\n",
  "new": "AND ? IS NOT NULL\n",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "decision",
  "kind": "kill"
 },
 {
  "id": "s10c-res-owner",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND a.generation=? AND a.owner=? AND a.kind='finish'",
  "new": "AND a.generation=? AND ? IS NOT NULL AND a.kind='finish'",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "owner",
  "kind": "kill"
 },
 {
  "id": "s10c-res-state",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "AND a.kind='finish' AND a.state='awaiting-pr-confirmation'\n",
  "new": "AND a.kind='finish'\n",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "not-awaiting",
  "kind": "kill"
 },
 {
  "id": "s10c-res-card-owner",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "s.identity=a.v3_id AND s.owner=a.owner AND s.receipt=?",
  "new": "s.identity=a.v3_id AND s.receipt=?",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "card-owner",
  "kind": "kill"
 },
 {
  "id": "s10c-res-push-exists",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=a.id AND p.kind='push')`",
  "new": "`",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-res-deadline",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "now < card.CreatedAt || now >= card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\ttx, err := c.db.BeginTx(ctx, nil)\n\tif err != nil {\n\t\treturn err\n\t}\n\tdefer func() { _ = tx.Rollback() }()\n\tvar admitted",
  "new": "now < card.CreatedAt || now > card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\ttx, err := c.db.BeginTx(ctx, nil)\n\tif err != nil {\n\t\treturn err\n\t}\n\tdefer func() { _ = tx.Rollback() }()\n\tvar admitted",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "expired",
  "kind": "kill"
 },
 {
  "id": "s10c-res-before",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "decision == \"\" || now < card.CreatedAt || now >= card.ExpiresAt",
  "new": "decision == \"\" || now >= card.ExpiresAt",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "before-card",
  "kind": "kill"
 },
 {
  "id": "s10c-res-no-approver",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "if owner == \"\" || approvedBy == \"\" || decision == \"\"",
  "new": "if owner == \"\" || decision == \"\"",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "no-approver",
  "kind": "kill"
 },
 {
  "id": "s10c-res-no-decision",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "approvedBy == \"\" || decision == \"\" || now < card.CreatedAt",
  "new": "approvedBy == \"\" || now < card.CreatedAt",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "no-decision",
  "kind": "kill"
 },
 {
  "id": "s10c-res-gen-select",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=?",
  "new": "WHERE a.id=? AND a.digest=? AND ? IS NOT NULL AND a.owner=?",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "generation",
  "kind": "equivalent-single"
 },
 {
  "id": "s10c-res-digest-cas",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish' AND a.state='awaiting-pr-confirmation'\n",
  "new": "WHERE a.id=? AND ? IS NOT NULL AND a.generation=? AND a.owner=? AND a.kind='finish' AND a.state='awaiting-pr-confirmation'\n",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "digest-cas",
  "kind": "kill"
 },
 {
  "id": "s10c-res-gen-update",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "SET generation=generation+1 WHERE id=? AND generation=?`, cas.ID, cas.Generation)",
  "new": "SET generation=generation+1 WHERE id=? AND ? IS NOT NULL`, cas.ID, cas.Generation)",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "generation",
  "kind": "sibling"
 },
 {
  "id": "double-res-gen",
  "milestone": "M2",
  "double": [
   "s10c-res-gen-select",
   "s10c-res-gen-update"
  ],
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "generation",
  "kind": "kill"
 },
 {
  "id": "s10c-res-outcome",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\t\tAND v.outcome='approved' AND v.approved_by=? AND v.decision_ref=?",
  "new": "\n\t\t\tAND v.approved_by=? AND v.decision_ref=?",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "row-superseded",
  "kind": "equivalent-single"
 },
 {
  "id": "double-res-outcome",
  "milestone": "M2",
  "double": [
   "s10c-res-outcome",
   "s10c-res-approver",
   "s10c-res-decision"
  ],
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "row-superseded",
  "kind": "kill"
 },
 {
  "id": "s10c-res-advance",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "SET generation=generation+1 WHERE id=? AND generation=?",
  "new": "SET generation=generation WHERE id=? AND generation=?",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "admitted-once",
  "kind": "kill"
 },
 {
  "id": "s10c-res-identity",
  "milestone": "M2",
  "path": "host/store/operator_finish_card.go",
  "old": "VALUES ('push', ?, ?, 'reserved', 1, ?, ?)`, card.Request+\"@\"+decision,",
  "new": "VALUES ('push', ?, ?, 'reserved', 1, ?, ?)`, card.Request,",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "admitted-once",
  "kind": "kill"
 },
 {
  "id": "s10c-journal-push",
  "milestone": "M2",
  "path": "host/store/operator_finish.go",
  "old": "case key.Kind == \"push\":",
  "new": "case key.Kind == \"push-never\":",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "admitted-once",
  "kind": "kill"
 },
 {
  "id": "s10c-journal-kinds",
  "milestone": "M2",
  "path": "host/store/operator_finish.go",
  "old": "s.kind IN ('checks','commit','push')",
  "new": "s.kind IN ('checks','commit')",
  "package": "host/store",
  "test": "TestOperatorFinishPushReservation",
  "subtest": "admitted-once",
  "kind": "kill"
 },
 {
  "id": "s10c-dispatch-found",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "err != nil || found {",
  "new": "found || err != nil && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/failed-read",
  "kind": "kill"
 },
 {
  "id": "s10c-dispatch-reput",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "err != nil || found {",
  "new": "err != nil || found && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-own-expiry",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "expires: card.ExpiresAt}",
  "new": "expires: card.ExpiresAt + 1}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-own-swap",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "digest: [32]byte(digest), challenge: [32]byte(challenge)",
  "new": "digest: [32]byte(challenge), challenge: [32]byte(digest)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-own-id",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "own := verbOwn{id: card.Request,",
  "new": "own := verbOwn{id: row.V3ID + \"\",",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "live"
 },
 {
  "id": "s10c-poll-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tcase err != nil:\n\t\treturn errors.Join(errOperatorFinishApproval, err)",
  "new": "\tcase err != nil && false:\n\t\treturn errors.Join(errOperatorFinishApproval, err)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/failed-read",
  "kind": "equivalent-single"
 },
 {
  "id": "s10c-outcome",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tcase v3.Outcome != store.VerbOutcomeApproved:",
  "new": "\tcase false:",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/failed-read",
  "kind": "equivalent-single"
 },
 {
  "id": "double-poll-err-outcome",
  "milestone": "M2",
  "double": [
   "s10c-poll-err",
   "s10c-outcome"
  ],
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/failed-read",
  "kind": "kill"
 },
 {
  "id": "s10c-poll-refusal",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tcase refusal != \"\":\n",
  "new": "\tcase false:\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/wrong-digest",
  "kind": "kill"
 },
 {
  "id": "s10c-poll-refusal-key",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tcase refusal != \"\":\n",
  "new": "\tcase false:\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/wrong-key",
  "kind": "kill"
 },
 {
  "id": "s10c-decision",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "v3.ApprovedBy, r.Scope); refusal != \"\" {",
  "new": "v3.ApprovedBy, r.Scope); false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/decision-not-approval",
  "kind": "kill"
 },
 {
  "id": "s10c-decision-scope",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "v3.ApprovedBy, r.Scope); refusal",
  "new": "v3.ApprovedBy, r.Scope+\"x\"); refusal",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-lock-busy",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tif errors.Is(err, syscall.EWOULDBLOCK) {\n\t\treturn operatorFinishBusy(row.ID)\n\t}",
  "new": "\tif errors.Is(err, syscall.EWOULDBLOCK) && false {\n\t\treturn operatorFinishBusy(row.ID)\n\t}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/episode-busy",
  "kind": "kill"
 },
 {
  "id": "s10c-lock-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tif err != nil {\n\t\treturn err\n\t}\n\tdefer lock.Close()",
  "new": "\tif err != nil && false {\n\t\treturn err\n\t}\n\tdefer lock.Close()",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/episode-lock-unsafe",
  "kind": "kill"
 },
 {
  "id": "s10c-live-reserve",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.ReserveOperatorFinishPush",
  "new": "\t\treturn db.ReserveOperatorFinishPush",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/live-owner",
  "kind": "kill"
 },
 {
  "id": "s10c-reserve-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishApproval, err)\n\t}\n\treturn nil\n}\n\n// finishPreDispatchFence",
  "new": "\t_ = err\n\treturn nil\n}\n\n// finishPreDispatchFence",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/live-owner",
  "kind": "kill"
 },
 {
  "id": "s10c-fence-call",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tif err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {",
  "new": "\tif err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-body",
  "kind": "kill"
 },
 {
  "id": "s10c-f6-body-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\t_, start, body, err := finishCardBody(ctx, c, ro, row, m)\n\tif err != nil {",
  "new": "\t_, start, body, err := finishCardBody(ctx, c, ro, row, m)\n\tif err != nil && start == nil && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-report",
  "kind": "kill"
 },
 {
  "id": "s10c-f6-config",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tif _, err := g.config(ctx, start); err != nil {",
  "new": "\tif _, err := g.config(ctx, start); err != nil && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-remote",
  "kind": "kill"
 },
 {
  "id": "s10c-f6-branch",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "strings.TrimSpace(branch) != \"refs/heads/\"+start.Branch",
  "new": "branch == \"\\x00\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-branch",
  "kind": "kill"
 },
 {
  "id": "s10c-f6-head",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "strings.TrimSpace(head) != card.SHA",
  "new": "head == \"\\x00\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-head-same-title",
  "kind": "kill"
 },
 {
  "id": "s10c-f6-title",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "strings.TrimSpace(subject) != r.Title",
  "new": "subject == \"\\x00\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-head-new-title",
  "kind": "equivalent-single"
 },
 {
  "id": "double-f6-head-title",
  "milestone": "M2",
  "double": [
   "s10c-f6-head",
   "s10c-f6-title"
  ],
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-head-new-title",
  "kind": "kill"
 },
 {
  "id": "s10c-f6-body",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_readback.go",
  "old": "\tif body != r.Body {",
  "new": "\tif body != r.Body && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-body",
  "kind": "kill"
 },
 {
  "id": "s10c-refusal-f6",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_runner.go",
  "old": "[]error{errOperatorFinishPreDispatch, errOperatorFinishApproval, ",
  "new": "[]error{errOperatorFinishApproval, ",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/f6-report",
  "kind": "kill"
 },
 {
  "id": "s10c-refusal-approval",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_runner.go",
  "old": "[]error{errOperatorFinishPreDispatch, errOperatorFinishApproval, ",
  "new": "[]error{errOperatorFinishPreDispatch, ",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/failed-read",
  "kind": "kill"
 },
 {
  "id": "s10c-status-cli",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\"verified; the push is admitted, and the runner does not push yet\")",
  "new": "\"verified; the push is reserved, and the runner does not push yet\")",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-status-cli-cond",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "row.State == \"awaiting-pr-confirmation\" && j.Push != \"\" {",
  "new": "row.State == \"awaiting-pr-confirmation\" && j.Push == \"x\" {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-status-daemon",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\" verified; the push is admitted, and the runner does not push yet\"",
  "new": "\" verified; the push is reserved, and the runner does not push yet\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-status-daemon-cond",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if row.State == \"awaiting-pr-confirmation\" && j.Push != \"\" {",
  "new": "if row.State == \"awaiting-pr-confirmation\" && j.Push == \"x\" {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "kind": "kill"
 },
 {
  "id": "s10c-status-issued",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\"; the runner reads it back after a key confirms it\")",
  "new": "\"; the runner does not read it back yet\")",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 }
]
````

````text changed-M1
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_route_test.go
host/store/operator_finish_card_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_readback.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_runner.go
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
host/store/operator_finish_push_test.go
````

````text named-mutant-ids.txt
# S10c named mutants: id milestone (ledger order)
m3-link-err M1
s10c-put-read-err-m1 M1-only
s10c-put-read-err M2-only
double-link-err-put-read M1
s10c-link-gen M1
s10c-put-order-live M1
s10c-protected-prompt M1
s10c-protected-body M1
s10c-guard-v9 M1
s10c-sel-approved M2
s10c-sel-approved-cmd M2
s10c-sel-push M2
s10c-sel-push-cmd M2
s10c-res-receipt M2
s10c-res-bytes M2
s10c-res-digest M2
s10c-res-challenge M2
s10c-res-expiry M2
s10c-res-approver M2
s10c-res-decision M2
s10c-res-owner M2
s10c-res-state M2
s10c-res-card-owner M2
s10c-res-push-exists M2
s10c-res-deadline M2
s10c-res-before M2
s10c-res-no-approver M2
s10c-res-no-decision M2
s10c-res-gen-select M2
s10c-res-digest-cas M2
s10c-res-gen-update M2
double-res-gen M2
s10c-res-outcome M2
double-res-outcome M2
s10c-res-advance M2
s10c-res-identity M2
s10c-journal-push M2
s10c-journal-kinds M2
s10c-dispatch-found M2
s10c-dispatch-reput M2
s10c-own-expiry M2
s10c-own-swap M2
s10c-own-id M2
s10c-poll-err M2
s10c-outcome M2
double-poll-err-outcome M2
s10c-poll-refusal M2
s10c-poll-refusal-key M2
s10c-decision M2
s10c-decision-scope M2
s10c-lock-busy M2
s10c-lock-err M2
s10c-live-reserve M2
s10c-reserve-err M2
s10c-fence-call M2
s10c-f6-body-err M2
s10c-f6-config M2
s10c-f6-branch M2
s10c-f6-head M2
s10c-f6-title M2
double-f6-head-title M2
s10c-f6-body M2
s10c-refusal-f6 M2
s10c-refusal-approval M2
s10c-status-cli M2
s10c-status-cli-cond M2
s10c-status-daemon M2
s10c-status-daemon-cond M2
s10c-status-issued M2
````

## 7. Executor and snapshot contract

The executor (`claude:claude-haiku-5-5`) runs the `bash apply` fence below **verbatim** from the sprint worktree, and nothing else. The worktree starts at base `d32a3bf9` with only the two plan files untracked.

1. The block asserts `HEAD == d32a3bf96647c206f91250048ec957af2a822baa` and a clean `cmd host docs app`, extracts the tool fences into `$STATE/exec-tools`, and exports the base into `exec-tools/base-tree` with a read-only `git archive`.
2. For each milestone in order it extracts the `diff` fence, dry-runs it (no offset, fuzz or reject allowed), applies it with `/usr/bin/patch -p1 -E` and prints `APPLY_OK <M>`.
3. It runs `accept.sh <worktree> <M> fast` (`ACCEPT_OK <M> fast`) and writes the cumulative snapshot (`SNAPSHOT_OK <M>`).
4. It ends with `FINAL_APPLY_RC 0`. Any failure exits non-zero before the final marker.

The executor never commits, stages, pushes or edits any file by hand. It reports the printed markers and the exit code. The snapshots are `$STATE/snap/M1` and `$STATE/snap/M2`: cumulative against the full base SHA, every added or changed file (repo-relative) plus `DELETED`, `STATUS` and `MANIFEST.sha256`; both plan files and `.git` are excluded.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 4 | 0 | 4 |
| M2 | 13 | 0 | 13 |

The controller owns every Git write. It passes `commit-M1`, then `commit-M2`, to `$STATE/commit_ms.sh <M> <msgfile> <test-cmd…>`. Each fence is one test command with every environment variable it needs and the named tests, including the stem-matched ones; none runs whole `cmd/ailang-worldd` or `host/daemon`. The last milestone's command carries `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` through `commit-guards.sh`, which also runs the semantic-share pair in the committed worktree. To land M1 alone, set `PLAN_LAST_MILESTONE=M1` and use `commit-guards.sh` after `commit-M1`.

Verbatim `/bin/bash` 3.2 execution of the block in rehearsal mode on a fresh `git archive` export under `$S/rt-apply` printed:

````text
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=4 deleted=0 manifest=4
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=13 deleted=0 manifest=13
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 cmd
ROUNDTRIP_DIFF_OK M2 host
ROUNDTRIP_DIFF_OK M2 docs
ROUNDTRIP_ABSENT M2 app
ROUNDTRIP_DIFF_OK M2 unfiltered
FINAL_APPLY_RC 0
````

````bash commit-M1
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter454/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M1 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M1 outside-1777 &&
  go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

````bash commit-M2
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter454/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M2 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M2 outside-1777 &&
  go test -count=1 -timeout 10m ./host/appmanifest/ &&
  /bin/bash "$S/commit-guards.sh" "$PWD" "$S/commit-guards-M2-$(date +%s)"
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=d32a3bf96647c206f91250048ec957af2a822baa
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter454-row243-v4s10c
STATE="$HOME/.ailang/state/world-iter454"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s10c-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
LAST=${PLAN_LAST_MILESTONE:-M2}
case "$LAST" in M1|M2) ;; *) exit 2;; esac
case "$MODE" in
  rehearsal)
    R="$S/rt-apply"
    mkdir "$R"
    T="$R/export"
    TOOLS="$R/tools"
    mkdir "$T" "$TOOLS"
    git -C "$WT" archive "$B" | tar -x -C "$T"
    export REHEARSAL_ROOT="$R"
    SNAPROOT="$R/snap"
    ;;
  executor)
    T="$WT"
    TOOLS="$STATE/exec-tools"
    test "$(git -C "$T" rev-parse HEAD)" = "$B"
    test -z "$(git -C "$T" status --porcelain -- cmd host docs app)"
    rm -rf "$TOOLS"
    mkdir -p "$TOOLS"
    SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
fence() {
  awk -v label="$1" '$0 == "````" label {p=1; next} p && $0 == "````" {exit} p' "$PLAN" > "$2"
  test -s "$2"
}
for name in accept.sh gates.sh snapshot.sh env.sh selectors.sh callers.sh outside.sh commit-guards.sh named-mutants.sh; do
  fence "bash $name" "$TOOLS/$name"
done
for name in bounded.py failset.py mutate.py mkpatch.py; do
  fence "python $name" "$TOOLS/$name"
done
fence 'json mutants.json' "$TOOLS/mutants.json"
for name in changed-M1 changed-M2 named-mutant-ids.txt; do
  fence "text $name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
for M in M1 M2; do
  fence "diff $M" "$TOOLS/$M.patch"
  (cd "$T" && /usr/bin/patch -p1 -E --dry-run < "$TOOLS/$M.patch") > "$TOOLS/$M.dry-run" 2>&1
  if grep -Eiq 'offset|fuzz|FAILED|reject' "$TOOLS/$M.dry-run"; then
    cat "$TOOLS/$M.dry-run"
    exit 1
  fi
  (cd "$T" && /usr/bin/patch -p1 -E < "$TOOLS/$M.patch")
  echo "APPLY_OK $M"
  /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
  SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$SNAPROOT" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M"
  if [ "$MODE" = rehearsal ]; then
    for d in cmd host docs app; do
      if [ -d "$T/$d" ] || [ -d "$S/st-$M/$d" ]; then
        diff -r "$T/$d" "$S/st-$M/$d" > "$R/diff-$M-$d"
        echo "ROUNDTRIP_DIFF_OK $M $d"
      else
        echo "ROUNDTRIP_ABSENT $M $d"
      fi
    done
    diff -r "$T" "$S/st-$M" > "$R/diff-$M-unfiltered"
    echo "ROUNDTRIP_DIFF_OK $M unfiltered"
  fi
  if [ "$M" = "$LAST" ]; then break; fi
done
echo "FINAL_APPLY_RC 0"
)
````

## 8. S10d — the remainder (not compiled in this run)

S10d is the browser half of S10c, built only on M2's read-back. Estimates use this sprint's measured rates (M2: ≈ 190 production lines for 650 total).

1. **Confirm link on the action card (≈ 90).** A `confirmHref` status field (`host/daemon/surface_operator_read.go`, set only for an awaiting action with a fresh issued card, same-origin `/surface/confirm/vr-<16 hex>`), rendered by the action card's `card.js` with the existing link allowlist; surfacepage asset hashes and CSP re-pinned; a daemon test for the field and its absence after the read-back.
2. **Chrome second gesture (≈ 240).** `TestOperatorStartWalkthroughInChrome`'s harness gains a finish flow on the same rig: the finish review on the one stable action URL, the key gesture, a runner turn that commits and issues the card, then the V3 card confirmed by the virtual authenticator as the second gesture from the card's link, and a runner turn that reads it back (M2) to the verified line; plus the expiry row (the card's last second vs `ExpiresAt`) and judge-447 C-01's on-page form (a finish review panel has no task field, `app.js:3502`). JS mutants are killed only by this Chrome test.
3. **QUICKSTART** extends the walkthrough to the second gesture, run as printed.

Measure the S10d size on compiled stages from `git diff -M --numstat <S10c merge> HEAD -- cmd host docs app`. S11 then takes the push itself from M2's reservation (read the exact remote ref first, push the approved SHA non-force, observe the step), the label, the PR and the record.

## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean, green stages `$S/st-M1` and `$S/st-M2` with `mkpatch.py` (`diff -u -N`, `a/`/`b/` labels). Each patch is incremental: M1 against the base export, M2 against M1. Both round-trip byte-identically onto a fresh export (§7 receipt).

### M1 — the carried findings

````diff M1
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -75,11 +75,7 @@
 	}
 	cas := operatorPreparationCAS(row)
 	if row.State == "awaiting-pr-confirmation" {
-		card, err := ro.OperatorFinishCard(ctx, cas)
-		if err != nil {
-			return err
-		}
-		return putFinishCard(e, c, h, card, row.Episode, src.clock())
+		return putFinishCard(e, c, h, cas, row.Episode, src.clock())
 	}
 	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
 	if err != nil {
@@ -117,7 +113,8 @@
 	if err != nil {
 		return errors.Join(errOperatorFinishCard, err)
 	}
-	return putFinishCard(e, c, h, card, row.Episode, src.clock())
+	cas.Generation++ // LinkOperatorFinishCard's CAS: the awaiting action's generation
+	return putFinishCard(e, c, h, cas, row.Episode, src.clock())
 }
 
 // liveRunner refuses unless this runner's heartbeat is the live one in the store it writes.
@@ -179,12 +176,19 @@
 }
 
 // putFinishCard is the runner's one V3 put: the row is the frozen card's own bytes, id,
-// challenge and expiry, both on issuance and when a restart finds the row absent. The store
-// refuses it while the action no longer awaits the card or another live request is pending.
-func putFinishCard(e serviceEnv, c runnerConfig, h store.OperatorHeartbeat, card store.OperatorFinishCard, episode string, now int64) error {
+// challenge and expiry, both on issuance and when a restart finds the row absent. It puts the
+// link receipt it reads back in the same writer (S10c, judge-453 m3-link-err): only a card the
+// action at cas awaits is ever put, so a link that did not land can never become a standalone
+// card. The store refuses it while the action no longer awaits the card or another live request
+// is pending.
+func putFinishCard(e serviceEnv, c runnerConfig, h store.OperatorHeartbeat, cas store.OperatorCAS, episode string, now int64) error {
 	err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
 		write, cancel := e.operatorContext(time.Second)
 		defer cancel()
+		card, err := db.OperatorFinishCard(write, cas)
+		if err != nil {
+			return err
+		}
 		if err := liveRunner(write, db, h); err != nil {
 			return err
 		}
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -219,6 +219,57 @@
 	if draws != 9 {
 		t.Fatalf("refusals drew randomness %d times, want 9", draws)
 	}
+	// S10c (judge-453 m3-link-err): only the link fails, because a concurrent writer moved the
+	// action while the card was frozen. The put must not run: the V3 table, the action and the
+	// commit are unchanged, so no unlinked standalone card exists.
+	t.Run("card/link-conflict", func(t *testing.T) {
+		saved := draws
+		before, rows := p.state(t), p.cardRows(t)
+		var generation int64
+		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT generation FROM operator_actions WHERE id=?", row.ID).Scan(&generation); err != nil {
+			t.Fatal(err)
+		}
+		*p.fetched = func() {
+			*p.fetched = nil
+			p.exec(t, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", row.ID)
+		}
+		err := p.run()
+		*p.fetched = nil
+		p.exec(t, "UPDATE operator_actions SET generation=? WHERE id=?", generation, row.ID)
+		// The test's own generation writes rewrite the credentials file (state[0]); the action,
+		// step and V3 rows (cardRows) and every other witness must be unchanged.
+		if after := p.state(t); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrOperatorConflict) ||
+			draws != saved+2 || !slices.Equal(after[1:], before[1:]) || p.cardRows(t) != rows {
+			t.Fatalf("link conflict: %v after %d draws", err, draws-saved)
+		}
+		draws = saved
+	})
+	// S10c (judge-453 Protected): a manifest naming a protected path freezes it into the card's
+	// Protected field, prompt and body. No claim admits one (operator_finish_runner.go), so the
+	// freeze is driven directly on the committed action; nothing is written.
+	t.Run("card/protected-freeze", func(t *testing.T) {
+		saved, rows := draws, p.cardRows(t)
+		defer func() { draws = saved }()
+		a, m, _, err := finishManifestForRow(f.c, row)
+		if err != nil {
+			t.Fatal(err)
+		}
+		auth, err := planOperatorFinishAuth(f.c, m.Remote.URL)
+		if err != nil {
+			t.Fatal(err)
+		}
+		m.Protected = []string{"protected/fixture.txt"}
+		frozen, err := f.env.freezeFinishCard(ctx, f.c, f.db, row, a, m, auth.Repo, false, f.now)
+		r, decodeErr := approval.DecodeVerb(frozen.Bytes)
+		checks, _ := operatorFinishBodyChecks(j.Checks, p.start.Checks)
+		body, renderErr := renderReportMarkdown(*p.report, f.c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA,
+			Protected: m.Protected, Finish: true})
+		if err != nil || decodeErr != nil || renderErr != nil || !slices.Equal(r.Protected, m.Protected) || r.Body != body ||
+			!strings.Contains(r.Body, "Protected paths changed: protected/fixture.txt") ||
+			!strings.Contains(r.Prompt, "protected/fixture.txt") || p.cardRows(t) != rows {
+			t.Fatalf("protected freeze: %v %v %v %+v", err, decodeErr, renderErr, r.Protected)
+		}
+	})
 
 	// Issue after the preparation proof expired: the commit is durable, so the signed deadline
 	// proves what was approved, and the card carries its own key's expiry (design §4.3 step 4).
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -114,6 +114,7 @@
 	checks, outcomes := 0, 0
 	activeID, statusHref := "", ""
 	reportDown, reportMalformed := false, false
+	var reportFetched func() // S10c: a concurrent writer while the runner reads the report
 	original := finishClient
 	t.Cleanup(func() { finishClient = original })
 	finishClient = func(string) *client {
@@ -124,6 +125,9 @@
 					w.WriteHeader(http.StatusServiceUnavailable)
 					return
 				}
+				if reportFetched != nil {
+					reportFetched()
+				}
 				if reportMalformed {
 					raw, _ := json.Marshal(rep)
 					fmt.Fprintf(w, `%s,"exec_cache":true}`, raw[:len(raw)-1])
@@ -331,7 +335,7 @@
 
 	probe := finishRechecks{f: f, start: start, report: &rep, row: row, sign: func(msg []byte) []byte { return key.Sign(approval.OperatorActionNamespace, msg) },
 		run: run, bare: bare, trace: trace, change: change, effectTrace: effectTrace, startWire: startWire,
-		checks: &checks, outcomes: &outcomes, malformed: &reportMalformed}
+		checks: &checks, outcomes: &outcomes, malformed: &reportMalformed, fetched: &reportFetched}
 	probe.inputs(t)
 	probe.catalogue(t)
 	probe.claim(t, raw)
@@ -428,6 +432,7 @@
 	startWire                        []byte
 	checks, outcomes                 *int
 	malformed                        *bool
+	fetched                          *func()
 }
 
 // Observe the entire credentials store (including action generations, passkey
--- a/host/store/operator_finish_card_test.go
+++ b/host/store/operator_finish_card_test.go
@@ -241,6 +241,14 @@
 	if err := c.ConsumeVerbRequest(ctx, r.RequestID, r.Digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, 1100); err != nil ||
 		vrGet(t, c, r.RequestID).Outcome != VerbOutcomeApproved {
 		t.Fatalf("schema-9 standalone consume: %v", err)
+	}
+	// S10c (judge-453): PutVerbRequest's linked-card guard is schema 10's. A schema-9 put skips it
+	// and keeps V3's standalone S3: a newer request supersedes the episode's pending one.
+	older, newer := vrRow(t, 2, "w1", 1200), vrRow(t, 3, "w1", 1300)
+	vrPut(t, c, older, 1200)
+	vrPut(t, c, newer, 1300)
+	if got := vrGet(t, c, older.RequestID); got.Outcome != VerbOutcomeSuperseded || vrGet(t, c, newer.RequestID).Outcome != "" {
+		t.Fatalf("schema-9 put is not standalone: %+v", got)
 	}
 }
 
````

### M2 — read-back with the card's own bytes, F6 and the push reservation

````diff M2
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -75,6 +75,15 @@
 	}
 	cas := operatorPreparationCAS(row)
 	if row.State == "awaiting-pr-confirmation" {
+		card, err := ro.OperatorFinishCard(ctx, cas)
+		if err != nil {
+			return err
+		}
+		// The selector chose it for a lost row (re-put) or an approved one (read-back); a row it
+		// cannot read is the read-back's refusal, never a re-put.
+		if _, found, err := ro.VerbRequest(ctx, card.Request); err != nil || found {
+			return e.readBackFinishCard(ctx, c, h, src, ro, row, m, cas, card)
+		}
 		return putFinishCard(e, c, h, cas, row.Episode, src.clock())
 	}
 	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
@@ -126,30 +135,41 @@
 	return nil
 }
 
-// freezeFinishCard builds the canonical V3 request from the actual commit and body (§1.5
-// premises 1, 2 and 4) and draws its id and challenge. Nothing is written.
-func (e serviceEnv) freezeFinishCard(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
-	a approval.OperatorAction, m store.OperatorFinishReview, repo string, hasLabel bool, now int64) (store.OperatorFinishCard, error) {
-	var card store.OperatorFinishCard
+// finishCardBody is the PR body of the actual commit (§1.5 premise 4) from the journal, the
+// episode start and the live report: freezeFinishCard freezes it, and F6 recomputes it.
+func finishCardBody(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
+	m store.OperatorFinishReview) (store.OperatorFinishJournal, *store.EpisodeStart, string, error) {
 	// The selector and LinkOperatorFinishCard both require the observed local-commit-done SHA.
 	j, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
 	if err != nil {
-		return card, errOperatorFinishUncertain
+		return j, nil, "", errOperatorFinishUncertain
 	}
 	start, err := ro.EpisodeStart(ctx, m.Episode)
 	if err != nil || start == nil || start.Remote != m.Remote || start.Base != m.Base {
-		return card, errOperatorFinishUncertain
+		return j, nil, "", errOperatorFinishUncertain
 	}
 	checks, err := operatorFinishBodyChecks(j.Checks, m.Checks)
 	if err != nil {
-		return card, err
+		return j, nil, "", err
 	}
 	_, rep, err := fetchReport(ctx, finishClient(c.Address), m.Episode)
 	if err != nil || rep.Episode != m.Episode {
-		return card, errors.Join(errOperatorFinishCard, errOperatorFinishEligibility)
+		return j, nil, "", errOperatorFinishEligibility
 	}
 	body, err := renderReportMarkdown(rep, c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA,
 		Unattributed: m.Unattributed, Protected: m.Protected, Finish: true})
+	return j, start, body, err
+}
+
+// freezeFinishCard builds the canonical V3 request from the actual commit and body (§1.5
+// premises 1, 2 and 4) and draws its id and challenge. Nothing is written.
+func (e serviceEnv) freezeFinishCard(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
+	a approval.OperatorAction, m store.OperatorFinishReview, repo string, hasLabel bool, now int64) (store.OperatorFinishCard, error) {
+	var card store.OperatorFinishCard
+	j, start, body, err := finishCardBody(ctx, c, ro, row, m)
+	if errors.Is(err, errOperatorFinishUncertain) || errors.Is(err, errOperatorFinishJournalBody) {
+		return card, err
+	}
 	if err != nil {
 		return card, errors.Join(errOperatorFinishCard, err)
 	}
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -25,7 +25,7 @@
 )
 
 // cardRows is the V3 and link witness beside p.state: the action's state, generation and v3_id,
-// every v3-card step and every verb_requests row.
+// every v3-card step, every verb_requests row and (S10c) every push reservation.
 func (p finishRechecks) cardRows(t *testing.T) string {
 	t.Helper()
 	ctx, stop := p.f.env.operatorContext(activationTestBudget)
@@ -34,7 +34,8 @@
 	if err := p.f.worktreeStartRig.db.QueryRowContext(ctx, `SELECT
   (SELECT group_concat(state||generation||quote(v3_id), ';') FROM operator_actions WHERE kind='finish') || '|' ||
   coalesce((SELECT group_concat(identity||hex(receipt), ';') FROM operator_action_steps WHERE kind='v3-card'), '') || '|' ||
-  coalesce((SELECT group_concat(request_id||hex(request)||challenge||expires_at||quote(outcome), ';') FROM verb_requests), '')`).Scan(&out); err != nil {
+  coalesce((SELECT group_concat(request_id||hex(request)||challenge||expires_at||quote(outcome), ';') FROM verb_requests), '') || '|' ||
+  coalesce((SELECT group_concat(identity||phase||version||quote(owner), ';') FROM operator_action_steps WHERE kind='push'), '')`).Scan(&out); err != nil {
 		t.Fatal(err)
 	}
 	return out
@@ -360,7 +361,7 @@
 		if err != nil || r.Body != body || !strings.Contains(r.Prompt, "label: ailang-world (will be created)") {
 			t.Fatalf("card body is not the terminal's render of the journal: %v", err)
 		}
-		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + frozen.Request + " issued at /surface/confirm/" + frozen.Request + "; the runner does not read it back yet"
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + frozen.Request + " issued at /surface/confirm/" + frozen.Request + "; the runner reads it back after a key confirms it"
 		if got := reason(); got != "L"+line[1:] {
 			t.Fatalf("action status: %q", got)
 		}
--- a/cmd/ailang-worldd/operator_finish_readback.go
+++ b/cmd/ailang-worldd/operator_finish_readback.go
@@ -0,0 +1,119 @@
+package main
+
+// Row 243 V4 S10c (design §4.3 F1 step 4, §3.3 finish body and PR prompt and Git push, §5.4
+// TestOperatorFinishCardRefusal, TestOperatorFinishRejectReuse, TestOperatorFinishOwnBytes and
+// TestOperatorFinishPreDispatchFence): the runner reads back a key's confirmation of its linked
+// card with its own frozen bytes, re-runs F6 and records the one durable outcome, the push
+// reservation. Nothing is pushed here; the push, label, PR, record, detach and revoke are S11.
+
+import (
+	"context"
+	"encoding/hex"
+	"errors"
+	"fmt"
+	"path/filepath"
+	"strings"
+	"syscall"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+var errOperatorFinishApproval = errors.New("the PR confirmation does not verify; the local commit is retained")
+
+var errOperatorFinishPreDispatch = errors.New("finish inputs changed after the PR confirmation (F6); the local commit is retained, request fresh review")
+
+// readBackFinishCard verifies the consumed V3 row of an awaiting action against the frozen card
+// alone (digest, challenge, expiry, request id and the enrolled key, never the served row's
+// values), reads the world decision back over the card's own scope, then, under the episode lock,
+// runs F6 and reserves the push in one store transaction. It never consults a reusable typed or
+// another action's approval (finishReusableApproval). The frozen scope's +900 s is not a
+// deadline here; the card's own expiry is (S10b plan §8 item 0). Like issuance, the action may
+// be a previous runner process's: the write proves this runner's heartbeat is the live one and
+// keeps the action's recorded owner.
+func (e serviceEnv) readBackFinishCard(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource,
+	ro *store.Credentials, row store.OperatorActionRow, m store.OperatorFinishReview, cas store.OperatorCAS, card store.OperatorFinishCard) error {
+	r, err := approval.DecodeVerb(card.Bytes)
+	digest, digestErr := hex.DecodeString(card.Digest)
+	challenge, challengeErr := hex.DecodeString(card.Challenge)
+	if err != nil || digestErr != nil || challengeErr != nil || len(digest) != 32 || len(challenge) != 32 {
+		return errOperatorFinishUncertain
+	}
+	own := verbOwn{id: card.Request, ep: row.Episode, digest: [32]byte(digest), challenge: [32]byte(challenge), expires: card.ExpiresAt}
+	v3, refusal, err := pollVerbRequest(runnerDB(c.Credentials), own, src.clock())
+	switch {
+	case err != nil:
+		return errors.Join(errOperatorFinishApproval, err)
+	case refusal != "":
+		return fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
+	case v3.Outcome != store.VerbOutcomeApproved:
+		return fmt.Errorf("%w: request %s is not approved", errOperatorFinishApproval, card.Request)
+	}
+	if refusal := readBackFinishDecision(worldReader{ctx: ctx, c: finishClient(c.Address)}, v3.DecisionRef, v3.ApprovedBy, r.Scope); refusal != "" {
+		return fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
+	}
+	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
+	if errors.Is(err, syscall.EWOULDBLOCK) {
+		return operatorFinishBusy(row.ID)
+	}
+	if err != nil {
+		return err
+	}
+	defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent to F6's reads.
+	if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {
+		return err
+	}
+	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		if err := liveRunner(write, db, h); err != nil {
+			return err
+		}
+		return db.ReserveOperatorFinishPush(write, cas, row.Owner, card, v3.ApprovedBy, v3.DecisionRef, src.clock())
+	})
+	if err != nil {
+		return errors.Join(errOperatorFinishApproval, err)
+	}
+	return nil
+}
+
+// finishPreDispatchFence is F6, immediately before the push reservation and under the episode
+// lock: the episode's worktree of the start's repository (one branch per worktree, so it is the
+// approved one), its remote is the approved one, HEAD is on the approved branch at the
+// approved commit, whose subject is the card's title, and the body recomputed from the journal,
+// start and live report is the card's body. Any change keeps the commit and asks for fresh review.
+func finishPreDispatchFence(ctx context.Context, c runnerConfig, src operatorStartSource, ro *store.Credentials,
+	row store.OperatorActionRow, m store.OperatorFinishReview, card store.OperatorFinishCard, r approval.VerbRequest) error {
+	_, start, body, err := finishCardBody(ctx, c, ro, row, m)
+	if err != nil {
+		return errors.Join(errOperatorFinishPreDispatch, err)
+	}
+	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
+	if err != nil {
+		return errors.Join(errOperatorFinishPreDispatch, err)
+	}
+	g, err := openOperatorFinishGit(auth, filepath.Join(src.workspace, m.Episode), start.Repo, nil)
+	if err != nil {
+		return errOperatorFinishPreDispatch
+	}
+	if _, err := g.config(ctx, start); err != nil {
+		return errOperatorFinishPreDispatch
+	}
+	branch, err := g.git(ctx, nil, nil, "symbolic-ref", "HEAD")
+	if err != nil || strings.TrimSpace(branch) != "refs/heads/"+start.Branch {
+		return errOperatorFinishPreDispatch
+	}
+	head, err := g.git(ctx, nil, nil, "rev-parse", "--verify", "HEAD")
+	if err != nil || strings.TrimSpace(head) != card.SHA {
+		return errOperatorFinishPreDispatch
+	}
+	subject, err := g.git(ctx, nil, nil, "log", "-1", "--format=%s", "HEAD")
+	if err != nil || strings.TrimSpace(subject) != r.Title {
+		return errOperatorFinishPreDispatch
+	}
+	if body != r.Body {
+		return errOperatorFinishPreDispatch
+	}
+	return nil
+}
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -0,0 +1,248 @@
+package main
+
+// Row 243 V4 S10c (design §4.3 F1 step 4, §5.4 TestOperatorFinishCardRefusal,
+// TestOperatorFinishRejectReuse, TestOperatorFinishOwnBytes and TestOperatorFinishPreDispatchFence):
+// a key confirms the runner's linked card on the real daemon route; a new runner process reads it
+// back with the frozen card's own bytes, runs F6 under the episode lock and reserves the push once.
+// Every refusal keeps the commit, the eight-part state, the link and V3 rows and writes no
+// reservation; nothing pushes, labels, opens a PR or records.
+
+import (
+	"encoding/hex"
+	"encoding/json"
+	"errors"
+	"fmt"
+	"os"
+	"slices"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func (p finishRechecks) readBack(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
+	r, decodeErr := approval.DecodeVerb(card.Bytes)
+	if err != nil || decodeErr != nil || awaiting.State != "awaiting-pr-confirmation" {
+		t.Fatalf("no awaiting card to confirm: %v %v %s", err, decodeErr, awaiting.State)
+	}
+	restart := func(nonce string) {
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", nonce)
+		f.h.Owner.Nonce = nonce
+	}
+	at := func(now int64) func() {
+		saved := f.now
+		f.now = now
+		return func() { f.now = saved }
+	}
+	reservedYet := false
+	refuse := func(name string, want error, text string, setup func() func()) {
+		t.Helper()
+		t.Run("readback/"+name, func(t *testing.T) {
+			undo := setup()
+			before, rows := p.state(t), p.cardRows(t)
+			err := p.run()
+			after, afterRows := p.state(t), p.cardRows(t)
+			undo()
+			if !errors.Is(err, want) || !strings.Contains(fmt.Sprint(err), text) || after != before || afterRows != rows ||
+				strings.Contains(afterRows, "@sha256:") != reservedYet ||
+				(want == errOperatorFinishApproval || want == errOperatorFinishPreDispatch) && finishRefusal(err) != want.Error() {
+				t.Fatalf("%s: %v, want %v (%q) with nothing written", name, err, want, text)
+			}
+		})
+	}
+	v3sql := func(set string, args ...any) func() func() {
+		return func() func() {
+			v, _, err := f.db.VerbRequest(ctx, card.Request)
+			if err != nil {
+				t.Fatal(err)
+			}
+			p.exec(t, "UPDATE verb_requests SET "+set+" WHERE request_id=?", append(args, card.Request)...)
+			return func() {
+				p.exec(t, `UPDATE verb_requests SET digest=?, challenge=?, expires_at=?, created_at=?, approved_by=?, decision_ref=?,
+					consumed_at=nullif(?,0), outcome=nullif(?,'') WHERE request_id=?`, v.Digest, v.Challenge, v.ExpiresAt, v.CreatedAt,
+					nullable(v.ApprovedBy), nullable(v.DecisionRef), v.ConsumedAt, v.Outcome, card.Request)
+			}
+		}
+	}
+
+	// Before a key confirms it: a pending, superseded or other request is never read back.
+	refuse("pending", store.ErrOperatorMissing, "", func() func() { return func() {} })
+	refuse("superseded", store.ErrOperatorMissing, "", v3sql("consumed_at=?, outcome='superseded'", card.CreatedAt+5))
+	// TestOperatorFinishRejectReuse: another request's approval for the episode is not this card's.
+	refuse("other-approval", store.ErrOperatorMissing, "", func() func() {
+		p.exec(t, `INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at, consumed_at, outcome,
+			approved_by, artifact, decision_ref) SELECT 'vr-00000000000000aa', request, digest, challenge, episode_id, created_at, expires_at, ?,
+			'approved', 'ssh:finish-operator-fixture', x'01', 'sha256:'||hex(randomblob(32)) FROM verb_requests WHERE request_id=?`, card.CreatedAt+5, card.Request)
+		return func() { p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-00000000000000aa'") }
+	})
+
+	// The key confirms the linked card through the real daemon route (C8b live), 10 s in.
+	digest, _ := hex.DecodeString(card.Digest)
+	challenge, _ := hex.DecodeString(card.Challenge)
+	message, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	undo := at(card.CreatedAt + 10)
+	p.request("POST", "/surface/confirm/"+card.Request, map[string]any{"v": 1, "digest": card.Digest, "sshsig": string(p.signVerb(message))}, nil)
+	undo()
+	v3, ok, err := f.db.VerbRequest(ctx, card.Request)
+	if err != nil || !ok || v3.Outcome != store.VerbOutcomeApproved || v3.ApprovedBy != awaiting.ApprovedBy {
+		t.Fatalf("the daemon did not approve the linked card: %+v %v %v", v3, ok, err)
+	}
+	var decision struct{ Payload []byte }
+	p.request("GET", "/v1/objects/"+v3.DecisionRef+"?payload=true", nil, &decision)
+	var decided struct{ RequestRef string }
+	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
+		t.Fatalf("decision object: %v", err)
+	}
+	// Item 0 (S10b plan §8): a new runner process reads it back; the action keeps its owner.
+	restart("restarted-runner-4")
+	defer at(card.CreatedAt + 20)()
+
+	// TestOperatorFinishCardRefusal and TestOperatorFinishOwnBytes.
+	refuse("expired", store.ErrOperatorMissing, "", func() func() { return at(card.ExpiresAt) })
+	refuse("wrong-v3-id", store.ErrOperatorMissing, "", func() func() {
+		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ff' WHERE id=?", row.ID)
+		return func() { p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", card.Request, row.ID) }
+	})
+	refuse("failed-read", errOperatorFinishApproval, "", v3sql("expires_at='unreadable'"))
+	refuse("wrong-digest", errOperatorFinishApproval, "is not the one this finish made", v3sql("digest=?", strings.Repeat("0", 64)))
+	refuse("wrong-challenge", errOperatorFinishApproval, "is not the one this finish made", v3sql("challenge=?", strings.Repeat("1", 64)))
+	refuse("wrong-expiry", errOperatorFinishApproval, "is not the one this finish made", v3sql("expires_at=expires_at+1"))
+	refuse("wrong-key", errOperatorFinishApproval, "the row says ssh:other-fixture", v3sql("approved_by='ssh:other-fixture'"))
+	refuse("revoked-key", errOperatorFinishApproval, "", func() func() {
+		p.exec(t, "UPDATE approvers SET revoked_at=? WHERE name='finish-operator-fixture'", card.CreatedAt+15)
+		return func() { p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name='finish-operator-fixture'") }
+	})
+	refuse("decision-not-approval", errOperatorFinishApproval, "not a finish approval decision", v3sql("decision_ref=?", decided.RequestRef))
+	refuse("live-owner", store.ErrOperatorRunner, "", func() func() {
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", awaiting.Owner)
+		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
+	})
+	refuse("episode-busy", store.ErrOperatorConflict, "", func() func() {
+		held, err := store.OpenOperatorEpisodeLock(f.creds, row.Episode)
+		if err != nil {
+			t.Fatalf("could not hold the episode turn: %v", err)
+		}
+		return func() { _ = held.Close() }
+	})
+	refuse("episode-lock-unsafe", store.ErrOperatorConflict, "unsafe episode lock", func() func() {
+		path := store.OperatorEpisodeLockPath(f.creds, row.Episode)
+		if err := os.Chmod(path, 0644); err != nil {
+			t.Fatal(err)
+		}
+		return func() {
+			if err := os.Chmod(path, 0600); err != nil {
+				t.Fatal(err)
+			}
+		}
+	})
+	// TestOperatorFinishPreDispatchFence: each final comparison, then a fresh review.
+	git := func(args ...string) string {
+		return presetGit(t, f.f.r.f, append([]string{"-C", f.path()}, args...)...)
+	}
+	branch := "refs/heads/" + p.start.Branch
+	refuse("f6-remote", errOperatorFinishPreDispatch, "", func() func() {
+		git("remote", "set-url", p.start.Remote.Name, "https://github.com/fixture/changed.git")
+		return func() { git("remote", "set-url", p.start.Remote.Name, p.start.Remote.URL) }
+	})
+	refuse("f6-branch", errOperatorFinishPreDispatch, "", func() func() {
+		git("update-ref", "refs/heads/f6-other", card.SHA)
+		git("symbolic-ref", "HEAD", "refs/heads/f6-other")
+		return func() {
+			git("symbolic-ref", "HEAD", branch)
+			git("update-ref", "-d", "refs/heads/f6-other")
+		}
+	})
+	commit := func(subject string) func() func() {
+		return func() func() {
+			git("-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-q", "--allow-empty", "--no-verify", "-m", subject)
+			return func() { git("update-ref", branch, card.SHA) }
+		}
+	}
+	refuse("f6-head-same-title", errOperatorFinishPreDispatch, "", commit(r.Title))
+	refuse("f6-head-new-title", errOperatorFinishPreDispatch, "", commit("another subject"))
+	refuse("f6-body", errOperatorFinishPreDispatch, "", func() func() {
+		saved := p.report.Writes.Written
+		p.report.Writes.Written = append(slices.Clone(saved), daemon.ReportWrite{Path: "late-change.txt", Op: "write", Count: 1})
+		return func() { p.report.Writes.Written = saved }
+	})
+	refuse("f6-report", errOperatorFinishPreDispatch, "", func() func() {
+		*p.malformed = true
+		return func() { *p.malformed = false }
+	})
+	// A concurrent writer moves the action between F6 and the reservation: the CAS refuses.
+	t.Run("readback/stale-generation", func(t *testing.T) {
+		before, rows := p.state(t), p.cardRows(t)
+		var generation int64
+		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT generation FROM operator_actions WHERE id=?", row.ID).Scan(&generation); err != nil {
+			t.Fatal(err)
+		}
+		*p.fetched = func() {
+			*p.fetched = nil
+			p.exec(t, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", row.ID)
+		}
+		err := p.run()
+		*p.fetched = nil
+		p.exec(t, "UPDATE operator_actions SET generation=? WHERE id=?", generation, row.ID)
+		if after := p.state(t); !errors.Is(err, errOperatorFinishApproval) || !errors.Is(err, store.ErrOperatorConflict) ||
+			!slices.Equal(after[1:], before[1:]) || p.cardRows(t) != rows {
+			t.Fatalf("stale generation: %v", err)
+		}
+	})
+
+	// The last second of the card: the approval is 589 s old and the reservation lands, once.
+	t.Run("readback/reserved", func(t *testing.T) {
+		defer at(card.ExpiresAt - 1)()
+		before := p.state(t)
+		if err := p.run(); err != nil {
+			t.Fatalf("verified read-back did not reserve the push: %v", err)
+		}
+		after, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		reserved, journalErr := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(after))
+		again, _, v3Err := f.db.VerbRequest(ctx, card.Request)
+		if err != nil || journalErr != nil || v3Err != nil || after.State != "awaiting-pr-confirmation" || after.Owner != awaiting.Owner ||
+			after.Generation != awaiting.Generation+1 || after.V3ID != card.Request || reserved.Push != card.Request+"@"+v3.DecisionRef ||
+			reserved.Commit != j.Commit || !slices.Equal(again.Request, card.Bytes) || again.Outcome != store.VerbOutcomeApproved {
+			t.Fatalf("push reservation: %+v %+v %v %v %v", after, reserved, err, journalErr, v3Err)
+		}
+		if now := p.state(t); !slices.Equal(now[1:], before[1:]) {
+			t.Fatal("the read-back changed the commit, refs, remote or effect trace")
+		}
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted, and the runner does not push yet"
+		if got := reason(); got != "L"+line[1:] {
+			t.Fatalf("action status: %q", got)
+		}
+		// QUICKSTART's printed finish-status line after a key confirms, run exactly as printed (rule 3k).
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-readback-fixture -->\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(example)
+		var out, errOut syncBuffer
+		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); !found || !closed || printed != line ||
+			rc != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
+			t.Fatalf("finish-status lost the verified card: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
+		}
+		reservedYet = true
+	})
+	// Once its outcome is durable the read-back never runs again.
+	refuse("once", store.ErrOperatorMissing, "", func() func() { return at(card.CreatedAt + 30) })
+}
+
+func nullable(s string) any {
+	if s == "" {
+		return nil
+	}
+	return s
+}
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -119,6 +119,11 @@
 	t.Cleanup(func() { finishClient = original })
 	finishClient = func(string) *client {
 		return memoryDaemon(func(w http.ResponseWriter, r *http.Request) {
+			// S10c: the read-back's world decision, read from the real daemon (read-only).
+			if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/objects/") {
+				fmt.Fprint(w, request("GET", r.URL.RequestURI(), nil, nil))
+				return
+			}
 			switch r.URL.Path {
 			case "/v1/episodes/" + start.Episode + "/report":
 				if reportDown {
@@ -335,7 +340,8 @@
 
 	probe := finishRechecks{f: f, start: start, report: &rep, row: row, sign: func(msg []byte) []byte { return key.Sign(approval.OperatorActionNamespace, msg) },
 		run: run, bare: bare, trace: trace, change: change, effectTrace: effectTrace, startWire: startWire,
-		checks: &checks, outcomes: &outcomes, malformed: &reportMalformed, fetched: &reportFetched}
+		checks: &checks, outcomes: &outcomes, malformed: &reportMalformed, fetched: &reportFetched, request: request,
+		signVerb: func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }}
 	probe.inputs(t)
 	probe.catalogue(t)
 	probe.claim(t, raw)
@@ -412,6 +418,12 @@
 	})
 	// S10b: the next turn issues the linked V3 card and never replays a check or the commit.
 	probe.card(t, row, j, func() string {
+		status.Reason = ""
+		request("GET", status.StatusHref, nil, &status)
+		return status.Reason
+	})
+	// S10c: a key confirms the card on the real daemon; the runner reads it back and reserves the push.
+	probe.readBack(t, row, j, func() string {
 		status.Reason = ""
 		request("GET", status.StatusHref, nil, &status)
 		return status.Reason
@@ -433,6 +445,8 @@
 	checks, outcomes                 *int
 	malformed                        *bool
 	fetched                          *func()
+	request                          func(method, path string, input any, out any) string
+	signVerb                         func([]byte) []byte
 }
 
 // Observe the entire credentials store (including action generations, passkey
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -383,8 +383,10 @@
 	if j.OpenCheck || j.CommitPhase == "reserved" {
 		fmt.Fprintln(out, errOperatorFinishUncertain)
 	}
-	if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner does not read it back yet")
+	if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted, and the runner does not push yet")
+	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner reads it back after a key confirms it")
 	} else if j.Commit.State == store.OperatorLocalCommitDone {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation has not been issued")
 	} else if j.Commit.State == "commit-failed" {
--- a/cmd/ailang-worldd/operator_runner.go
+++ b/cmd/ailang-worldd/operator_runner.go
@@ -185,7 +185,7 @@
 }
 
 func finishRefusal(err error) string {
-	for _, class := range []error{errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
+	for _, class := range []error{errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
 		errOperatorFinishFence, errOperatorFinishCheck, errOperatorFinishUncertain, errOperatorCommitFailed} {
 		if errors.Is(err, class) {
 			return class.Error()
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2212,12 +2212,27 @@
 
 <!-- operator-finish-card-fixture -->
 ```text
-local commit COMMIT-SHA retained; PR confirmation REQUEST-ID issued at /surface/confirm/REQUEST-ID; the runner does not read it back yet
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID issued at /surface/confirm/REQUEST-ID; the runner reads it back after a key confirms it
 ```
 
-The runner does not yet read a confirmation back, push or open the pull
-request; that comes in a later sprint, so the commit is kept either way and the
-line above stays the same after a key confirms the card. If the runner process
+Confirm the card with the enrolled key at that path before it expires. On its
+next turn the runner reads the confirmation back with its own frozen request
+(never the stored row's values), checks that the worktree is still on the
+approved branch and commit with the approved remote, title and body, and
+admits the push. The action card and `finish-status` then print:
+
+<!-- operator-finish-readback-fixture -->
+```text
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted, and the runner does not push yet
+```
+
+The runner does not push or open the pull request yet; that comes in a later
+sprint, so the commit is kept either way. If the confirmation does not verify,
+the runner prints `the PR confirmation does not verify; the local commit is
+retained` on each turn. If the worktree, remote, title or body changed after the
+review, it prints `finish inputs changed after the PR confirmation (F6); the
+local commit is retained, request fresh review`. Either way it admits nothing.
+A card that expires before the runner admits the push is never read back. If the runner process
 restarts after the commit or before the request is stored, the new runner
 issues the card, or stores the same frozen request again while it is still
 valid; it never draws a new id or challenge. While another request for the
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -139,8 +139,11 @@
 			status.LocalCommit = j.Commit.SHA
 			status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation has not been issued"
 			if row.State == "awaiting-pr-confirmation" {
-				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner does not read it back yet"
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner reads it back after a key confirms it"
 			}
+			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted, and the runner does not push yet"
+			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
 		case j.Commit.State == "commit-failed":
--- a/host/store/operator_finish.go
+++ b/host/store/operator_finish.go
@@ -30,6 +30,7 @@
 	CommitKey   OperatorStepKey
 	CommitPhase string
 	OpenCheck   bool
+	Push        string // S10c: the reserved push's identity, request@decision, once a read-back verified the card
 }
 
 // ReadOperatorFinishJournal projects only typed check and commit receipts.
@@ -41,7 +42,7 @@
 	}
 	rows, err := c.db.QueryContext(ctx, `SELECT s.kind,s.identity,s.phase,s.version,s.owner,s.receipt
 		FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id
-		WHERE a.id=? AND a.generation=? AND a.digest=? AND a.kind='finish' AND s.kind IN ('checks','commit')
+		WHERE a.id=? AND a.generation=? AND a.digest=? AND a.kind='finish' AND s.kind IN ('checks','commit','push')
 		ORDER BY s.rowid`, action.ID, action.Generation, action.Digest[:])
 	if err != nil {
 		return out, err
@@ -67,6 +68,8 @@
 				}
 			}
 			out.CommitKey, out.CommitPhase = key, phase
+		case key.Kind == "push":
+			out.Push = key.Identity
 		case phase == "reserved":
 			out.OpenCheck = true
 		default:
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -141,7 +141,9 @@
 // (S10 plan §1.5 premise 3), which NextOperatorFinish never revisits: an owned
 // finish action with an observed local commit and no frozen card yet, or an
 // awaiting action whose fresh frozen card has no V3 row and no live pending
-// competitor for the episode (design §3.3). It selects by the action's own
+// competitor for the episode (design §3.3), or (S10c) an awaiting action whose
+// fresh card's V3 row was approved and whose push is not yet reserved, for the
+// read-back; once reserved it is never selected again. It selects by the action's own
 // recorded owner, as NextOperatorFinish does: the caller acts on it only while
 // its own heartbeat is the live one (one kernel runner lock), so a previous
 // runner process's action is recovered and a live runner's is never taken.
@@ -157,8 +159,10 @@
 		OR state='awaiting-pr-confirmation'
 		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
 			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')>?)
-		AND NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
-			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?))
+		AND (NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
+			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?)
+		OR EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id AND v.outcome='approved')
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push')))
 		ORDER BY created_at,id LIMIT 1`, now, now))
 }
 
@@ -187,3 +191,54 @@
 	}
 	return nil
 }
+
+// ReserveOperatorFinishPush is a verified read-back's durable outcome (design
+// §4.3 F1 steps 4 and 6, §3.3 Git push): in one transaction the awaiting
+// finish action at cas, under owner, whose linked card is exactly card and
+// whose V3 row holds card's own bytes approved by approvedBy with decision,
+// gets its one reserved push step, keyed by the request and decision, and
+// its generation advances. The write admission deadline is the card's own
+// signed expiry; the frozen scope's +900 s is not one (S10b plan §8 item 0).
+// Nothing is pushed: the reservation admits the first remote write.
+func (c *Credentials) ReserveOperatorFinishPush(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard,
+	approvedBy, decision string, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	if owner == "" || approvedBy == "" || decision == "" || now < card.CreatedAt || now >= card.ExpiresAt {
+		return ErrOperatorInput
+	}
+	receipt, err := json.Marshal(card)
+	if err != nil {
+		return err
+	}
+	tx, err := c.db.BeginTx(ctx, nil)
+	if err != nil {
+		return err
+	}
+	defer func() { _ = tx.Rollback() }()
+	var admitted int
+	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM operator_actions a
+		JOIN operator_action_steps s ON s.action_id=a.id AND s.kind='v3-card' AND s.identity=a.v3_id AND s.owner=a.owner AND s.receipt=?
+		JOIN verb_requests v ON v.request_id=a.v3_id AND v.request=? AND v.digest=? AND v.challenge=? AND v.expires_at=?
+			AND v.outcome='approved' AND v.approved_by=? AND v.decision_ref=?
+		WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish' AND a.state='awaiting-pr-confirmation'
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=a.id AND p.kind='push')`,
+		receipt, card.Bytes, card.Digest, card.Challenge, card.ExpiresAt, approvedBy, decision,
+		cas.ID, cas.Digest[:], cas.Generation, owner).Scan(&admitted)
+	if err != nil {
+		return err
+	}
+	if admitted != 1 {
+		return ErrOperatorConflict
+	}
+	if _, err := tx.ExecContext(ctx, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
+		VALUES ('push', ?, ?, 'reserved', 1, ?, ?)`, card.Request+"@"+decision, cas.ID, owner, now); err != nil {
+		return fmt.Errorf("%w: %v", ErrOperatorConflict, err)
+	}
+	res, err := tx.ExecContext(ctx, `UPDATE operator_actions SET generation=generation+1 WHERE id=? AND generation=?`, cas.ID, cas.Generation)
+	if err := operatorChangedOne(res, err); err != nil {
+		return err
+	}
+	return tx.Commit()
+}
--- a/host/store/operator_finish_push_test.go
+++ b/host/store/operator_finish_push_test.go
@@ -0,0 +1,127 @@
+package store
+
+import (
+	"errors"
+	"strings"
+	"testing"
+)
+
+// Row 243 V4 S10c (design §4.3 F1 steps 4 and 6, §3.3 Git push): a verified read-back's one
+// durable outcome is the push reservation, in one transaction, only for the awaiting action's own
+// linked card whose V3 row is approved with that card's own bytes, before the card's expiry, once.
+// Every refusal writes nothing (cardState). The selector offers the approved card for read-back
+// until the push is reserved, and never a superseded or expired one.
+func TestOperatorFinishPushReservation(t *testing.T) {
+	ctx := testCtx(t)
+	const approver = "ssh:mark-ssh"
+	approved := func(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard) {
+		t.Helper()
+		c, cas, card := cardFixture(t)
+		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+			t.Fatal(err)
+		}
+		cas.Generation++
+		vrPut(t, c, card.Row("w1"), card.CreatedAt)
+		if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, approver, []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
+			t.Fatal(err)
+		}
+		return c, cas, card
+	}
+	selected := func(t *testing.T, c *Credentials, now int64) bool {
+		t.Helper()
+		_, err := c.NextOperatorFinishCard(ctx, now)
+		if err != nil && !errors.Is(err, ErrOperatorMissing) {
+			t.Fatal(err)
+		}
+		return err == nil
+	}
+	for _, tc := range []struct {
+		name   string
+		owner  string
+		edit   func(*OperatorCAS, *OperatorFinishCard, *string, *string, *int64)
+		update string
+		want   error
+	}{
+		{"owner", "other", nil, ``, ErrOperatorConflict},
+		{"no-owner", "", nil, ``, ErrOperatorInput},
+		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _, _ *string, _ *int64) { cas.Generation-- }, ``, ErrOperatorConflict},
+		{"digest-cas", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _, _ *string, _ *int64) { cas.Digest[0] ^= 1 }, ``, ErrOperatorConflict},
+		{"not-awaiting", "runner", nil, `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorConflict},
+		{"relinked", "runner", nil, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, ErrOperatorConflict},
+		{"card-owner", "runner", nil, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'v3-card'`, ErrOperatorConflict},
+		{"card-receipt", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _, _ *string, _ *int64) {
+			card.SHA = strings.Repeat("d", 40)
+		}, ``, ErrOperatorConflict},
+		{"request-bytes", "runner", nil, `UPDATE verb_requests SET request = x'00'`, ErrOperatorConflict},
+		{"row-digest", "runner", nil, `UPDATE verb_requests SET digest = '` + strings.Repeat("0", 64) + `'`, ErrOperatorConflict},
+		{"row-challenge", "runner", nil, `UPDATE verb_requests SET challenge = '` + strings.Repeat("1", 64) + `'`, ErrOperatorConflict},
+		{"row-expiry", "runner", nil, `UPDATE verb_requests SET expires_at = expires_at + 1`, ErrOperatorConflict},
+		{"row-superseded", "runner", nil, `UPDATE verb_requests SET outcome = 'superseded', approved_by = NULL, artifact = NULL, decision_ref = NULL`, ErrOperatorConflict},
+		{"row-missing", "runner", nil, `DELETE FROM verb_requests`, ErrOperatorConflict},
+		{"approver", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, by, _ *string, _ *int64) { *by = "ssh:other" }, ``, ErrOperatorConflict},
+		{"no-approver", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, by, _ *string, _ *int64) { *by = "" }, ``, ErrOperatorInput},
+		{"decision", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, _, d *string, _ *int64) {
+			*d = "sha256:" + strings.Repeat("e5", 32)
+		}, ``, ErrOperatorConflict},
+		{"no-decision", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, _, d *string, _ *int64) { *d = "" }, ``, ErrOperatorInput},
+		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _, _ *string, now *int64) { *now = card.ExpiresAt }, ``, ErrOperatorInput},
+		{"before-card", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _, _ *string, now *int64) { *now = card.CreatedAt - 1 }, ``, ErrOperatorInput},
+		{"reserved", "runner", nil, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
+			SELECT 'push', 'other', id, 'reserved', 1, owner, 1600 FROM operator_actions`, ErrOperatorConflict},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := approved(t)
+			by, decision, now := approver, vrDecision, card.ExpiresAt-1
+			if tc.edit != nil {
+				tc.edit(&cas, &card, &by, &decision, &now)
+			}
+			if tc.update != "" {
+				operatorExec(t, c, tc.update)
+			}
+			before := cardState(t, c)
+			if err := c.ReserveOperatorFinishPush(ctx, cas, tc.owner, card, by, decision, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
+				t.Fatalf("%s: %v, want %v without a write", tc.name, err, tc.want)
+			}
+		})
+	}
+	t.Run("admitted-once", func(t *testing.T) {
+		c, cas, card := approved(t)
+		if !selected(t, c, card.ExpiresAt-1) || selected(t, c, card.ExpiresAt) {
+			t.Fatal("the approved card is offered for read-back only while it is fresh")
+		}
+		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); err != nil {
+			t.Fatal(err)
+		}
+		var identity, phase, owner string
+		var generation int64
+		if err := c.db.QueryRow(`SELECT s.identity, s.phase, s.owner, a.generation FROM operator_action_steps s JOIN operator_actions a ON a.id = s.action_id
+			WHERE s.kind = 'push' AND a.state = 'awaiting-pr-confirmation'`).Scan(&identity, &phase, &owner, &generation); err != nil ||
+			identity != card.Request+"@"+vrDecision || phase != "reserved" || owner != "runner" || generation != cas.Generation+1 {
+			t.Fatalf("push reservation: %q %q %q %d %v", identity, phase, owner, generation, err)
+		}
+		j, err := c.ReadOperatorFinishJournal(ctx, OperatorCAS{ID: cas.ID, Digest: cas.Digest, Generation: generation})
+		if err != nil || j.Push != identity || j.OpenCheck {
+			t.Fatalf("journal lost the reservation: %+v %v", j, err)
+		}
+		before := cardState(t, c)
+		cas.Generation++
+		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) ||
+			cardState(t, c) != before || selected(t, c, card.CreatedAt+20) {
+			t.Fatalf("a second reservation or read-back: %v", err)
+		}
+	})
+	t.Run("superseded-not-offered", func(t *testing.T) {
+		c, cas, card := cardFixture(t)
+		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+			t.Fatal(err)
+		}
+		vrPut(t, c, card.Row("w1"), card.CreatedAt)
+		if selected(t, c, card.CreatedAt+1) {
+			t.Fatal("a pending card was offered for read-back")
+		}
+		operatorExec(t, c, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`)
+		if selected(t, c, card.CreatedAt+1) {
+			t.Fatal("a superseded card was offered for read-back")
+		}
+	})
+}
````
