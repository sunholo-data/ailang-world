# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 457 — 2026-11-29 — row 243 V4 sprint 11 LANDED (PR #748, merge `04ad1e5`), outcome B: the no-terminal finish makes its first remote write — the runner pushes exactly `card.SHA` from the S10c reservation (exact remote ref read, F6 and the card expiry re-checked at dispatch, write-ahead dispatch step, non-force, observed receipt, read-only reconciliation after a crash or lost reply); the expired line no longer promises a refused review; label/PR/record to S11b; 734 lines; judge sonnet PASS 84 [PRODUCT]

**Pick:** row 243 V4 S11, the record-456 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN (`mission_decisions.sh --check` / `--open`).
- **Re-measured at pick** (`origin/dev` `c0e597a6`): no S11 plan, branch, PR or worktree; `git log origin/dev --grep S11` names only record 456 and the S10e plan. Design r1 (quorum r2 PROCEED 3/3) stands; the S10e plan §8 and the record-456 Next are the scope. D-WORLD-120 = A and D-WORLD-122 = A are RESOLVED.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (47 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–456 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names are in the private controlplane notice only.
- `mission-world` inbox: 0 unread (control: the read list returns rows). No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was 11 behind `origin/dev` `c0e597a6`; state read from origin. Base `c0e597a6…@2026-11-29T19:38:51Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `c0e597a6`: 3/3 success. Own-account open PRs #741 and #745 are attended sessions' (neither carries a later record). #745 (row 275 S3) adds an operator-action drift test bound to `host/store`; S11 changes no operator-action state or transition, so they do not interact.
- Attended PR #744 (merged before this fire) moved the **tool** pin to v0.64.1: every gate this iteration exports `WORLD_TOOL_AILANG_BIN=~/.pinned-ailang-tools/v0.64.1/ailang` (456 used v0.54.15).

**Routing evidence:**
- **Degraded fire.** `MISSION_ROUTING_NOTE`: codex `gpt-6.2-sol` over its daily ration (probe rc 75) for planner and executor.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe via `claude-role` rc 0, `ok`; scope kept 1, stripped 7); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies": planner and evaluator ran on the Agent tool (foreground), the executor as the table's `claude:` CLI recipe via `claude-role`. **Every required role spawned; none failed to spawn; the REQUIRED judge ran.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner Agent `opus` 367,293 (133 tool calls, ~70 min); executor `claude:claude-haiku-5-5` 2 turns, in 4 / out 1,515 / cache read 43,294 / cache create 21,371, 103 s; evaluator Agent `sonnet` 111,902 (45 calls, ~27 min).
- Judge independence: **model-level only, FLAGGED** (opus planner, haiku executor, sonnet judge, all Anthropic; D-WORLD-48 prefers, does not require, a different provider).
- Metered: **$0.00** (no quorum, no metered lane; the haiku run is subscription OAuth with the API keys stripped).
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter457-r1`, record.

**Baseline** (pristine `c0e597a6`, outside the sandbox, isolated `AILANG_STATE_DIR`, v0.64.1 for all four roles): 0 failures in store, authority and agentrun plain and race, verifygate (163 s), verbs, broker (257 s; 456's `TestRunBoundedHeadTailTimeoutKeepsPartialOutput` red did not recur), surfacepage plain and race, checkrun race, worktree race; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 3 (626 s).

**Planner** (Agent `opus`, unsandboxed, foreground, ~70 min) → plan `ad90ca1f`, **outcome B** (cut from the bottom only, not for size — 734 of 1,400):
- **M1 (698, 15 files, ≈290 production):** `runFinishTurn` → `finishTurn` → `consumeFinish`, then `pushFinish` when that has nothing to do. Select an awaiting action whose push is reserved (`NextOperatorFinishPush`); take the episode lock; read `refs/heads/<branch>` through the runner's isolated git with the credential setup factored out of the readiness probe (`remoteBoundary`); refuse with no write if the branch is on the remote at another commit; re-run F6 (now 2 callers); `BeginOperatorFinishPush` (push step v1→2, refused at or after the card's `ExpiresAt`) BEFORE the network call; push exactly `card.SHA` non-force through `worktree.PushIsolated` (shares `worktree.Push`'s private `push()`); record the observed receipt (v3: state, remote, ref, sha, before). Crash before the dispatch step → the next turn may push while the card is fresh; after it → the next turn only reads the ref (at `card.SHA` → recorded; anything else → uncertain, never a second push). Rows `push/expired`, `push/expires-at-dispatch`, `push/remote-moved`, `push/pre-dispatch-fence`, `push/dispatched-unproven`, `push/race-rejected`, `push/lost-response-reconciled`, `push/once`, each asserting the refusal class and unchanged bare-remote refs, push log, state, card rows and status line. The verified line ("the runner does not push yet", no longer true) now says the push is admitted until the card expires. **No schema change** (schema 10 admits the push phases/versions); **no operator-action state or transition change** (the action stays `awaiting-pr-confirmation`).
- **M3 (36 more, 734 cumulative):** the S10d expired line now says the commit stays local and unpushed and the World app does not offer a fresh finish review for a committed worktree yet; `finish-status`, the daemon's action card, QUICKSTART, the expiry rows and the Chrome test move together; each expiry row measures that the finish inputs pass but the review is refused (`errOperatorFinishReview`) and none is offered.
- **M2 cut — premises found false (controller read both):** `ViewPR` runs `gh pr view <branch> --json url,number,isDraft,state` (`cmd/ailang-worldd/episode_finish_dispatch.go:101`), which cannot match the exact head repo/ref/commit and base across states that design §3.3 requires; the runner-side `record-observed` admission (design §4.3 step 6) does not exist (`grep -rn record-observed cmd host` 0; control `Phase: "record"` 3 hits). Building M2 now would mean weaker reconciliation or a second PR implementation.
- Census (positive controls fire): `worktree.PushIsolated` 0/1/1, `BeginOperatorFinishPush` new with one caller; `worktree.Push`, `seam.Push`, `CreateLabel`, `ViewPR`, `CreatePR`, `Phase:"record"` 1 and `finishDetach`, `revoke()` 2, all at base; 9 production files; hooks 0; subprocess and context-root inventory 90 = 90.
- Its ledger: 27 ids on the M3 stage — 26 KILLED, 1 must-live (`s11-live-begin-budget`), 0 survivors, 0 instrument failures (`UNEXPECTED 0`, `MUTANT_TREE_RESTORED`). Race added (min of 3): cmd +0.94 s (M1), daemon +0.00 s. Chrome paired: finish walkthrough 3/3 base vs 3/3 stage at M1 and M3; start walkthrough M3 base 2/3 vs stage 3/3. `commit-guards.sh` rehearsal 1 red on broker `TestWorktreeSnapshotRefusesAConfiguredFilter` at its own positive control (`worktree_delta_test.go:432`, stat-cache timing; 6/6 alone), rehearsal 2 `COMMIT_GUARDS_OK`. §7 executed verbatim → `FINAL_APPLY_RC 0`. **Controller round trip** on a fresh `git archive c0e597a6`: `diff -r` rc 0 for cmd, host and docs at both stages.

**Executor** (`claude-haiku-5-5`): `FINAL_APPLY_RC 0`; `SNAPSHOT_FILES M1 status=15 deleted=0 manifest=15`, `M3 status=17 … manifest=17`; manifests ok, every snapshot file `cmp`-equal to the planner's stages. **Plan `ad90ca1f`**; **M1 `a91eecaf`** (NUMSTAT 698) on `ACCEPT_OK M1 outside` + `outside-1777` + the broker subprocess-site test; **M3 `8e7dd4b8`** (734): `ACCEPT_OK` outside/1777, appmanifest, `SEMANTIC_SHARE_OK`, `COMMIT_GUARDS_OK` at attempt 1. **Controller fix `e72e99a9`** (after PR CI, below; numstat still 734 — the file is new at base).

**Controller whole compare** (`outside.sh st-M3 M3 whole`): `GATE_RESULT issue=1 pending=0` — cmd-plain 11/11, daemon-race 3/3, store plain/race, verifygate, broker, surfacepage, worktree race and cmd race all ⊆ base; daemon-plain added `TestSeToolsRunBenchmarkTasksEndToEnd`. Attribution (paired, alone, interleaved): stage 2/3, base 3/3; the failing reading is `setools_run_e2e_test.go:216` "the mock saw [`GET  ` `POST value123 application/json`], want exactly the one api_call_json POST" — a stray request reaching the test's loopback mock, the same signature iteration 454 recorded for broker `TestPublisherErrorRedactsTheSecretAndKeepsTheMarker`; the test is on the charter's load-sensitive list; S11's only daemon diff is 7 lines of status text in `surface_operator_read.go`. Verdict: environment, not S11. Race bounds cmd 537.5 s, daemon 707.7 s (≤ 900 s).

**Judge** (Agent `sonnet`, ~27 min, run in parallel with the whole compare): **PASS 84** (25/22/18/9/10), 0 blocking.
- Push safety: exact `card.SHA`, no force, approved remote/branch (F6, the worktree config fence, `start.Remote == m.Remote`); expiry compared Go-side on the injected clock in the same call as the UPDATE, which requires the exact V3 card receipt; the dispatch step is written before `PushIsolated`; version 2 is never re-begun; every crash point fails closed. Cost of the design: a definitively rejected push is also "uncertain" forever.
- `PushIsolated` and `Push` share one private `push()`; `remoteBoundary` is the single credential-env source for the readiness probe, the ls-remote and the push; the broker subprocess guard passes.
- Refusal rows observe before/after; the refs and push-log comparisons are redundant with other assertions (vacuating them leaves the named mutants killed).
- 24 own mutants (none in `mutants.json`, all in `judge/mutants.ledger`): 17 KILLED; 2 intended controls (`j-moved-msg-text` must-live, `j-skip-push-always`); **5 SURVIVED, real test gaps:** `j-lock-early` (episode lock released before the push), `j-env-dropped` (no test asserts the scrubbed env reaches the push child), `j-select-owner` (the push selector's owner clause), `j-remote-check-dropped` (`start.Remote != m.Remote`), `j-receipt-before` (the receipt's `Before` never asserted). The daemon verified-line mutant survives `host/daemon` and is killed only by the cmd route test.
- Planner ids re-run: `s11-receipt-after-dispatch`, `s11-push-head`, `s11-force`, `s11-reconcile-unproven` KILLED; `s11-live-begin-budget` survives as must-live. All reproduce.
- M3 non-vacuity: reverting the production reword fails `readback/expired`, `readback/expired-pending`, `card/restart-expired`. The new "no fresh review is offered" assertions were not mutated (UNMEASURED).
- M2 cut justified; after a push the card shows "pushed to refs/heads/X … the runner does not open the pull request yet" and the action stays awaiting-pr-confirmation; the receipt keeps remote/ref/SHA/before, so S11b can recover. Both reworded lines are truthful (the expired state is computed only when no push was reserved). No existing assertion weakened. Census and numstat (698 / 734) reproduce. Race: `TestOperatorFinishRouteWorker` + `TestOperatorFinishPrepExpiry` under `-race` +10.3 s at minimum (base 24.6 s, head 34.9 s, load 9–12, 2 paired readings) — inside the 15 s cap, and larger than the planner's whole-package +0.94 s (different instrument: two named tests vs the package delta).

**Controller re-measured the judge** (judge worktree at `8e7dd4b8`, own script `ctl-mut/ctlmut.sh`, unmutated controls rc 0 for the route test and the broker guard, edits hash-checked): `push-base-sha` (`card.SHA` → `start.Base.SHA` in `PushIsolated`) → KILLED at `TestOperatorFinishRouteWorker/push/once`; `env-dropped` (`childenv.Scrubbed(env)` → `childenv.Scrubbed(nil)` in `host/worktree/push.go:22`) → **SURVIVES** both the route test and `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential`. Production passes the scrubbed env correctly; nothing pins it. The judge filed it non-blocking; the controller agrees it is a guard gap, not a defect, and puts it first in S11b. Tree restored clean.

**Gate 3b:** secret scan of the 19 branch files and the PR body clean (`scanned=20 hits=0 control=ok`) before the push. PR #748 CI on `8e7dd4b8` red on host build + test and the race gate (`TestOperatorFinishRouteWorker`: `git commit-tree` with no author identity at `operator_finish_push_test.go:38`; the Linux runner cannot auto-detect one, macOS derives it from the host name, so every local gate was green) → controller fix `e72e99a9` (one test line, the route test's own `-c user.name=Fixture -c user.email=fixture@invalid` pattern from `:356`; all eight `push/*` rows pass plain and `-race`, the remote-moved mutant still KILLED at its row; judge addendum: fixture-only, no other identity-dependent git call, PASS 84 stands) → PR CI 3/3 on `e72e99a9` (verify gate, host build + test, race gate all success) → `MERGEABLE CLEAN` → `MERGEABLE` → merged `--match-head-commit` **`04ad1e5`**; merge CI 3/3 at attempt 1 (run 46316601374: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The no-terminal finish now writes to a remote, and only after both key gestures and the read-back.** Write-ahead dispatch plus read-only reconciliation means a crash or a lost reply can leave a push "uncertain" but can never push twice or push anything other than the approved commit.
- **Two design premises were false at this base**, and they decided the cut: the one PR lookup cannot reconcile the exact head ref/commit, and `record-observed` does not exist. Both are S11b's first production work after the test gaps.
- **A judge PASS carried five real test gaps**, one of them security-relevant (the push child's scrubbed env). The controller reproduced it surviving the broker subprocess guard too — that guard proves a child env is *scrubbed*, and `Scrubbed(nil)` is scrubbed, so it cannot see a dropped allowlist.
- **Every local gate was blind to git identity.** The new remote-moved fixture ran `git commit-tree` with no author; macOS git derives one from the host name, the Linux runner cannot, so planner, executor, controller and judge were all green and CI was the first reader. Not reproducible locally without editing the rig's system gitconfig (the rig sets its own temp `HOME`; `worktree.Env` strips `GIT_*`), which the controller declined; the CI log is the reproduction. Fixed in one test line; a portable rule for S11b's fixtures: every commit-creating git call in a test passes an explicit identity.
- **`TestSeToolsRunBenchmarkTasksEndToEnd` stray-GET red:** a second test with the "stray loopback request reaches a test mock" signature (after 454's broker publisher test). Recorded here; not filed as a row this iteration.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now runs from the bar through two key gestures, a commit, a linked V3 card, a verified read-back and a push of exactly the approved commit. It stops before the label, the PR and the record (S11b).

**Ruled out:**
- **Re-routing the CI fix through a planner round:** a one-line, test-only fixture identity; the controller wrote it, verified it (all eight `push/*` rows plain and `-race`, the remote-moved mutant still KILLED), and the same judge reviewed the delta (addendum: fixture-only, verdict stands).
- **Building M2 on the existing `ViewPR`:** it returns url/number/isDraft/state only; the design's reconciliation needs the exact head ref/commit and base.
- **Attributing `TestSeToolsRunBenchmarkTasksEndToEnd` to S11:** stray request at the mock, 2/3 alone on stage vs 3/3 base, no S11 code on its path.
- **Treating the judge's `j-env-dropped` survivor as covered by the broker subprocess guard:** re-measured — it survives that guard.
- **Running a round 2 for the five test gaps:** the judge found no blocking defect and every gap is a missing guard over correct production code; they lead S11b instead.

**Next:** row 243 **V4 S11b** — judge-457's five test gaps first (the push child's scrubbed env, the lock held across the push, the selector's owner clause, the remote-equality refusal, the receipt's `before`); then extend the one `ViewPR` seam for exact head/commit/base reconciliation; M2 (label, PR and exact URL, read-only reconciliation of an uncertain `gh` reply); the finish record via `record-observed`, detach and revoke; a status line for a dispatched-but-unproven push and a terminal transition for an admitted push whose card expired undispatched; distinguish a definitively rejected push from an unproven one; the successor finish; the real second runner process; N3; judge-456's carries. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 458 — 2026-11-30 — row 243 V4 sprint 11b LANDED (PR #750, merge `f253d31`), outcome A: after an observed push the runner creates the label and opens the PR (draft or ready per the card) as write-ahead steps, validates the exact URL and head/base/OID, and reconciles an uncertain `gh` reply read-only without a second create; one `ViewPR` for terminal and runner; judge-457's five test gaps killed; 1,297 lines; judge sonnet PASS 85 [PRODUCT]

**Pick:** row 243 V4 S11b, the record-457 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN (`mission_decisions.sh --check` / `--open`).
- **Re-measured at pick** (`origin/dev` `a9c6c39f`): no S11b plan, branch, PR or worktree; `git log origin/dev --grep S11b` names only record 457. `git diff --stat 04ad1e5d a9c6c39f -- cmd host docs app` empty (control `c0e597a6..04ad1e5d` 17 files). Design r1 (quorum r2 PROCEED 3/3) stands; S11 plan §8 and the record-457 Next are the scope.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (48 comments; LEGACY watermark).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–457 reported (fires `world-1795730668-41608`, `world-1795769251-75944`, `world-1795786215-30397`, `world-1795842267-52962`, `world-1795875747-15818`); key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread (control: 115 read rows). No rotation at Gate 0 (boundary Monday 2026-11-30 07:00 local; Gate 0 ran 00:37).

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was 20 behind `origin/dev` `a9c6c39f`; state read from origin. Base `a9c6c39fe69dbe817ddb5f946a93f974f666e7ff@2026-11-29T23:38:28Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `a9c6c39f`: 3/3 success. Own-account open PRs #741 (docs) and #745 (row 275 S3) are attended sessions'; neither carries a later record. S11b adds no operator-action state or transition, so #745's drift test is untouched.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty. Codex ration 24.0% used / 26.5% allowed at Gate 3 (25.0% / 27.4% after the planner); probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 562,024 (r1, ~51 min) + 119,317 (r2, ~3 min) · executor `codex:gpt-6.2-sol` 51,626 (r1, superseded) + 56,999 (r2) · evaluator Agent `sonnet` 160,628 (47 calls, ~29 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter458-r1`, record.
- base=f253d311878e8db89cb0338485b2161c0cddd666@2026-11-30T02:39:01Z

**Baseline** (pristine `a9c6c39f`, outside the sandbox, isolated `AILANG_STATE_DIR`, v0.64.1): store, authority, agentrun plain and race 0; verifygate 0 (171 s); verbs 0; broker 1 (`TestExecProbeNet6ForeignDialIsRetriedNotRefused`, new to the base list); surfacepage plain and race 0; checkrun race 0; worktree race 0; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 4 (the three SeTools e2e plus `TestSeToolsRunBenchmarkTasksEndToEnd`; 1,011 s under load 13–21).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, r1 ~51 min rc 0) → **outcome A**: M1 143 (test-only), M2 459, M3 1,295 of 1,400.
- **M1 (3 files, production diff empty):** `TestPushIsolatedPassesAllowlistedEnv` (fake git records the env the push child receives), `TestOperatorFinishPushReservation/foreign-push-owner`, and route rows `push/once` (a child test binary re-opens the episode lock during the fake push and must see `EWOULDBLOCK`), `push/foreign-start-remote`, `push/receipt-before`, `push/busy`.
- **M2 (10 files):** `ViewPR` extended to the design §3.3 query (head repository/ref/OID, base, state, title/body digests, draft, labels, unique identity) through one decoder for terminal and runner; `host/checkrun.RunOutput` captures that call's complete stdout under a bounded limit (refused when exceeded; the shared 400-byte head would have truncated it); `operator_finish_auth` routes its `gh` calls through the same dispatch with `GH_PROMPT_DISABLED=1`, `GIT_TERMINAL_PROMPT=0`.
- **M3 (21 files):** `finishRemote` after an observed push: label then PR as reserved → dispatched → observed steps (schema 10 already admits `label` and `pull-request`; no migration, no operator-action state change), each dispatch written before `gh`; exact URL and head/base/OID validation; read-only reconcile of an uncertain reply; the card, `finish-status` and QUICKSTART gain the pending / checking / ready lines; `CreateLabel`, `ViewPR`, `CreatePR` 1 → 2 callers (one new runner caller each, one `ViewPR` definition); push, record, detach and revoke at base.
- Sandbox ledger 41 kills, 2 must-live, 20 PENDING-OUTSIDE; §7 verbatim `FINAL_APPLY_RC 0`; controller round trip `diff -r` rc 0 at all three stages.

**Outside legs on the planner's stages BEFORE any commit (iteration-450 process fix) — caught a red fixture:**
- `st-M1 M1 focused`: `TestOperatorFinishRouteWorker` failed at the new row `push/foreign-start-remote`, which set the bare remote's ref to `card.SHA` with `update-ref` before that object existed there (git rc 128, "nonexistent object"; `t.Fatal` in the helper took down the parent test). In the sandbox this row was PENDING-OUTSIDE, so no one had run it. The run was stopped (only the controller's own PIDs).
- Controller measured a fix on a scratch copy (push `card.SHA` to the bare first, as the sibling `push/receipt-before` does): the whole route test rc 0, and `j-remote-check-dropped` then dies at that row.
- **Planner round 2** (codex, ~3 min, rc 0) applied it to all three stages and audited the other 20 PENDING-OUTSIDE rows for the same fixture class (none). M1 changed in that row only (145), M2 byte-identical (461), M3 only hunk offsets (1,297). Round trip `diff -r` rc 0 again; §7 `FINAL_APPLY_RC 0`.
- Corrected stages: **M1** `GATE_RESULT issue=0` — the five judge-457 ids KILLED at their named rows, `UNEXPECTED 0`, verifygate 0, broker guard rc 0. **M2** `issue=0`. **M3** named 57 KILLED, 3 must-live SURVIVED, 3 `INSTRUMENT-FAILURE` → `issue=1`; the controller re-ran those three by their exact edits (control rc 0, hashes changed, restored by hash): each FAILS at its intended row (`pr/label-removed`, `pr/label-unproven`, `pr/lost-empty-after-expiry`) — the ledger named doubly nested subtests that do not exist, an instrument naming error. **Chrome** paired (load 6–7): start and finish walkthroughs 3/3 base, 3/3 stage; finish under a 1777 parent PASS.

**Executor** (`codex:gpt-6.2-sol`, r2): `FINAL_APPLY_RC 0`; snapshots 3/0/3, 10/0/10, 21/0/21, manifests ok, `cmp`-equal 3/3, 10/10, 21/21 to the stages (controller re-checked). The r1 executor run (before the defect was found) was discarded and the worktree reset to base.

**Commits:** plan **`1f165cf1`**; **M1 `1e6d549e`** (NUMSTAT 145) and **M2 `a4a233bf`** (461) each on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess guard; **M3 `6efbe9f3`** (1,297) on the same plus `COMMIT_GUARDS_OK`. `git archive 6efbe9f3` = `st-M3` (`diff -r` rc 0).

**Controller whole compare** (`outside.sh st-M3 M3 whole`, after the stage legs): `GATE_RESULT issue=0 pending=0` — cmd-plain 11 = base, cmd-race 0 vs paired base 0, daemon plain 3 = 3, daemon race 3 ⊆ 4, store, verifygate, surfacepage, worktree, checkrun 0, broker 0 ⊆ 1, subprocess guard rc 0; race bounds cmd 338.5 s, daemon 431.4 s.

**Judge** (Agent `sonnet`, ~29 min, own worktree at `6efbe9f3`): **PASS 85** (27/24/18/9/7), 0 blocking.
- Remote-write safety: no path to a label or PR before the push is observed, after `ExpiresAt`, against another repo/base/head/OID, in the wrong draft mode, twice, or after an uncertain reply without the read-only reconcile; dispatch is written before every `gh` call; every crash point re-reads GitHub and never creates twice.
- Judge-457's five re-applied to the M1 tree: all KILLED; M1 production diff empty. Planner ids re-run: 9 kills and 2 must-lives reproduce. Census and numstat (145 / 461 / 1,297) reproduce. Race +3.5 s / +4.4 s on the touched tests (≤ 15 s). Every commit-creating git call in new tests passes an explicit identity.
- Own ledger 71 lines: 48 KILLED, 23 SURVIVED (3 controls). Non-blocking carries: a ready card is never exercised at the runner level (the route fixture only has a draft card); no lock witness across the label/PR calls; dropping `finishPreDispatchFence` in `finishRemote` survives; nothing pins `RunOutput`'s nil-env scrubbing; the PR URL compare is exact-case (fails closed: a case-differing remote leaves a real PR "unproven"); a card expiring between the observed label and the PR dispatch reads "pull request pending" forever; the ready line's "finish record and cleanup pending" is an S11c promise; the terminal `gh pr view` argv changed shape (strengthened test, unverified against a real `gh`).
- **Controller re-measured** the judge's "equivalent in practice" pair as a double mutant (runner `j.PushPhase != "observed"` and store `p.phase='observed' AND p.version=3` both dropped, on a copy of `st-M3`): `pr/unobserved-push` FAILS — EQUIVALENT-PROVEN; nothing creates a PR.

**Gate 3b:** secret scan of the 23 branch files and the PR body clean (`scanned=24 hits=0 control=ok`). PR #750 CI run 46336876642 attempt 1 on `6efbe9f3`: verify gate and host build + test success; race gate red on `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` only ("1 decisions … the record names …", the race detector's two DATA RACE reports are its own known-positive control) — **row 266's fifth instance**; the file is not in the diff; locally `-race -count=5` 5/5 at base and 5/5 at the sprint head → `gh run rerun --failed` → attempt 2 **3/3** → `MERGEABLE CLEAN`, `origin/dev` unmoved → merged `--match-head-commit` **`f253d31`**; merge CI 3/3 at attempt 1 (run 46340501191: race, host build + test and ailang-code verify gates all success) → **LANDED.**

**Found:**
- **The no-terminal finish now reaches GitHub's pull request**, still gated on both key gestures, the V3 read-back and an observed push, with write-ahead steps so a lost reply is reconciled by reading, never by a second create.
- **The iteration-450 process fix paid for itself again:** running the planner's PENDING-OUTSIDE rows outside the sandbox before any commit found a fixture that could never have passed (a ref pointed at an object the bare remote did not hold). A sandboxed planner cannot see this class; it cost one ~3-minute planner round and nothing landed red.
- **A planner ledger can report `INSTRUMENT-FAILURE` for a kill:** three ids named subtests by a doubled path that `go test` never prints. The instrument was honest (it refused to call them KILLED), and re-running the exact edits showed all three die at their rows.
- **Row 266** (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` CI `-race` flake) recurred for the fifth time, the first on a product tree; base and head were 5/5 locally.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4's no-terminal finish now runs from the bar through two key gestures, a commit, a linked V3 card, a verified read-back, a push of exactly the approved commit, the label and the pull request with its exact URL. It stops before the finish record, detach and revoke (S11c).

**Ruled out:**
- **Committing on the round-1 plan and fixing the fixture after:** the red was in the plan's own new row; the outside rule sends it back before commit, and the planner's fix was one test row.
- **Treating the three M3 `INSTRUMENT-FAILURE` ids as survivors or as kills on the ledger's word:** re-measured by exact edit; all three die at their intended rows.
- **Attributing the race-gate red to S11b:** the failing test file is untouched, the sprint's `operator_finish_auth` change does not reach the decision count, base and head are 5/5 locally under `-race`, and row 266 already records four instances.
- **A round 2 for the judge's survivors:** 0 blocking; every survivor is a missing guard over production code the judge and the controller read as correct (the observed-push pair EQUIVALENT-PROVEN by double mutant); they lead S11c.

**Next:** row 243 **V4 S11c** — first the judge-458 test gaps (a ready-card runner row, a lock witness across the label/PR calls, the F6 re-check in `finishRemote`, `RunOutput`'s nil-env scrubbing, a case-insensitive or canonicalised PR URL compare, and a status line or terminal transition for a card that expires between the observed label and the PR dispatch); then `record-observed`, detach and revoke (which make the ready line's "finish record and cleanup pending" true); the dispatched-but-unproven push line; undispatched expiry and definitive push rejection; the successor finish; the real second runner process; N3; the start-to-PR Chrome pin; judge-456's carries. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 459 — 2026-11-30 — row 243 V4 sprint 11c BUILT, NOT LANDED: judge sonnet FAIL 62 — the terminal `episode finish` no longer refuses a reused approval with a non-done outcome (B1, reproduced), and 16 of 26 judge mutants survive on `record-observed` guards (B2); branch `sprint/world-iter459-row243-v4s11c` pushed at `97981f54` (1,398 lines, outcome B: judge-458 gaps, case-tolerant PR URL + truthful status, M3a finish record); round 2 owed; rig disk hit 100% mid-iteration [PRODUCT]

**Pick:** row 243 V4 S11c, the record-458 Next and the head of the D-WORLD-130 loop track (243 V4 → 274 M1b-3 → …).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 125 rows, 0 OPEN (`mission_decisions.sh --check` / `--open`).
- **Re-measured at pick** (`origin/dev` `63c88ded`): no S11c plan, branch, PR or worktree; `git log origin/dev --grep S11c` names only the S11b plan. `git diff --stat f253d311 63c88ded -- cmd host docs app` empty (control `a9c6c39f..f253d311` 21 files). Design r1 (quorum r2 PROCEED 3/3) stands; S11b plan §8 and the record-458 Next are the scope.
- Claim sent to `controlplane` before routing.

**Gate 0:** stamped first; `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- 0 allowlisted directives on #635 (49 comments; LEGACY watermark `2026-08-17T06:15:12Z`; the mission-scoped watermark `2026-10-27` is newer, so the older one governs).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, the same five iterations 451–458 reported; key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread. Gate 0 ran 04:38 local, before the Monday 07:00 rotation boundary; the rotation ran at Gate 5.

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was behind `origin/dev` `63c88ded`; state read from origin. Base `63c88ded5b01ab5830d3e7728d46639e9cafe60e@2026-11-30T03:39:16Z`.
- Skill drift 0: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `63c88ded`: 3/3 success. Own-account open PRs #741 (docs) and #745 (row 275 S3) are attended sessions'; neither carries a later record.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty. Codex ration 26.0% used / 29.8% allowed at Gate 3 (28.0% / 33.4% after the executor); probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported) · planner `codex:gpt-6.2-sol` 551,845 (r1, ~68 min) + 231,819 (r2, ~20 min) · executor `codex:gpt-6.2-sol` 64,694 · evaluator Agent `sonnet` 152,985 (71 calls, ~35 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Worktrees from `mission-worktree.sh`: sprint, base, judge `eval/world-iter459-r1`, record.

**Baseline** (pristine `63c88ded`, outside, isolated `AILANG_STATE_DIR`, v0.64.1): store, authority, agentrun plain and race 0; verifygate 0 (176 s); verbs 0; broker 0 (264 s; 458's `TestExecProbeNet6ForeignDialIsRetriedNotRefused` did not recur); surfacepage plain and race 0; checkrun race 0; worktree race 0; cmd-plain 11 (row-271 e2e); daemon plain 3; daemon race 3 (the three SeTools e2e).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, r1 ~68 min rc 0) → **outcome B**: M1 389 (test-only), M2 550, M3 = M3a 1,400 of 1,400.
- **M1 (6 files, production diff empty):** rows for judge-458's 12 survivors — `TestOperatorFinishReadyRoute/pr/ready` (a READY card's PR without `--draft`), a lock witness across the label and PR calls, `pr/f6-detached`, `TestCheckrunCompleteOutputScrubsInheritedEnv`, the PR link refused in cmd and on the daemon card, and repository-scope, title-digest, step-owner, stale-writer, receipt-state and dispatch-cwd rows.
- **M2 (12 files):** one PR URL parser folding only the owner/repo ASCII case (literal `https://github.com/`, exact `/pull/`, one canonical number compared with the PR's own number); a terminal line for a card that expires after the observed label and before the PR dispatch; closed/merged exact PRs show their state. Read projection only.
- **M3a (24 files):** `record-observed` on the existing private operator-proof handler, a durable dispatch receipt (record step v2, v3 + record ref; schema 10 unchanged), one W28 transaction (`CommitFinishRecord`) for the immutable record and both registry heads — which the terminal record path now shares — and the "finish recorded" line after read-back. No operator-action state or transition change (PR #745 untouched). Detach and revoke measured and carried to S11d.
- Sandbox ledger 17 kills, 3 must-live, 33 PENDING-OUTSIDE; §7 verbatim `FINAL_APPLY_RC 0`; controller round trip `diff -r` rc 0 at all three stages.

**Outside legs on the planner's stages BEFORE the executor (iteration-450 process fix) — caught two survivors:**
- M1 focused `GATE_RESULT issue=0` (53 ids, `UNEXPECTED 0`, only must-lives survive; 946 s); M2 likewise (1,153 s).
- M3 focused `GATE_RESULT issue=1`, `UNEXPECTED 2`: the planner's own `s11c-record-key-expiry-at-write` (runner verifies the card with the current clock instead of `evidence.StartedAt`) and `s11c-record-daemon-historical-key` (daemon `RecheckVerb` `Now: now` instead of `actual.StartedAt`) survived the whole `TestOperatorFinishRouteWorker` although the fixture clock was past both deadlines. M3 Chrome paired 3/3 vs 3/3.
- **Planner round 2** (codex, ~20 min, rc 0): diagnosis (b) — both historical-clock branches are redundant (`CheckConfirmation` reads the clock only for the clock-behind check and revocation; the dispatch journal requires `consumedAt <= startedAt < cardExpiry`), so both are removed; `lost-reply-once` drops only an HTTP 200; `CommitFinishRecord` success rows read back the payload. M1 and M2 byte-identical; M3 1,398. Round trip `diff -r` rc 0 again.
- **Rig disk hit 100% during the round-2 M3 run** (`/System/Volumes/Data` 223 MiB free, falling ~25 MB/min with World's runs stopped; a pristine-base race reading failed "no space left on device"). The run was stopped (World's own PIDs) and discarded; a grep showed no other reading this iteration touched by ENOSPC. Sizes: `~/Library/Caches/go-build` 220 GB (only 8 entries older than 3 days, so age-trim frees nothing), `~/.ollama` 119 GB, `~/dev/sunholo-data` 89 GB, World's own `~/.ailang/state/world-iter438..457` 54 GB. World deleted only its own regenerable artifacts: 7 clean merged worktrees (457/458) via `git worktree remove`, 3,656 cache/state/export/stage-tree dirs and 312 full repo-tree copies under `world-iter438..457` (logs, ledgers, reports and `rt-*` ledgers kept) → 36 GiB free. Fleet ticket `disk-full:rig-data-volume` (blocking item).
- Re-run on the round-2 stage: M3 focused `GATE_RESULT issue=0` (52 ids, `UNEXPECTED 0`, only the 4 must-live controls survive; 1,396 s); Chrome paired start and finish 3/3 vs 3/3, finish under a 1777 parent PASS.

**Executor** (`codex:gpt-6.2-sol`): `FINAL_APPLY_RC 0`; snapshots 6/0/6, 12/0/12, 24/0/24, manifests ok, `cmp`-equal 6/6, 12/12, 24/24 to the stages (controller re-checked).

**Commits (on the pushed branch, not merged):** plan **`411e35c3`**; **M1 `f1a84cbc`** (NUMSTAT 389) and **M2 `032a1609`** (550) each on `ACCEPT_OK … outside` + `outside-1777` + the broker subprocess guard; **M3 `97981f54`** (1,398) on the same plus `COMMIT_GUARDS_OK`. `git archive 97981f54` = `st-M3` (`diff -r` rc 0).

**Judge** (Agent `sonnet`, ~35 min, own worktree at `97981f54`, restored): **FAIL 62**.
- **B1 (blocking):** `host/daemon` `TestEpisodeFinishRecordReuseAndSingleUse` FAILS at `97981f54` (`episode_finish_m3_test.go:66: record push-failed: 200 want 409`) and PASSES at base. In `host/daemon/episode_finish.go` `usedHead` is now empty unless the outcome is `done`, so the 409 on a consumed approval is skipped for `push-failed`, `pr-failed` and `ambiguous`: after a done finish the same approval replays with a non-done outcome, returns 200 and moves the episode head off the done record (an operator proof is still required). The planner's focused `DAEMON_RECORD` selector omitted this test.
- **Controller reproduced B1** first-party (base rc 0, head rc 1, same line), and the controller's whole compare on `st-M3` shows exactly that one new fail: daemon-plain `{TestEpisodeFinishRecordReuseAndSingleUse}` ∪ base 3; cmd-plain 11 = base; cmd-race 0 vs paired base 0 (753 s).
- **B2:** 16 of the judge's 26 production mutants SURVIVE: daemon `RecheckVerb` dropped, approver-identity match dropped, mismatching-used-record repair guard (`tx-repair-expect-any`), `outcome == done` in `verifyObservedFinish`, the daemon's `MatchesObserved`, the runner's read-back match and `ref != output.Record`, non-observed evidence allowed, `liveRunner` before the POST and in the receipt write, the episode lock released early, the receipt CAS in `AdvanceOperatorFinishRecord`, the runner's dispatch-state and push-SHA/card checks, `/pulls/` accepted. Two first-run "kills" came from the B1 red and were re-run with it skipped (survive); the ledger notes it.
- **Held:** the round-2 clock removal is sound; dispatch-after-expiry and never-dispatched refused (killed, planner's id reproduces); revoked approver refused in production (no test); one W28 transaction with one cutoff, CAS repair from the original predecessor, refused over a newer episode head; all 12 judge-458 survivors die at named rows on the M1 tree, M1 production diff empty; 22 URL probes (host case, userinfo, port, query, fragment, trailing slash, `/pull/07`, overflow, Kelvin sign, Arabic-Indic digit, …) refused, owner/repo case accepted; nothing claims detach/revoke happened; census 389 / 550 / 1,398; race on the route tests +2.2 s minimum (readings +5.7 / +2.2 / +22.1 s on a loaded rig).
- Report `~/.ailang/state/world-iter459/evaluator-r1.md`, ledger `judge/mutants.ledger` (84 lines).

**Gate 3b:** not reached — nothing merged. The sprint branch was secret-scanned (`scanned=27 hits=0 control=ok`) and pushed; no PR opened.

**Found:**
- **A real single-use regression in a shared finish path, caught by the judge and by the whole compare, not by any focused gate.** M3a moved the terminal `episode finish` record path onto the new `CommitFinishRecord` and, in doing so, stopped refusing a reused approval for non-done outcomes. The planner's focused selector covered the new record tests but not the existing `TestEpisodeFinish*` family of the file it rewrote — the iteration-445 stem rule ("every test whose name contains the touched file's stem") would have named it (`EpisodeFinish` ⊂ `episode_finish.go`).
- **The iteration-450 rule paid again:** outside legs found two named survivors before any commit; round 2 found the branches redundant rather than unpinned, and the judge confirmed that reading.
- **The rig ran out of disk.** The Go build cache alone is 220 GB and fully live; World's own old scratch held 54 GB. A disk-full reading looks like a red in pristine code.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. Row 243 V4 S11c is built on a pushed branch, not on `dev`: judge-458's gaps are closed, the PR URL compare tolerates owner/repo case, and the runner can record an observed PR — once B1 and B2 are fixed and re-judged.

**Ruled out:**
- **Landing on a controller one-line fix for B1:** B2 leaves security-relevant guards (`RecheckVerb`, approver identity, stale runner, the episode lock, the receipt CAS) unpinned, the judge scored 62 < 70 on both, and a fix round plus re-judge plus CI did not fit the remaining ~1 h 40 min of the slot.
- **Treating B1 as a known red:** base passes it in the base worktree and in the baseline (daemon-plain base set is exactly the three SeTools tests).
- **Trimming the Go build cache by age:** only 8 entries were older than 3 days; it is a live cache shared by every mission, so it was left alone and ticketed.
- **Counting the contaminated round-2 run:** its failures carry "no space left on device"; it was discarded and re-run.

**Next:** row 243 **V4 S11c round 2** on `sprint/world-iter459-row243-v4s11c` (`97981f54`; resume, do not re-plan from scratch) — fix B1 (look up the used head for every outcome, return 409 when it exists, pass it to `CommitFinishRecord` only for `done`); put `TestEpisodeFinishRecordReuseAndSingleUse` and every `TestEpisodeFinish*` / stem-matched test of each touched file into the focused selectors; add behavioural rows for judge-459's survivors (revoked approver, approver identity, `RecheckVerb`, the mismatching-used-record repair guard, `outcome == done`, `MatchesObserved`, the runner read-back and `ref != output.Record`, `liveRunner` before the POST and in the write, the episode lock, the receipt CAS, dispatch state, push SHA/card, `/pulls/`); re-run the outside legs and the whole compare, re-judge, then land. S11d: detach and revoke, then the S11b §8 remainder. Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 460 — 2026-11-30 — row 243 V4 sprint 11c LANDED (PR #757, merge `75cadb8b`), round 2: the terminal `episode finish` again refuses a reused approval for every outcome (judge-459 B1 fixed) and judge-459's 16 surviving `record-observed` guards die at named behavioural rows; S11c (judge-458 gaps, case-tolerant PR URL, `record-observed` + one W28 transaction) lands; 436 lines round 2, 1,778 cumulative; judge sonnet FAIL 62 → PASS 85 [PRODUCT]

**Pick:** row 243 V4 S11c round 2, the record-459 Next (resume on `sprint/world-iter459-row243-v4s11c` at `97981f54`; do not re-plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 126 rows (an attended D-WORLD-139 landed during this fire), 0 OPEN.
- **Re-measured at pick** (`origin/dev` `85c662d1`): no merged S11c; the branch head `97981f54` and its worktree are clean; `git diff 63c88ded 85c662d1 -- cmd host docs app` empty, so judge-459's base reading still describes dev.
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (2 comments, both the loop's own).
- Step 6a rc 0: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635 and the same five iterations 451–459 reported; key names in the private controlplane notice only.
- `mission-world` inbox: 0 unread.

**Gate 1:**
- Main checkout `dev` `43fe9dfb` was behind `origin/dev` `85c662d1`, so state was read from origin. Base `85c662d15dddec995bded78487bff072672d6b9b@2026-11-30T08:48:02Z`.
- Skill drift: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `85c662d1`: 3/3 success.
- Own-account open PRs #741 and #745 were attended sessions'; both merged to dev during this fire (`5b470a1b`). They share no file with this sprint, which changes no operator-action state.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed);
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- **One controller instrument defect.** The first executor launch exited rc 1 at once ("No such file or directory"): the run script, copied from iteration 459 by `sed s/world-iter459/world-iter460/`, had also rewritten the worktree path. Fixed and relaunched; not a lane failure. `commit_ms.sh` carried the same defect, caught by reading it before use.
- Token use:
  - controller `claude-opus-5-5` (session; tok: not reported);
  - planner `codex:gpt-6.2-sol` 306,107 (~24 min);
  - executor `codex:gpt-6.2-sol` 44,928;
  - evaluator Agent `sonnet` 98,947 (30 calls, ~30 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, ~24 min, rc 0) → plan `56945b3f` (a `## Round 2 (iteration 460) — M4` part appended to the S11c plan), **M4** 436 lines vs `97981f54` (6 files), 1,778 cumulative.
- **B1:** `host/daemon/episode_finish.go` looks up `world/episode-finish-used/<approval>` for every outcome. A consumed approval on a terminal request returns 409 as at base. The used head goes to `CommitFinishRecord` only for `done`. This is the only production change (+18/−20).
- **B2:** one behavioural row per judge-459 survivor, plus `pr-failed`/`ambiguous` rows in `TestEpisodeFinishTerminalApprovalReuse`. The new tests live in `operator_finish_record_guards_test.go` and `episode_finish_round2_test.go`, and in the store `repair-foreign-used` row.
- **Size:** the controller accepted that round-2 fix rows take the sprint past the 1,400 first-round cap (1,778), rather than splitting already-judged code into another PR. The judge was told and scored scope on merit.
- Census unchanged apart from the handler; no schema, `.ail`, subprocess-site, context-root or operator-action change. `FINAL_APPLY_RC 0` from its own block.

**Controller (outside the sandbox, before the executor):**
- **B1 reproduced first-party:** base `63c88ded` rc 0, `97981f54` rc 1 (`episode_finish_m3_test.go:66: record push-failed: 200 want 409`).
- **Round trip:** `diff M4` from the plan onto a fresh `git archive 97981f54` is `diff -r` rc 0 against `st-M4` for cmd, host and docs.
- **Focused outside leg** (874 s): accept outside / race / 1777 all `ACCEPT_OK`; daemon race budget +0.09 s. Named mutants: **all 16 judge-459 survivors KILLED** at the plan's rows, the planner's `m4-terminal-used-lookup-done-only` and `m4-terminal-non-done-consumes` KILLED, two must-live controls SURVIVED; `UNEXPECTED 0`, `GATE_RESULT issue=0`.
- **Whole leg in parallel** (1,329 s), each equal to its base: cmd-plain 11 = base 11; daemon-plain 3 = 3; daemon-race 3 = 3 (503 s ≤ 900); verifygate 0; broker subprocess-site 0. `GATE_RESULT issue=0`. cmd-race was not run locally; CI ran it.
- **Chrome leg skipped:** M4 changes no UI, asset or status line.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK M4`, `ACCEPT_OK M4 fast`, `SNAPSHOT_OK M4`, `FINAL_APPLY_RC 0`; manifest 6/6, `cmp` 6/6 to `st-M4` (controller re-checked).

**Commits:** plan **`56945b3f`**; **M4 `9b34e482`** through the plan's `commit-M4` gate (accept outside + 1777, `COMMIT_GUARDS_OK`), NUMSTAT 436 vs `97981f54` / 1,778 vs `63c88ded`. HEAD files `cmp`-equal to the snapshot. Secret scan `scanned=8 hits=0 control=ok`.

**Stem check (iteration-459 process fix), run LATE:** the rule wants the controller to derive it before the executor. This fire delegated it to the planner's directive and ran it after the commit, before merge. Result: all 8 `TestEpisodeFinish*` tests are in M4's `DAEMON_RECORD`, and a fabricated name reads MISSING. The whole daemon compare had already matched the base fail set.

**Judge** (Agent `sonnet`, ~30 min, own worktree `eval/world-iter460-r1` at `9b34e482`, restored): **PASS 85**, 0 blocking.
- B1 fixed: every `TestEpisodeFinish*` passes (8). Reverting only the handler change fails the old test and the new `pr-failed`/`ambiguous` rows.
- All 16 exact judge-459 edits re-applied: each KILLED at its named row, rows behavioural.
- Its own 19 mutants: 8 KILLED, 10 SURVIVED, 1 compile failure re-anchored.
  - The survivors are untested guards in M3a code, not regressions.
  - Main survivor: the daemon's used-head-only repair wiring has no route or daemon row (store only).
  - The `Base.SHA`/`ReportSHA256`/`Draft` field guards in `verifyObservedFinish` have no row.
- Planner ids reproduce, and six judge-459 ids on M4's files are still KILLED. `j459-terminal-used-always` is an INSTRUMENT-FAILURE (its anchor was rewritten).
- Non-vacuity shown, existing tests only extended, census 436 / 1,778 (control 1,398), no commit-creating git in new tests, race within noise.
- Report `~/.ailang/state/world-iter460/evaluator-r1.md`, ledger `judge/mutants.ledger` (52 lines).
- **Controller re-measured:** on the judge worktree, unmutated `TestEpisodeFinish*` rc 0. Deleting the done-only clear (non-done records consume the used head) → KILLED by `TestEpisodeFinishRecordReuseAndSingleUse` and `TestEpisodeFinishOperatorProofAC11`. Restored clean.

**Gate 3b:** PR #757 CI on `9b34e482` attempt 1: verify and host build+test SUCCESS, race FAILURE on `cmd/world-publish` `TestAppsVerbSlowConfirmation` ("put object outcome is uncertain … context deadline exceeded" under its 50 ms per-phase budget; attended row-274 code outside this diff; the log's two DATA RACE blocks are the gate's own race control). Locally `-race -count=10` passes 10/10 at head and base under load ~14; attempt 2 3/3 SUCCESS. Dev moved 18 files during the fire (#741, #745, #754–#756, #758, incl. `docs/QUICKSTART.md`), so the controller updated the PR branch with dev (head `85e61f4c`, tree identical to its local `git merge-tree`) and re-ran CI: 3/3 SUCCESS. Merged `75cadb8b` (dev had taken #759, row 275 S5, in between; whole `host/store` at the merge rc 0). **Merge CI run 46404798577 attempt 1: 3/3 success.**

**Found:**
- **Round 2 by a fresh planner was fast and sufficient.** One codex run, ~24 min, killed all 16 survivors with no outside-leg surprise. Iteration 459's planner context was gone, so the directive carried the judge report and its mutant file instead. Those two artifacts were enough.
- **Copying a previous iteration's scripts with a blanket `sed` on the iteration number also rewrites the reused worktree path** (`.wt-world-iter459-…`). One relaunch cost ~1 min. Instance 1; recorded, not a process change.
- **Dev moved 18 files under the PR in one fire** (attended row 275 S3–S5, the OS-after-files docs, the trajectory panel removal), including `docs/QUICKSTART.md`, which many finish tests read. A PR green on a stale merge ref says nothing about the merge, so the branch was updated with dev and CI re-run on that exact tree before merging; one more attended merge still slipped in before the merge button, and merge CI covered it.
- **New CI timing flake, instance 2 within this fire (also red on the docs-only record PR #762, race attempt 1):** `cmd/world-publish` `TestAppsVerbSlowConfirmation` (attended row 274 M1b-2) gives each store phase 50 ms and failed under CI `-race` with "context deadline exceeded"; 10/10 locally at head and base under load ~14, green on re-run. Not World loop code and not this iteration's item (one item per iteration); recorded for whoever owns row 274 M1b-2 next, with the measured cause: a fixed 50 ms per-phase store budget is tighter than a CI race runner's put.
- **The stem rule is written for the controller, and a controller under time pressure delegates it.** The planner did the job correctly here, but the rule's point is an independent check. Running it late (after the executor) still caught nothing missing.

**Progress:** 1.0: clauses 1–7 MET; goal unmoved. On `dev`:
- the runner records an observed PR's finish through `record-observed` and one W28 transaction;
- the PR URL compare tolerates owner/repo case;
- the terminal finish's single-use guarantee is restored.

**Ruled out:**
- **Splitting M1+M2 into their own PR and parking M3a for S11d:** judge-459 found M1 and M2 sound and B1 small. Re-judging the same code twice would cost a CI and a judge round for no new evidence.
- **Re-planning S11c from scratch:** M1–M3a were judged sound apart from B1/B2.
- **Running the Chrome leg on M4:** no UI or asset change.

**Next:** row 243 **V4 S11d**:
- detach and revoke after the record, with a terminal action state for the finished action;
- judge-460's carries: a route-level row for the used-head repair wiring, rows for the `Base.SHA`/`ReportSHA256`/`Draft` field guards in `verifyObservedFinish`;
- then the S11b §8 remainder (dispatched-but-unproven push line, undispatched expiry, definitive push rejection, successor finish, second runner process, N3, start-to-PR Chrome).

Row 274 follows row 243 V4 (D-WORLD-130 = A).

## 461 — 2026-11-30 — row 243 V4 sprint 11d LANDED (PR #766, merge `21e9bb6a`), round 1: after the observed World record the runner detaches exactly the finished worktree and revokes exactly the frozen episode credentials (reserved → dispatched → observed, each read back) and one CAS ends the finish action in `succeeded`; judge-460's 12 surviving guards die at named behavioural rows; the operator-action AILANG law gains the finish row; M1 215 + M2 → 1,062 lines; judge sonnet PASS 84, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11d, the record-460 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `452705ea`): no S11d commit, plan, branch or PR. S11c merged as `75cadb8b`; `git diff --stat 75cadb8b 452705ea -- cmd host docs app` = 6 files, +807/−0, all row-275 law drift tests and `host/lawratchet`.
- Design `w-world-address-bar-verbs-v4` quorum: PROCEED, 3/3 pass, `absent_reviewers` empty.
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives.
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–460 reported. Key names are in the private controlplane notice only.
- **Attended ruling acknowledged:** D-WORLD-140 = **B** (*"lets do 140 - B and we send a message to ailang to help do so"*). It was recorded directly in the ledger at `6edbbf14` (PR #761, 13:25, between fires; created `ded68d7a`). `mission_ledger_provenance.sh` reads `verdict=fleet` (non-squash). On this rig the fleet bot is also the identity of Mark's attended sessions, and no World fire was live at 13:25, so the row is **not re-opened**. It is flagged here for the record. Row 286 is ordered after rows 274 M2 and 276 and was not this fire's pick.

**Gate 1:**
- The main checkout is on the attended `feat/surface-apps-lane` with uncommitted work, so it was not touched; state was read from origin.
- Base `452705eab278898d493e02e70afedd7bb88fb92a@2026-11-30T12:48:31Z`.
- Skill drift: all 14 files at the resolved symlink target match origin.
- Dev check-runs on `452705ea`: verify success, Go build+test and race pending at read; the parents `e1c1045f` and `72393ac7` are 3/3 success.
- No own-account open PR.

**Routing evidence:**
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed);
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes. The REQUIRED judge ran on the Agent tool (`sonnet`, foreground). **Every required role spawned; none failed to spawn.**
- **First World fire on worktree slots** (skill `e5336c1b1`, landed 10:21 today): sprint `exec-1` on `sprint/world-iter461-row243-v4s11d`, pristine `base-1`, `judge-1` at the M2 commit, `record-1`. Every acquire was `ready` within one 20–30 s wait.
- Token use:
  - controller `claude-opus-5-5` (session; tok: not reported);
  - planner `codex:gpt-6.2-sol` 489,433 (~55 min);
  - executor `codex:gpt-6.2-sol` 59,527;
  - evaluator Agent `sonnet` 153,529 (52 tool calls, ~28 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.

**Baseline** on pristine `452705ea` (`base-1`). Every leg was 0 except:
- cmd-plain 11 (row-271 real-binary e2e);
- daemon-plain 5 under load ~55 (the 3 SeTools e2e tests, plus `TestAGUISlowReaderCutIsResumable` and `TestSeToolsRunBenchmarkTasksEndToEnd`);
- daemon-race 3;
- verifygate 1 (`TestMissionConfigDefaultFlowIntegration`);
- broker 1 (`TestExecProtectedCheckTimeout`).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, ~55 min, rc 0) → plan `89a1de43`, **outcome A**.
- **M1, test-only, 215 lines:** a named behavioural row for each of judge-460's 12 survivors. The used-head-only repair through `record-observed` and the forged `Base.SHA`/report digest/draft requests are rows under `pr/record-observed`; the terminal `done` without a PR number is a `TestEpisodeFinishTerminalApprovalReuse` row. `^TestEpisodeFinish` is the permanent daemon selector.
- **M2, 1,062 cumulative (1,064 unfiltered, +1 line in `scripts/verify_ail.sh`):**
  - **Freeze:** one atomic `actionID:targets` row freezes the worktree, linked admin, ref, finished SHA, record ref and the episode's exact credential IDs before the first cleanup dispatch.
  - **Steps:** `actionID:detach` and `actionID:revoke` cleanup steps go v1 reserved → v2 dispatched → v3 observed.
  - **Detach:** `update-ref --no-deref HEAD <sha> <sha>`, after checking the raw HEAD; a moved HEAD or a different ref blocks.
  - **Revoke:** the shared loop with an explicit frozen ID list, ownership checked, absence read back.
  - **Terminal:** one CAS, `awaiting-pr-confirmation → succeeded`, only on exact record and targets receipts plus both observed steps.
  - **Law:** `operatoraction.ail` +1 `allowed` row, `countAllowed` 9 → 10, the cleaned status line. The pinned `ailang prompt` was read before the edit.
  - Schema 0; context roots and subprocess sites equal the base.
- **False premise caught:** the directive said the card shows "finish record and cleanup pending". Base says "finish recorded" (`docs/QUICKSTART.md:2302`), and the plan kept that text.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive 452705ea` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check (iteration-459 process fix), run BEFORE the executor this time:** the controller's own stem derivation (48 tests across the touched files) is 48/48 in the planner's list; a fabricated name reads absent.
- **M1 focused:** accept outside / 1777 / race OK. Named mutants: **all 12 judge-460 survivors KILLED** at their named rows, the 2 must-live controls SURVIVED, `UNEXPECTED 0`.
- **M2 focused:** accept outside / 1777 / race OK. Named: 33 KILLED, 3 must-live SURVIVED, 2 `INSTRUMENT-FAILURE`. Both failed at the named row:
  - `cleanup-revoke-refreshes-ids` failed with exactly the expected text, and the judge independently KILLED it;
  - `cleanup-terminal-never-completes` (`AND 2=` → `AND 3=`) failed one assertion earlier, on the terminal CAS conflict.

  The controller reads both as KILLED.
- **M2 whole**, against the base fail sets:
  - cmd-plain 11 = 11; daemon-plain 3 ⊆ 5; daemon-race 3 = 3; store 0/0;
  - cmd-race: one new fail, `TestWorldContextAndStatusline` (`world-context: signal: killed`, `hosts_awareness_test.go`, a file M2 does not touch). It passed 3/3 alone under `-race` at the stage and at the base.
- **Chrome:** M2 paired 3/3 vs 3/3 for cmd and daemon at load 3–9. M1 read cmd 2/3 at base vs 1/3 at stage at load ~40. M2's stage contains M1's changes, so its clean reading supersedes M1's.
- **Guard-instrument defect** (the plan's `commit-guards.sh`):
  - It put `TMPDIR` under a ~95-char scratch path. At that length `host/broker` `TestExecFailureClassesReachTheRecord` truncates its reason with "…" and **fails at the pristine base too**. With a 57-char path, base and stage both pass.
  - The other guard reds (`TestAilangRunCapsOnTheToolBinary`, `TestExecProbeNet6ForeignDialIsRetriedNotRefused`) are listed load-sensitive. They sit in a package with 0 changed files, and each passed alone at M1 and at the base.

**Executor** (`codex:gpt-6.2-sol`, run in parallel with the outside legs): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`. Manifests 4/4 and 23/23; `cmp` 4/4 and 23/23 to the stages (controller re-checked). One deviation: it set `REHEARSAL_ROOT` so the acceptance logs went to `exec-logs`. That is harmless.

**Commits:**
- plan **`89a1de43`**;
- **M1 `f78c6893`** (215);
- **M2 `e34d5dbe`** (1,062; guards rc 0 on that run).

M1's first two gate runs refused on the guard-instrument reds above. The third ran the broker attribution plus the subprocess-site, law, lawratchet and semantic_share checks, after accept outside/1777 had already passed on the identical tree. Secret scan `scanned=27 hits=0 control=ok`; no closing keywords.

**Judge** (Agent `sonnet`, ~28 min, own slot `judge-1` at `e34d5dbe`, restored): **PASS 84**, 0 blocking.
- **M1:** production diff empty; all 12 judge-460 exact edits KILLED at their named rows; rows behavioural (refusal class, POST count, read log, byte-equal world and credential DBs).
- **M2:** read line by line. Nothing happens before the observed record; `succeeded` is reachable only through the exact-bytes CAS; the PR link is kept. The new law row is exactly the finish `awaiting → succeeded` row. Mutating the Go site's from-state is KILLED by `TestOperatorActionLifecycleLaw`, and widening the law is KILLED by the AILANG inline test. The `verify_ail.sh` change is only 8 → 9. `verify_ail`, `semantic_share` and `lawratchet` passed.
- **Mutants:** 9 planner ids re-run as expected. 28 of its own: 11 KILLED (incl. the must-die control), 13 SURVIVED (incl. the must-live control). The survivors mostly duplicate a store CAS or an exact-byte check.
- **Real row gap:** `detach-observed-reattached-allowed` — the `!detached` fence on an already-observed detach has no row.
- Non-vacuity shown; no existing assertion weakened; census 215 / 1,062; no commit-creating git in new tests; `pr/cleanup` race 5.3–7.0 s, `TestSessionRevokeByEpisode` green alone.
- **Controller re-measured the gap:** with the fence removed, the whole `TestOperatorFinishRouteWorker` is rc 0 and all 13 cleanup rows pass. The gap is confirmed and carried. The code guards the case; only the row is missing.

**Gate 3b:**
- Dev moved during the fire: attended #765 (surface apps lane, `host/surfacepage` only, no file shared with this sprint).
- PR #766 opened on base `bfe698dd`. CI **3/3 at attempt 1** (verify, Go build+test, race), then `MERGEABLE CLEAN` and merged `--match-head-commit` → **`21e9bb6a`**.
- Merge CI: run 46457998662 on `21e9bb6a` **3/3 success** at attempt 1 (verify, Go build+test, race) → **LANDED**.

**Found:**
- **The plan's guard script reds for its own location.** A long `TMPDIR` truncates a broker error message at the base too. It cost two commit-gate runs (~25 min). Instance 1 for this test; it is the iteration-133 location class (*the location you run a check FROM is part of the instrument*), now in path length rather than `/tmp`.
- **The rig was loaded to ~55 by other sessions' work for most of the fire.** Load-sensitive tests flipped in both directions (`TestAGUISlowReaderCutIsResumable` red at base, `TestWorldContextAndStatusline` red at stage, M1 Chrome 2/3 vs 1/3). Each was settled by an alone re-run or a low-load pair, never by rc.
- **The planner checked a premise in the directive and found it false**: the "cleanup pending" line did not exist. That is rule 3b(v) working in the right direction.
- **Slots worked** on their first World fire: four slot trees, all ready at once, none cold-built from scratch.
- The background-task time limit stopped a long chained outside job (focused M1+M2 and two Chrome legs) after the M1 Chrome leg. The M2 Chrome leg was re-run on its own. Chain fewer legs per background call.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`:
- the finish runner cleans up exactly what it finished and ends the action in `succeeded`;
- judge-460's guards are pinned;
- the lifecycle law covers the new transition.

**Ruled out:**
- Running the M1 commit gate a third time in full: accept outside/1777 had passed on the identical tree. Only the guard step was in question, and its reds were measured at the base.
- Treating `TestWorldContextAndStatusline` as M2's: the failure is a subprocess kill in a file M2 does not touch, and it passed 3/3 alone at both trees.
- Blocking on the judge's re-attached-HEAD gap: it is a missing row, not a missing guard (reproduced). It is carried to S11e.

**Next:** row 243 **V4 S11e**:
- judge-461's carries: a row for HEAD re-attached after the observed detach and before the revoke; a >500-credential revoke row or a cap refusal; a stronger premature-success mutant (`0<`); pin or delete the redundant runner guards;
- then the unproven already-dispatched push line, undispatched expiry, definitive push rejection, the successor finish, the second runner process, N3, start-to-PR Chrome.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter461/readings.md`.

## 462 — 2026-11-30 — row 243 V4 sprint 11e LANDED (PR #769, merge `ffbcb1a8`), round 1: judge-461's surviving guards die at named behavioural rows (test-only M1); a 501-credential witness proves the finish cleanup freezes and revokes every episode credential; a dispatched-but-unproven push now says so on the CLI and the card through one projection bound to a new AILANG derivation; M1 529 + M2 → 780 lines; judge sonnet PASS 82, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11e, the record-461 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `9ce16890`): no S11e commit, plan, branch, PR or worktree; S11d merged as `21e9bb6a`; the four mission slots were clean.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (PROCEED 3/3, 2026-11-18).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (4 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–461 reported. Key names are in the private controlplane notice only.
- Inbox: no unread `mission-world` messages; the two old unread rows on other inboxes predate this fire and were handled by earlier iterations.

**Gate 1:**
- Base `9ce168900d177209a583cbb14cf249f76f50fc21@2026-11-30T17:00:15Z`. The main checkout is 6 behind origin with attended untracked work, so it was not touched; state was read from origin.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- Dev check-runs on `9ce16890` (docs-only record): verify success at read, Go build+test and race pending; `21e9bb6a` was 3/3 at merge (iteration 461).
- No own-account open PR.

**Routing evidence:** base=ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91@2026-11-30T21:08:33Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, polled to completion). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 497,857 (~52 min); executor `codex:gpt-6.2-sol` 45,657 (~3 min); evaluator Agent `sonnet` 122,029 (44 tool calls, ~38 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter462-row243-v4s11e`, pristine `base-1`, `judge-1` (detached candidate), `record-1`.

**Baseline** on pristine `9ce16890` (`base-1`, load 2–6): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3 and daemon-race 3 (the `TestSeTools*` real-binary tests). verifygate and broker were 0 at this load.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `9639e739`, **outcome A**.
- **M1, test-only, 529 lines:** a behavioural row for each judge-461 survivor — `detach-observed-reattached`, the writer's owner re-check, record-ref/commit/start-base/config/manifest-ref mismatches, targets version, detach owner and old-SHA compare, reserved version, two-action ordering, partial reserve count, wrong-step-owner advance, revoke of an absent id, a read-back error (a disposable SQLite trigger; no production hook) — and the stronger `0<` premature-success mutant replacing the weak one.
- **M2, 780 cumulative (784 unfiltered):** `TestOperatorFinishCleanupCredentialFreeze` (501 credentials through the real store; both cap mutants die there); `OperatorFinishJournal.PushStatus` shared by `operator_finish_runner.go` and `surface_operator_read.go`; `operatoraction.ail` +17 lines (`finishPushLine` and three examples), bound by `TestOperatorDerivationLaws`; `scripts/verify_ail.sh` pinned count; QUICKSTART example run as printed. Schema 0; context roots and subprocess sites equal the base.
- **False premise caught:** the directive said the cleanup freeze used the 500-capped `ListSessions`. It uses `ListEpisodeSessions` (`LIMIT -1`, `operator_finish_cleanup.go:103`); the capped call is `finishProfile` (`episode_finish_operator.go:123`). The carry became a witness, not a fix.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive 9ce16890` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check** (before the executor): the controller's own derivation (11 tests across the touched files) is 11/11 in the planner's list; a fabricated name reads absent.
- **M1 focused:** accept outside / 1777 / race OK; named mutants `UNEXPECTED 0` (every judge-461 survivor KILLED, must-live controls SURVIVED).
- **M2 named** (re-run after the first job hit the 2 h background cap): 10 KILLED incl. both `push-*-projection-bypassed`, must-live SURVIVED, `UNEXPECTED 0`. Accept outside-1777 and outside-race OK.
- **M2 whole** vs base fail sets: cmd-plain 11 = 11; daemon-plain 3 = 3; store-race 0. daemon-race timed out at 45 m under load (INSTRUMENT FAILURE) and was re-run: 3 = 3, 0 new. store-plain's `TestConvertedStoreMethodsM5a/M5b` (timing bounds) passed 2/2 alone on stage and base and the whole package passed at load ~20. cmd-race's `TestCLIRealSubprocessEpisode` (`build subprocess binary: signal: killed`) passed alone under `-race`; base cmd-race itself took 1,350 s at load 79–95.
- **Not run:** the plan's Chrome legs (load 30–195 most of the fire; CI skips Chrome). Recorded as unmeasured.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`; manifests 3/3 and 15/15; `cmp` to the stages 3/3 and 15/15 (controller re-checked).

**Commits:** plan **`9639e739`**; **M1 `42870e6b`** (529; the plan's commit gate passed first time); **M2 `37f66304`** (780).
- **M2's commit gate took six runs.** The plan's gate failed three times: twice its pristine-base focused leg hit the 20 m test timeout at load 96–195, and once the stage leg's only red was `TestOperatorWorktreeWindow` (paired alone 2/2 stage vs 2/2 base, and 2/2 beside the new M2 tests). The controller then gated on the stage only: stem selectors 0 new vs base; `host/verifygate` `TestMissionConfigDefaultFlowIntegration` red 2/2 at the PRISTINE BASE too at load 25–34; broker `TestAilangRunCapsOnTheToolBinary`/`TestExecProtectedCheckTimeout` passed alone (0 M2 files in `host/broker`); then lawratchet, the subprocess-site test, both operator law drift tests, `semantic_share.sh --check`, the semantic-share arms and pinned `verify_ail.sh` all rc 0.
- Secret scan `scanned=17 hits=0 control=ok`; no closing keywords.

**Judge** (Agent `sonnet`, ~38 min, own slot `judge-1` at candidate `542998e8` = M1 + the executor's M2 snapshot; the controller proved `542998e8^{tree}` = `37f66304^{tree}` = `b9e8e1d5`): **PASS 82**, 0 blocking.
- **M1:** production diff empty; all 18 judge-461 exact edits and the stronger premature-success mutant KILLED at their named rows; rows behavioural (refusal class plus a 5-way unchanged-state snapshot); the read-back fault adds no production hook.
- **M2:** the 501 witness mints through the real store API and checks every credential frozen in order and revoked; both cap mutants die there; a resumed credential stays live, consistent with design §3.3. The new line cannot appear for an undispatched or observed push; `"L" + line[1:]` is safe (`PushStatus` always begins "local commit"); both projection bypasses KILLED; QUICKSTART run as printed.
- **Law:** mutating `PushStatus` is KILLED by `TestOperatorDerivationLaws`; mutating the `.ail` body survives the Go drift test but `ailang test` kills it (`finishPushLine_test_2`); `allowed`/`countAllowed` unchanged; the `verify_ail.sh` change is one pinned count.
- **Mutants:** 28 of its own: 17 KILLED; 12 survivors duplicate store/runner pre-conditions (cleanup CAS digest/receipt/version predicates, runner dispatch-receipt and start-remote fences, frozen-step owner); 2 equivalent by reading; its must-die control `ctl-must-die-stateguard` (complete from a non-awaiting state) SURVIVED — a row gap.
- Non-vacuity shown; no existing assertion weakened; census 780 / control 529; fixture identity explicit; the 501 witness `-race` 13.4 / 15.7 / 4.0 s at load (budget 12 s, minimum inside).
- **Judge finding reproduced by the controller:** "`TestOperatorFinishRouteWorker` failed in 2 of 3 `-race` runs at load 55–60" — re-run alone under `-race` at load ~23: PASS at stage (65.9 s) and at base (37.7 s). Not reproduced; the stage-vs-base gap is one noisy pair and is carried for CI's race time to decide.

**Gate 3b:** PR #769 CI 3/3 at attempt 1 on head `37f66304` (verify, Go build+test, race; race `cmd/ailang-worldd` 533.8 s, `host/daemon` 508.4 s against the 900 s bound), then `MERGEABLE CLEAN` and merged `--match-head-commit` → `ffbcb1a8`; merge CI run 46513488774 on `ffbcb1a8` **3/3 success** at attempt 1 → **LANDED**.

**Found:**
- **`commit-guards.sh` runs under `set -e`, so its first red guard silently skips every guard after it.** Two of M2's gate runs ended at verifygate and then broker, and the law, lawratchet, semantic-share and `verify_ail` guards had not run at all. Only reading which `.rc` files existed showed it. Instance 1.
- **The plan's commit gate re-measures the pristine base inside every commit,** so a load spike kills the gate for the BASE tree, not the change (two 20 m timeouts). Instance 1 for that shape.
- **A judge on a candidate commit saves a round trip:** building M1 + the executor's M2 snapshot as a detached commit in the judge slot let the judge start ~25 min before the gated M2 commit existed; identical trees were proven by tree hash.
- **The planner refuted a premise the controller wrote** (the 500-cap freeze). Rule 3b(v) working in the right direction, second iteration running.
- Another session held the rig at load 95–195 for about two hours; the 2 h background-task cap killed the focused-legs job mid-M2.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: judge-461's guards are pinned; the cleanup provably covers more than 500 episode credentials; an operator sees a dispatched-but-unproven push as such, on the CLI and the card, and the line is AILANG law.

**Ruled out:**
- Fixing the credential cap in production: the freeze already enumerates completely; a witness pins it.
- Treating `TestOperatorWorktreeWindow`, `TestConvertedStoreMethodsM5a/M5b`, `TestCLIRealSubprocessEpisode`, `TestMissionConfigDefaultFlowIntegration` or the two broker tests as M2's: each passed alone or failed at the pristine base too, in packages or files M2 does not touch.
- Blocking on the judge's RouteWorker `-race` reds: not reproduced alone at stage under `-race`.
- Running the Chrome legs at load 30–195: three paired readings would not be informative; recorded as unmeasured.

**Next:** row 243 **V4 S11f**:
- judge-462's carries: a row for completing from a non-awaiting state; rows for the cleanup CAS digest/receipt/version predicates, the runner dispatch-receipt and start-remote fences and the frozen-step owner; a cheaper 501-credential witness (or a race-budget note);
- then undispatched push expiry, definitive push rejection, the successor finish, the second runner process, N3, start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter462/readings.md`.

## 463 — 2026-11-30 — row 243 V4 sprint 11f LANDED (PR #771, merge `38467434`), round 1: judge-462's surviving guards die at named behavioural rows (test-only M1, 161); an admitted push whose card expired before it was dispatched now expires through the existing `awaiting-pr-confirmation → expired` transition and says so on the CLI and the card through one projection bound to the `finishPushLine` AILANG law (M2, 560 cumulative); judge sonnet PASS 84, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11f, the record-462 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `ffbcb1a8`): no S11f commit, plan, branch, PR or worktree.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (PROCEED 3/3, 2026-11-18).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (5 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–462 reported. Key names are in the private controlplane notice only.
- No rotation due: #752 was created after this week's Monday 07:00 local boundary.

**Gate 1:**
- Base `ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91@2026-11-30T22:18:14Z`. The main checkout was 10 behind origin with attended untracked work, so it was not touched; state was read from origin and from the open record branch.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- Dev CI on `ffbcb1a8` 3/3.
- **Iteration 462's record was not on `dev`:** PR #770 (docs only) was red on `go host build + test` at attempts 1–4, each time a different charter-listed load-sensitive test: `TestMarketingSupervisorFakeDaemonCleanup/shell-hup` (a1), `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (a2, a4; row 259), `TestWorktreeSnapshotRefusesAConfiguredFilter` (a3). Attempt 5 went 3/3; merged `--match-head-commit f2d9d1fc` → `ad590619`. Merge CI attempt 1 red on the race job only (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, row 266); `rerun --failed` → attempt 2 3/3.

**Routing evidence:** base=38467434ab5ddf3c20fda6747e40508d77cc7efd@2026-12-01T00:47:37Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0; codex 36.0% used / 45.4% allowed.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 643,726 (~41 min); executor `codex:gpt-6.2-sol` 91,815 (~4 min); evaluator Agent `sonnet` 142,537 (52 tool calls, ~28 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter463-row243-v4s11f`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `ffbcb1a8` (`base-1`, load 8–67): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3 and daemon-race 4 (`TestSeTools*`), verifygate-plain 1 (`TestMissionConfigDefaultFlowIntegration`). cmd-race 0 at 519.8 s (recorded once by the plan's supplement script).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `73149bb8`, **outcome A**.
- **M1, test-only, 161 lines:** a behavioural row for each judge-462 survivor — `complete-not-awaiting` (the judge's own must-die control), `reserve-wrong-action-digest`, `complete-step-receipt`, `complete-step-version`, `next-record-version`, `advance-targets-version`, `advance-detach-receipt` (host/store); `record-dispatch-push`, `record-dispatch-pr`, `start-remote-mismatch`, `frozen-sha`, `frozen-owner` (runner); `TestOperatorFinishCardState`.
- **501 witness:** left as is with every assertion; `MintSession` owns its transaction and no batch API exists, so no honest cheaper form. Measured `-race` 3.48–9.93 s at stage (budget 12 s).
- **M2, 560 cumulative (562 unfiltered):** `finishCardCanExpire` lets the card-expiry selector and CAS expire an action whose ONLY push step is the linked approved decision's undispatched v1 reservation under the action's owner; a dispatched, observed, foreign-owner or mismatched push still blocks. Reuses `awaiting-pr-confirmation → expired` (no new `allowed` row; `countAllowed` 10; 12 state-update sites unchanged). `PushStatus` gains the expired-undispatched line, shared by the CLI and the card; `operatoraction.ail` `finishPushLine` +3 inline rows (`verify_ail.sh` pin 3 → 6). `TestOperatorFinishExpiryDispatchRace` (both orders and concurrent). Schema unchanged.
- **Moved to S11g:** definitive push rejection (83 measured boundary lines; a real bare-repo non-fast-forward probe exits 1 with git's rejection class in 0.37 s), the successor finish, the second runner process, N3, start-to-PR Chrome, judge-456's carries.
- **Premises corrected:** `reserved-not-expired` lives in `operator_finish_readback_test.go:291` and the real rejection row starts at `operator_finish_push_test.go:221`, not the files the S11e plan named.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive ffbcb1a8` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (18 tests across the touched files) is 18/18 in the planner's 376-selector list; a fabricated name reads absent.
- **M1 focused:** acceptance OK; race pairs cmd min −5.16 s, daemon −0.48 s; outside mutant `j462-card-state-widened` KILLED at `TestOperatorFinishCardState`, `UNEXPECTED 0`; guards 8/8 rc 0.
- **M2 focused:** acceptance OK; race pairs cmd min −11.12 s, daemon −0.89 s; `expiry-cli-projection-bypassed` and `expiry-card-projection-bypassed` KILLED at `readback/reserved-expired`, `UNEXPECTED 0`; guards rc 0.
- **M2 Chrome:** paired base vs stage, cmd 2/3 vs 2/3 (`TestVerbBarEpisodeReportInChrome`, `TestVerbBarWhyInChrome` red on both sides), daemon 3/3 vs 3/3.
- **M2 whole** vs base fail sets: cmd-plain, cmd-race (523.3 s), daemon-race, store-plain, store-race equal. daemon-plain added `TestSeToolsRunBenchmarkTasksEndToEnd` — alone at the pristine base FAIL/PASS/FAIL, at stage PASS ×3 (a se-tools mock e2e test: "the mock saw [POST, GET], want exactly the one POST"). The whole leg's guard run added broker `TestExecProtectedCheckTimeout` and `TestIndeterminatePublishAppendsNoOutcomeAndIsNeverRetried`; M2 changes 0 broker files and both pass 2/2 alone at base and at stage.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`; manifests 3/3 and 18/18; `cmp` to the stages 3/3 and 18/18 (controller re-checked).

**Commits:** plan **`73149bb8`**; **M1 `4fb10fa8`** (161; the plan's commit gate passed first time); **M2 `b69c7945`** (560).
- **M2's commit gate:** all nine guards rc 0 (verifygate, broker, lawratchet, broker subprocess sites, lifecycle and derivation laws, semantic share and its arms, pinned `verify_ail.sh`) — the S11f `commit-guards.sh` runs every guard and prints a full table, fixing iteration 462's `set -e` defect. Its acceptance leg's only red was the attributed `TestSeToolsRunBenchmarkTasksEndToEnd`. The controller committed on a recorded gate over those logs (`commit-M2-recorded.cmd`, every leg rc 0 except daemon = base set + that one test). The first version of that gate demanded a `FAIL SET OK` line per leg, which outright-passing legs never print; it refused, and was fixed to read the per-leg `.rc` files.
- Secret scan `scanned=20 hits=0 control=ok`; PR body `hits=0`; no closing keywords.

**Judge** (Agent `sonnet`, ~28 min, own slot `judge-1` at candidates M1 `8880858b` / M2 `b9a42195`; the controller proved `4fb10fa8^{tree}` = `5b6fef6b` and `b69c7945^{tree}` = `cf3208f7`, each equal to its candidate): **PASS 84**, 0 blocking.
- **M1:** production diff empty; every judge-462 edit KILLED at its named row and passing unmutated; `j462-ctl-must-die-stateguard` KILLED at `complete-not-awaiting`; rows behavioural (refusal class plus byte-identical state).
- **M2:** an ad hoc store test showed a second push, a dispatched v2, an observed v2 and a v3 push all refused with `ErrOperatorConflict`, store bytes unchanged; a push with no owner is blocked by a schema CHECK. Expiry keeps the commit, `v3_id`, approval, receipts and the v3-card step; after expiry the runner cannot dispatch. The race has one winner in every order. The new line appears only for an expired v1 reservation; CLI and card share `PushStatus`; QUICKSTART run as printed.
- **Law:** pinned `verify_ail.sh` rc 0 (isolated state), `semantic_share.sh --check` rc 0, lawratchet ok, both drift tests pass; Go `PushStatus` mutants die at `TestOperatorDerivationLaws`; an `.ail` text mutant dies under `ailang test`.
- **Mutants:** 23 production + 5 `.ail`; M2 fence/boundary/projection/status mutants KILLED, must-die KILLED. Survivors: 3 equivalent or redundant M2 (`v3link`, `phase-ne-observed`, `status-phase-dropped`); 8 predicates in the M1-pinned cleanup code no M1 row names (the owner ones real, the phase ones mostly equivalent by phase/version coupling); 3 `.ail` variants (`version == 1 → >= 1`, `version == 2 → >= 2`, `phase == "reserved"` dropped in the expired branch).
- Planner-ledger re-runs 11, all KILLED at named rows; must-live `expiry-sql-live-spacing` SURVIVED as labelled. Non-vacuity shown (3 weakenings). No existing assertion weakened (`readback/reserved-not-expired` became `reserved-expired` by design; the never-expire-a-dispatched-push guarantee survives at store level). Census 560 / control 161. No new commit-creating git call in tests. `-race`: `readback/reserved-expired` 0.21 s, M1 rows ≤ 0.11 s each, credential freeze 3.08 s; daemon +0.
- **Judge finding reproduced by the controller:** the `.ail` `phase == "reserved"` survivor — every `expired = true` inline row is (reserved, 1), ("", 0) or (reserved, 2), so the mutant passes all six; carried.
- **Judge hygiene:** its `/tmp` cleanup ran `rm -rf /tmp/j[A-Za-z0-9]*`, which can delete other sessions' `/tmp/j…` entries. Not measured what else it removed.

**Gate 3b:** PR #771 CI 3/3 at attempt 1 on head `b69c7945` (run 46544522882: verify, Go build+test, race; race `cmd/ailang-worldd` 342.9 s, `host/daemon` 374.5 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` at `ad590619` (the docs-only iteration-462 record) and merged `--match-head-commit` → `38467434`; merge CI run 46546302549 on `38467434` **3/3 success** at attempt 1 (race `cmd/ailang-worldd` 334.5 s, `host/daemon` 370.8 s) → **LANDED**.

**Found:**
- **A docs-only record PR needed five CI attempts,** each red a different charter-listed load-sensitive test. One more datum for rows 254/258/259 and the cost of load-sensitive tests on records.
- **The recorded-gate fallback is itself an instrument:** my first version refused on a format assumption (a line only printed on partial failure). Rule 3a aimed at the controller's own gate, caught by its refusal.
- **The S11f guard script runs every guard** and prints rc per guard, so the iteration-462 `set -e` defect is closed for this sprint's gates.
- **The judge's broad `/tmp` glob** is a hazard on a shared rig; the evaluator directive should forbid glob deletes outside its own named dirs.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: judge-462's guards are pinned; an admitted push on an expired card no longer sticks — the action expires keeping its commit and evidence, and the CLI and card say so, as AILANG law.

**Ruled out:**
- Treating `TestSeToolsRunBenchmarkTasksEndToEnd` as M2's: red 2 of 3 alone at the pristine base, green 3 of 3 at stage; M2's daemon change is one card projection.
- Treating broker `TestExecProtectedCheckTimeout` / `TestIndeterminatePublishAppendsNoOutcomeAndIsNeverRetried` as M2's: 0 broker files changed; 2/2 alone at both base and stage.
- A cheaper 501-credential witness: no batch mint API; the planner kept every assertion and claimed no timing credit.

**Next:** row 243 **V4 S11g**:
- judge-463's carries: pin the cleanup-CAS owner predicates (record owner in the selector and shared const, step owner in Complete, targets owner in Advance); a cmd-level row for a v2 push at expiry; law rows for (observed, 1, expired) and the `>=` version variants; decide whether the `v3link` predicate needs a row;
- then definitive push rejection, the successor finish, the second runner process, N3, start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter463/readings.md`.

## 464 — 2026-12-01 — row 243 V4 sprint 11g LANDED (PR #773, merge `ba93cdc5`), round 1: judge-463's surviving guards die at named behavioural rows (M1, 125: owner predicates on the cleanup record, step and targets rows; the linked V3 predicate; a runner row for a dispatched push at card expiry; two `finishPushLine` law rows); a definitively rejected push now ends the finish action in `failed` through a new `awaiting-pr-confirmation → failed` transition bound to the operator-action AILANG law, while every ambiguous push outcome stays unproven (M2, 559 cumulative); judge sonnet PASS 88, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11g, the record-463 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `a103a984`): no S11g commit, plan, branch, PR or worktree.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (PROCEED 3/3, 2026-11-18).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (6 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–463 reported. Key names are in the private controlplane notice only.
- No rotation due: #752 was created after this week's Monday 07:00 local boundary.

**Gate 1:**
- Base `a103a9842835d80a4de80127f77a8b82d872fa66@2026-12-01T02:17:23Z`. The main checkout was 18 behind origin with attended untracked work, so it was not touched; state was read from origin.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- **Dev CI red on `a103a984`** (the docs-only iteration-463 record merge), run 46550297921 attempt 1: `go host build + test gate` failed on `cmd/world-publish` `TestAppsVerbSlowConfirmation` ("compare and set registry head outcome is uncertain … context deadline exceeded") and `go race gate` on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (same message shape as its earlier instances). The parent `38467434` was 3/3 green. `gh run rerun --failed` → attempt 2 **3/3 success**. Both are charter-listed load flakes on a docs-only tree; neither outranked the queue.

**Routing evidence:** base=ba93cdc503720461f2274b890948609087ebf847@2026-12-01T04:41:36Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0; codex 37.0% used / 48.7% allowed.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 417,011 (~38 min); executor `codex:gpt-6.2-sol` 58,529 (~3 min); evaluator Agent `sonnet` 119,078 (43 tool calls, ~16.5 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter464-row243-v4s11g`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `a103a984` (`base-1`, load 2–24): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3 and daemon-race 4 (`TestSeTools*`), broker-plain 1 (`TestAilangRunCapsOnTheToolBinary`, charter-listed load). verifygate-plain 0 this time. cmd-race 0 at 559.2 s (the plan's supplement script).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `af3ec0bc`, **outcome A**.
- **M1, 125 lines (Go production diff empty; +5/−1 sketch):** `TestOperatorFinishCleanupCAS` rows `next-record-owner`, `reserve-record-owner`, `complete-step-owner`, `complete-record-owner`, `advance-targets-owner` kill the five judge-463 owner survivors; the three phase survivors are EQUIVALENT-PROVEN by `*-plus-receipt` double mutants (receipt equality ties phase); `TestOperatorFinishAdmittedExpiry/approved-unlinked-request` kills `j463-e-v3link-dropped`; `j463-e-status-phase-dropped` dies at `TestOperatorDerivationLaws`; `finishPushLine` inline rows 7/8 for (observed, 1, expired) and (reserved, 3, expired) kill the three `.ail` survivors; `TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry` drives a v2 push at card expiry through a runner turn (no expiry, one read-only remote lookup, unchanged evidence).
- **M2, 559 cumulative (563 unfiltered; sketch +21/−11):** `host/worktree` keeps the push child's exit code and stderr apart; a push is a typed rejection only on exit 1 with git's exact `<sha> -> <branch> (non-fast-forward)` or `(pre-receive hook declined)` status, untruncated and not timed out; everything else stays unproven. `FailOperatorFinishPush` CAS (id, digest, generation, owner, kind, state, push step) moves `awaiting-pr-confirmation → failed`; `operatoraction.ail` gains that `allowed` row (`countAllowed` 10 → 11) and the `failed` branch of `finishPushLine` (pin 6 → 8 → 9). Line: "local commit SHA retained; PR confirmation REQUEST verified; push rejected; the runner stopped before opening a pull request". Real non-fast-forward and pre-receive-hook fixtures. Schema unchanged.
- **Moved to S11h:** the successor finish (measured seams: 9-line empty-path gate, 91-line local prep, 31-line fresh-card freeze), the second runner process, N3, start-to-PR Chrome, the judge-456 carries.
- **Premises corrected by the planner:** receipt equality accounts for cleanup phase equivalence; the linked V3 request needs its own predicate; the Go projection distinguishes the proposed version variants. The controller baseline lacked a cmd-race leg (supplied by the plan's script).

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2` from the plan onto a fresh `git archive a103a984` is `diff -r` rc 0 against `st-M1`/`st-M2` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (22 tests across the touched files) is 22/22 in the planner's 394-selector list; a fabricated name reads absent.
- **M1 focused:** GATE_RESULT issue=0; acceptance rc 0; `v2-expiry-selector-admits-dispatched` KILLED at `push/dispatched-unproven/at-expiry`, UNEXPECTED 0; race pairs cmd −4.02 / +7.07 / +4.61 s, daemon +0.33 / +0.31 / −0.21 s; guards 9/9 rc 0.
- **M2 focused:** GATE_RESULT issue=0; 11 outside mutants KILLED at named `push/definitively-rejected*`, `push/race-rejected` and `at-expiry` rows, UNEXPECTED 0; race pairs cmd +11.05 / +14.14 / +12.01 s (min 11.05 under the 12 s cap), daemon −0.42 / +0.04 / +2.35 s.
- **M2 whole** vs base fail sets: cmd-plain, cmd-race (552.4 s), daemon-plain, daemon-race, store-plain, store-race, worktree-plain, worktree-race all equal; guards rc 0.
- **M2 Chrome:** paired base vs stage, cmd 2/3 vs 3/3, daemon 3/3 vs 3/3.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2 and `FINAL_APPLY_RC 0`; manifests 5/5 and 17/17; `cmp` to the stages 5/5 and 17/17 (controller re-checked, and the worktree equals `st-M2`).

**Commits:** plan **`af3ec0bc`**; **M1 `d7e733fe`** (125; the plan's commit gate passed first time); **M2 `78bcc8b9`** (559; commit gate accept 0, all nine guards rc 0 — verifygate, broker, lawratchet, broker subprocess sites, lifecycle and derivation laws, semantic share and its arms, pinned `verify_ail.sh`).
- Secret scan of the committed files (as a tar) `scanned=19 hits=0 control=ok`; PR body `hits=0`; no closing keywords.

**Judge** (Agent `sonnet`, ~16.5 min, own slot `judge-1` at candidates M1 `86699536` / M2 `0d9d7370`; the controller proved `d7e733fe^{tree}` = `86699536^{tree}` = `2dab28d4` and `78bcc8b9^{tree}` = `0d9d7370^{tree}` = `09c1c5f7`): **PASS 88**, 0 blocking.
- **M1:** every judge-463 survivor re-applied from its spec: the owner, v3link, status-phase and `.ail` edits die at their named rows; the phase singles survive as claimed and their `+receipt` doubles die while `+version` doubles survive, so the equivalence holds (rests on writer invariants; no schema CHECK found). Go production diff 0 lines. The v2-at-expiry row asserts no expiry, read-only reconciliation and unchanged evidence.
- **M2:** classification needs no timeout, untruncated stderr, exit exactly 1 and the exact status line; real `git push` against a bare repo with a real pre-receive hook; after rejection the commit and approval evidence stay, no re-dispatch, no PR path; the store CAS is fenced on id, digest, generation, owner, kind, state and the push step; the new line shows only for the rejected case on both card and CLI; the QUICKSTART line is driven as printed.
- **Law:** the new SQL site is bound (changing its target state fails `TestOperatorActionLifecycleLaw`); Go `PushStatus` mutants die at `TestOperatorDerivationLaws`; `.ail` mutants die under `ailang test`; `verify_ail.sh` changes only pins; `verify_ail.sh`, `semantic_share.sh --check`, `host/lawratchet` pass.
- **Mutants:** 18 Go + 9 `.ail` of its own; must-die KILLED, must-live SURVIVED. 13 planner-ledger ids re-run outside the sandbox (six M2), all as labelled. Non-vacuity: two of three weakenings flipped a credited kill (the third was still killed by another row).
- **Survivors carried to S11h (test strength; production correct):** `nff-accepts-remote-prefix` (no fixture shows a `remote:` line cannot supply the client status), `nff-prefix-match`, `hook-sha-dropped` (same ref with another reason or SHA), `lc-all-dropped`, `exit-not-128`, `status-failed-first` (failed with a non-v2 version is unreachable), `store-kind-dropped`, `store-version-not1` (redundant with state and step predicates).
- **Judge finding reproduced by the controller:** `nff-accepts-remote-prefix` applied (count 1, hash changed, vet ok) → `TestPushIsolatedDefinitiveRejection` rc 0 mutated and unmutated; carried.
- Race: `TestOperatorFinishRouteWorker` 58.95 / 61.30 s against 51.76 s at base (+7 to +9 s); no `host/daemon` test added.

**Gate 3b:** PR #773 CI 3/3 at attempt 1 on head `78bcc8b9` (run 46573815997: verify, Go build+test, race; race `cmd/ailang-worldd` 599.0 s, `host/daemon` 559.7 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` still at `a103a984` and merged `--match-head-commit` → `ba93cdc5`; merge CI run 46576022834 on `ba93cdc5` **3/3 success** at attempt 1 (race `cmd/ailang-worldd` 341.6 s, `host/daemon` 373.7 s) → **LANDED**.

**Found:**
- **`TestAppsVerbSlowConfirmation` reached its third recorded instance** (iteration 460 twice on race legs, now dev HEAD `a103a984` on the plain host build+test leg) → filed as row 288 per D-WORLD-109 (2).
- **S11g's cmd race cost sits near its cap:** M2 focused race deltas 11.05 / 14.14 / 12.01 s (min under the 12 s plan cap), judge +7 to +9 s on `TestOperatorFinishRouteWorker`. Whole-package cmd race at stage 552.4 s against 559.2 s at base, so package headroom against the 900 s CI bound is unchanged.
- **A zsh word-split trap reached the secret scan:** an unquoted multi-line `$files` became one path and the scanner answered `instrument-failure scanned=0` (rc 0 on the second form); scanning a `git archive` tar of the same files gave `clean scanned=19`. The scanner failed closed, as designed.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: judge-463's guards are pinned; a push git definitively rejects now ends the finish in `failed`, keeping the commit and evidence, and the CLI and card say so, as AILANG law; every ambiguous push outcome stays unproven.

**Ruled out:**
- Treating dev's red on `a103a984` as a regression: docs-only tree, parent `38467434` 3/3 green, both failing tests charter-listed load flakes, attempt 2 3/3 green.
- Treating `nff-accepts-remote-prefix` as a production defect: production requires the exact ` ! [rejected] ` prefix, which a hook's `remote:`-prefixed line cannot match; only the test pin is missing.

**Next:** row 243 **V4 S11h**:
- judge-464's carries: rejection-classifier fixtures for a `remote:`-prefixed spoof line, the same ref with another reason, and another SHA; the `LC_ALL` and exit-128 predicates; decide the redundant store `kind`/`version` predicates;
- then the successor finish, the second runner process, N3, start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter464/readings.md`.

## 465 — 2026-12-01 — row 243 V4 sprint 11h LANDED (PR #775, merge `7ef6ef48`), round 1, outcome B: judge-464's eight rejection-classifier and store survivors die at named real-git behavioural rows or are proven redundant (M1, 128: a hook-forged `remote:` status line, another rejection reason and another SHA stay unproven, the push child runs under `LC_ALL=C`, an exit other than 1 stays unproven, a reserved-v1 failed `PushStatus` row bound to `finishPushLine`, a reserved-v3 refusal in `FailOperatorFinishPush`); the successor finish's two clean-worktree admission refusals are pinned by selectable rows (M2a, 213 cumulative); Go production diff empty; judge sonnet PASS 86, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11h, the record-464 Next (a fresh plan).
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** valid, 127 rows, 0 OPEN.
- **Re-measured at pick** (`origin/dev` `e2800306`): no S11h commit, plan, branch, PR or worktree; the exec/base/judge/record slots were clean (iteration 464's state, committed and merged).
- Design `w-world-address-bar-verbs-v4` quorum artifact present (round 2 PROCEED 3/3, 2026-11-18; round 1 blocked 1 reject / 2 pass).
- Claim sent to `controlplane` before routing.

**Gate 0:**
- Stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (9 comments, all the loop's own).
- Step 6a: 0 crash notices (control 107:4). 5 transcript-scan notices in the window, all on #635, the same five earlier fires that iterations 451–464 reported. Key names are in the private controlplane notice only.
- No rotation due: #752 was created after this week's Monday 07:00 local boundary.

**Gate 1:**
- Base `e2800306b1c905d21d01b2feb3d5745c228f8cf6@2026-12-01T06:17:26Z`. The main checkout was 19 behind origin with attended untracked work, so it was not touched; state was read from origin.
- Skill drift: all 14 files match origin at both the resolved symlink target and the pin worktree.
- Dev CI on `e2800306` (run 46579594895): 3/3 success; `check-runs` total 3, all green.
- Open PR from the fleet account: #768 `fix/commit-applyrevision-requires` (an attended `world/core` fix, not a mission branch) — left alone.

**Routing evidence:** base=7ef6ef4886c95055a31794a7e1ed120c72878dbb@2026-12-01T08:18:04Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0; codex 38.0% used / 52.0% allowed.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 373,368 (~26 min); executor `codex:gpt-6.2-sol` 58,178 (~3 min); evaluator Agent `sonnet` 120,866 (50 tool calls, ~19.4 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter465-row243-v4s11h`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `e2800306` (`base-1`, load 3–21), now with a cmd-race leg (iteration 464's gap): every leg 0 except cmd-plain 11 (row-271 real-binary e2e), daemon-plain 4 (three `TestSeTools*` + `TestSeToolsRunBenchmarkTasksEndToEnd`), daemon-race 3, broker-plain 1 (`TestWorktreeSnapshotRefusesAConfiguredFilter`, charter-listed load) and verifygate-plain 1 (`TestMissionConfigDefaultFlowIntegration`, charter-listed load). cmd-race 0 at 495 s.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `3ba7585a`, **outcome B**.
- **M1, 128 lines (Go production diff empty):** real `git push` against local bare repos with real pre-receive hooks. `remote-spoof` (a hook echoes a forged ` ! [rejected] <sha> -> <branch> (non-fast-forward)`; git relays it as `remote: …` plus its own `(hook declined)` client status) kills `nff-accepts-remote-prefix`; `fetch-first` (git's real other reason) kills `nff-prefix-match`; `pre-receive/wrong-sha` kills `hook-sha-dropped`; `child-locale` (the real child observes `LC_ALL=C`) kills `lc-all-dropped`; `other-exit` (a wrapper keeping git's real rejection stderr but exiting 2) kills `exit-not-128`; `finishPushLine_test_10` (reserved v1, failed) kills `status-failed-first` via `TestOperatorDerivationLaws`; `TestFailOperatorFinishPush/reserved-version-three` kills `store-version-not1`; `store-kind-dropped` REDUNDANT (the kind+state double dies at `start-with-foreign-push`). `verify_ail.sh` pin 9 → 10. The plan records that the S11g phase-vs-receipt equivalence rests on writer invariants (no schema CHECK).
- **M2a, 213 cumulative:** `TestOperatorFinishSuccessorAdmissionRefused/empty-review` and `/signed-empty-preparation` pin the two clean-worktree refusals at a retained HEAD (refusal class plus unchanged HEAD, action, steps, receipts, card); `newFinishFixture` gains an explicit identity.
- **Cut to S11i, with measured seams:** the full successor (the 41-line catalogue freezer, 90-line private preparation, 75-line claim/revalidation, 31-line card freeze, 17-line dedup block need the new action's observed commit and check journal); N3 (4-line HEAD guard and 3-line title guard; both existing fixtures move HEAD, so a title-only row and double are still due).
- **Premise found false (by the judge, reproduced by the controller):** the plan's "no pre-existing test kills it" for `empty-review` — the existing `TestOperatorFinishRouteWorker` expiry rows (`operator_finish_expiry_test.go:101`) also kill the dropped `len(tree.Paths) == 0`; the new row is a ~1 s selectable witness of a guard the 59 s route-worker test already pins.

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2a` from the plan onto a fresh `git archive e2800306` is `diff -r` rc 0 against `st-M1`/`st-M2a` for cmd, host, docs, scripts and sketches; the Go production diff is empty (only `_test.go`, the sketch and the pin differ from base).
- **Stem check:** the controller's own derivation (41 tests across the touched files and stems) is 41/41 in the planner's 355-name list; a fabricated name reads absent. (The first attempt was an instrument failure — a sed delimiter collision printed `derived=0` — and was redone in Python before any verdict.)
- **M1 focused:** GATE_RESULT issue=0; all 14 named mutants as labelled (must-die KILLED, must-live and raw-only controls SURVIVED), UNEXPECTED 0; guards rc 0.
- **M2a focused:** GATE_RESULT issue=0; 17 named mutants as labelled, UNEXPECTED 0; cmd race pairs +1.03 / +0.29 / +0.32 s; guards rc 0.
- **M2a whole** vs base fail sets: cmd-plain (11 = 11), cmd-race (0; 651 s at load ~20 vs 495 s base), daemon-plain (3 vs base 4, base-only load flake), daemon-race (3 = 3), store and worktree plain and race all equal.
- **Chrome:** M1 cmd 3/3 vs 3/3, daemon base 3/3 vs stage 2/3 — the red is `TestSurfaceLiveChrome`'s `TempDir RemoveAll cleanup: … profile/Default: directory not empty` at load 21, and `host/daemon` is byte-identical between base and M1; M2a cmd 3/3 vs 3/3, daemon base 2/3 vs stage 3/3.

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2a and `FINAL_APPLY_RC 0`; manifests 4/4 and 6/6; `cmp` to the stages 4/4 and 6/6 (controller re-checked).

**Commits:** plan **`3ba7585a`**; **M1 `e24a0337`** (128; commit gate accept 0, nine guards rc 0); **M2a `8c91ad19`** (213; attempt 1 refused on `host/broker` `TestProtectedGitFilterPreflight/no-filter` — "open …/spawns: no such file or directory" at 18.7 s inside the loaded whole package; alone 2/2 green at stage and base in 1.8 s, `host/broker` byte-identical; attempt 2 accept 0, all nine guards rc 0).
- Tree equality: `e24a0337^{tree}` = candidate `eaf4d512^{tree}` = `91c223d4`; `8c91ad19^{tree}` = candidate `7e96c2db^{tree}` = `b0b0de58`.
- Secret scan of the committed files (as a tar) and the PR body `scanned=9 hits=0 control=ok`; no closing keywords.

**Judge** (Agent `sonnet`, ~19.4 min, own slot `judge-1` at candidates M1 `eaf4d512` / M2a `7e96c2db`): **PASS 86**, 0 blocking.
- **M1:** every judge-464 survivor re-applied from its exact spec edit dies at its named row (unmutated green); `child-locale` observes the real child's environment; `other-exit`'s exit-2 wrapper is synthetic but a fair witness; `store-kind-dropped` redundant (double run by the judge); the `.ail` row is bound to Go (mutating its expected text fails `ailang test` and `TestOperatorDerivationLaws`).
- **`remote-spoof` fixture:** the raw hook stderr is padded; the raw-only check lets the remote-prefix mutant survive, and the kill uses the same real stderr relayed with only that line's trailing spaces stripped (`/usr/bin/sed`). The judge rates it fair; its Linux portability is UNMEASURED (CI is the reading).
- **M2a:** `signed-empty-preparation` unique among the tests it ran; `empty-review` not unique (above).
- **Law:** `verify_ail.sh`, `semantic_share.sh --check`, `host/lawratchet` pass; `verify_ail.sh` changes only the pin.
- **Mutants:** 16 own production mutants plus controls; one unexpected survivor, `o3` (the non-fast-forward match ignoring the SHA; only the pre-receive branch has a wrong-SHA row). 16 planner ids re-run outside the sandbox, all as labelled. Non-vacuity: weakening `child-locale`, `empty-review` or `signed-empty-preparation` lets its credited mutant survive.
- **Found, not attributed to the sprint:** `TestOperatorFinishRouteWorker` fails when run inside one `-run` set with the finish stem list ("refusals drew randomness 0 times, want 9"); alone it passes — an order dependence in the base suite.
- **Judge finding reproduced by the controller:** `o3` applied (count 1, vet ok) → `TestPushIsolatedDefinitiveRejection` rc 0 mutated and unmutated; carried. Race: new cmd test 0.65 / 0.46 s under load ~11; `TestPushIsolatedDefinitiveRejection` 6.96 s.

**Gate 3b:** PR #775 CI 3/3 at attempt 1 on head `8c91ad19` (run 46603696104: verify, Go build+test, race; race `cmd/ailang-worldd` 346.4 s, `host/daemon` 373.6 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` still at `e2800306` and merged `--match-head-commit` → `7ef6ef48` (tree identical to the head); merge CI run 46605645024 attempt 1 red on the race job only, at row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (instance 8, same message shape); `rerun --failed` → attempt 2 **3/3 success** (race `cmd/ailang-worldd` 594.9 s, `host/daemon` 551.8 s) → **LANDED**.

**Found:**
- **Two first-instance load reds, both attributed by paired alone runs:** `host/broker` `TestProtectedGitFilterPreflight/no-filter` (spawn file absent at 18.7 s under whole-package load; 1.8 s alone 2/2 at stage and base) and `host/daemon` `TestSurfaceLiveChrome` (`TempDir` cleanup races Chrome's profile writes; base also went 2/3 on the same set an hour later). Neither reaches row-filing (D-WORLD-109 (2) files at the third instance).
- **A base-suite order dependence** in `TestOperatorFinishRouteWorker` (judge; unattributed, not reproduced by the controller) — noted for the S11i planner, who will run that test beside the new successor rows.
- **Row 266 instance 8:** the merge CI race leg went red at attempt 1 on `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (same message shape) on a tree identical to the 3/3-green PR head; appended to row 266.
- **A controller breach of the iter-448 Repo Profile rule:** M2a's commit gate attempt 1 (08:31–08:44 local) started while the controller's own M2a Chrome leg was still running (it finished ~08:40), and the judge had only just stopped; its one red (`TestProtectedGitFilterPreflight`, 18.7 s in-package vs 1.8 s alone) is consistent with that contention and cost one ~13-minute re-run. Next time: start a commit gate only after `ctl_outside_all.done` exists and no judge is running.
- **The baseline now includes cmd-race** (495 s at load ~6); S11h adds ≈0.3–1 s to it.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: the push-rejection classifier is pinned against a hook-forged status line, another reason, another SHA, a non-C locale and a non-1 exit, all from real git; the failed status line and the failed CAS have their remaining rows; the successor finish's two admission refusals have selectable witnesses.

**Ruled out:**
- Treating the M2a commit-gate `host/broker` red as the sprint's: M2a touches no broker file, the identical tree was green in M1's gate, and the test passed 2/2 alone at stage and base.
- Treating the M1 Chrome daemon 2/3 as the sprint's: `host/daemon` and `host/surfacepage` are byte-identical between base and M1, the failure is a `TempDir` cleanup error rather than an assertion, and the base itself read 2/3 on the M2a Chrome run.
- Treating `o3` as a production defect: production compares the whole `<sha> -> <branch> (non-fast-forward)` status for equality; only the test row is missing.

**Next:** row 243 **V4 S11i**:
- the full successor finish (fresh card, receipt carry; seams measured in the S11h plan §1.2);
- a non-fast-forward wrong-SHA classifier row (judge-465 `o3`);
- then the second runner process, N3 (title-only row and double), start-to-PR Chrome, the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter465/readings.md`.

## 467 — 2026-12-01 — row 243 V4 sprint 11i LANDED (PR #777, merge `0495f586`), round 1, outcome B: judge-465's `o3` survivor dies at a real-git `non-fast-forward/wrong-sha` row and the positive row asserts git's exact status (M1, 8, Go test only); card expiry and definitive push rejection refuse to certify a terminal no-effect boundary when the action has any later label/PR/record/cleanup step, and rejection also requires the exact linked approved decision and a single push reservation (M2a, 194 cumulative, two `host/store` production files); judge sonnet PASS 88, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11i, the record-465 Next — a restart of iteration 466.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN (`mission_decisions.sh --check`).
- **Iteration 466 died mid-planner (orphan, credited here).** Its fire (`world-1796120193-…`, 11:16 local) claimed S11i, acquired `exec-1` on `sprint/world-iter466-row243-v4s11i` and started the codex planner; the planner log stops at 11:27 with a stub plan (2,368 B, every section `PENDING`) and the rig rebooted around 14:43 (driver log rotated; `uptime` 12 min at this fire's Gate 0). Attribution by residue: no commit, no push, no PR, no record; `/tmp` (its directive) was wiped by the reboot, so this fire recovered the directive from the planner's own codex log and re-ran the planner from scratch on the same base. The slot's untracked stubs were salvaged by `acquire`.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (round 2 PROCEED 3/3, 2026-11-18). Claim sent to `controlplane` before routing.

**Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (12 comments, all the loop's own). Step 6a: 0 crash notices (control 107:4); 5 transcript-scan notices, all on #635, the same five earlier fires iterations 451–465 reported (key names only in the private controlplane notice). No rotation due.

**Gate 1:** base `f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc@2026-12-01T13:55:28Z`. The main checkout was 31 behind origin with attended uncommitted work (surface apps lane), so it was not touched; state read from origin. Open PRs: #768 (attended `world/core` fix) only — left alone.
- **Dev CI on `f22cecf2` (run 46613714154) was RED and outranked the queue; settled as known flakes, all three reds verified first-hand from the job logs:** attempt 1 — race job `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (row 266, instance 9) and the host build+test job's post-test `curl: (22) … error: 618` downloading a release asset (its `go test` passed); attempt 2 (re-run by iteration 466) — race job `cmd/world-publish` `TestAppsVerbSlowConfirmation` (row 288, instance 4: "put revision: store: put object outcome is uncertain … context deadline exceeded", a different store phase from instance 3's registry-head CAS); this fire re-ran `--failed` → attempt 3 **3/3 success**. The race job's two `WARNING: DATA RACE` lines are its deliberate `racecontrol` positive control, not a finding.

**Routing evidence:** base=f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc@2026-12-01T13:57:25Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0 (43.0% used / 58.2% allowed at driver start).
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, background, completed with a full report on disk). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 470,713 (~43 min); executor `codex:gpt-6.2-sol` 46,429 (~3 min); evaluator Agent `sonnet` 90,337 (30 tool calls, ~7.6 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter467-row243-v4s11i`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `f22cecf2` (`base-1`, load 3–25, groups A and B overlapped): cmd-plain 11 (row-271 real-binary e2e), daemon-plain 3, daemon-race 3, every other leg 0; cmd-race 0 at 643 s; verifygate 0 (156 s); broker 0 (269 s).

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `96dec93b`, **outcome B**.
- **M1, 8 lines (Go production diff empty):** `TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha` — a wrapper runs real `git push … <base>:refs/heads/<branch>` (hooks off) so git's own ` ! [rejected] <base> -> <branch> (non-fast-forward)` line names the base while the classifier is asked about the tip; it stays unproven and kills `o3`. The positive row now asserts the full `<sha> -> <branch> (non-fast-forward)` status and `exit status 1`.
- **Carries:** `empty-review` re-described as a fast selectable witness of a guard the RouteWorker expiry rows already pin (`s11i-inherited-empty-review-route` KILLED at `TestOperatorFinishRouteWorker/card/restart-expired` with the whole-root selector); the RouteWorker order dependence is reproduced and carried with counts (a slash-filtered selector runs 0 RouteWorker children and draws randomness 0 of 9 times; the full root draws 9).
- **M2a, 194 cumulative (two production files):** new SQL fragment `finishNoLaterRemoteStep` ANDed into `finishCardCanExpire` and `FailOperatorFinishPush`; the latter also joins `verb_requests` on the action's `v3_id` with `outcome='approved'` and `identity = request_id||'@'||decision_ref`, and requires exactly one push step. New `TestOperatorFinishTerminalEvidence` (171 lines). No transition, state, status line, `.ail` or schema change.
- **Cut to S11j, measured:** the full successor (a 262-line scratch successor trial, 450 with its witness, reached `awaiting-pr-confirmation` with a fresh card at the retained SHA through an in-process mux); **a false fixture premise found** — the route tests' `/v1/commit` stub (`operator_finish_route_test.go:221-228`) echoes `selectedHead` without persisting an object or membership row, so a successor needs a real-history fixture; N3 (a 78-line scratch witness killed the title omission at exact HEAD).

**Controller (outside the sandbox):**
- **Round trip:** `diff M1`/`diff M2a` from the plan onto a fresh `git archive f22cecf2` is `diff -r` rc 0 against `st-M1`/`st-M2a` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (13 tests stem-matched to the 4 touched Go files) is 13/13 in the planner's 264-name list; a fabricated name reads absent.
- **M1 focused:** GATE_RESULT issue=0 — acceptance, route-order and named legs rc 0; `j465-o3-nff-sha-dropped` KILLED at `non-fast-forward/wrong-sha`, both must-live controls SURVIVED; guards rc 0.
- **M2a focused:** GATE_RESULT issue=0 — 12 named M2a mutants KILLED at their named `TestOperatorFinishTerminalEvidence` rows, the comment must-live SURVIVED; cmd race pairs (route tests, unchanged code) +3.04 / +0.66 s and a third reading; guards rc 0.
- **M2a whole** vs base fail sets: cmd-plain (11 = 11), cmd-race (0; 367 s), daemon-plain (3 = 3), daemon-race (3 = 3; 439 s), store and worktree plain and race 0.
- **Chrome paired:** M1 cmd 3/3 vs 3/3, daemon 3/3 vs 3/3; M2a cmd base 2/3 vs stage 2/3, daemon 3/3 vs 3/3 (`cmd/ailang-worldd` untouched by M2a).

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1 and M2a and `FINAL_APPLY_RC 0`; manifests 1/1 and 4/4; `cmp` to the stages 1/1 and 4/4 (controller re-checked).

**Commits:** plan **`96dec93b`**; **M1 `fe68f127`** (8; commit gate accept 0, guards 0); **M2a `88fe72ac`** (194; accept 0; guards all rc 0: verifygate, broker whole and subprocess-site test, lawratchet, both operator law drift tests, semantic share and its arms, `verify_ail.sh`).
- Tree equality: `fe68f127^{tree}` = candidate `6abe9c71^{tree}` = `133f76ca`; `88fe72ac^{tree}` = candidate `1376b810^{tree}` = `8c54b933`.
- Secret scan of the committed files (as a tar) and the PR body `scanned=7 hits=0 control=ok`; no closing keywords.
- **Controller slip, self-corrected:** the plan was first committed before the executor ran, but the plan's §7 block asserts `HEAD == base` with the plan files untracked; the controller undid its own commit in its own slot (`reset --mixed`, plan files byte-identical by recorded sha256) and re-committed the plan after the executor.

**Judge** (Agent `sonnet`, ~7.6 min, own slot `judge-1` at candidates M1 `6abe9c71` / M2a `1376b810`): **PASS 88**, 0 blocking (Correctness 28, Tests 27, Security 18, Standards 9, Scope 6).
- **`o3`:** judge-465's exact edit re-applied dies at `non-fast-forward/wrong-sha`; the fixture's rejection line is genuine git output; a fair witness of "git's status names another SHA".
- **M2a:** each predicate killed at a named row asserting the conflict class and unchanged state. **No legitimate path refused:** `ReserveOperatorFinishPush` writes `card.Request+"@"+decision` (`operator_finish_card.go:284`) and admits only `outcome='approved' AND decision_ref=?` (:272); `verb_requests.go:38` forces `decision_ref` on approval; label/PR steps are reserved only after an observed push, which already blocked expiry (reserved v1) and rejection (reserved v2). Defence in depth, design §3.3/§4.3, not scope creep in its view.
- **Mutants:** 17 own production mutants, every edit asserted applied and compiled; survivors `count<=1` and `coalesce(decision_ref,'')` argued equivalent, and its first JOIN edit added a never-firing disjunct (its own instrument; `l2` JOIN-to-any-request KILLED at `failed/unlinked-approval`). 14 planner ids re-run outside the sandbox, all as labelled. Non-vacuity 5/5. Laws: no `.ail` change; lawratchet, semantic share, both drift tests pass. Race: store test 1.8–2.0 s, worktree test 4.2–5.0 s at load ~11.
- **Findings:** a subtest-filtered `-run` of `TestOperatorFinishRouteWorker` fails unmutated (judge-465's order dependence; the controller's outside route-order leg shows the same 0-of-9 draw); outcome B is measured, not hand-waved, but the successor is now deferred twice — **S11j must not cut it again without a measured reason**.

**Gate 3b:** PR #777 CI 3/3 at attempt 1 on head `88fe72ac` (run 46688969827: verify, Go build+test, race; race `cmd/ailang-worldd` 347.0 s, `host/daemon` 375.5 s against the 900 s bound). While the sprint ran, attended PR #768 (`world-core`, 14 files, disjoint from this diff — `comm -12` empty) merged as `23f24871`, whose dev CI hit row 265's race flake (instance 4; `rerun --failed` issued). #777 stayed `MERGEABLE CLEAN` and merged `--match-head-commit` → `0495f586`; merge CI run 46692435336 **3/3 success at attempt 1** (race `cmd/ailang-worldd` 348.4 s, `host/daemon` 375.7 s) → **LANDED**.

**Found:**
- **Orphan iteration 466** (above): a reboot killed a fire mid-planner; its only durable residue was the codex log, which carried the whole directive. Worth knowing: `/tmp` directives do not survive a reboot, the state-dir copy of the planner log does.
- **Row 266 instance 9** (dev `f22cecf2` attempt 1) and **row 288 instance 4** (attempt 2, a different store phase: `put object` rather than the registry-head CAS) appended to their rows.
- **A post-test `curl: (22) … 618`** in the host build+test job (attempt 1) — first instance; green on re-run. Not row-filed (D-WORLD-109 (2) files at the third instance).

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: the push-rejection classifier is pinned against a wrong-SHA non-fast-forward status from real git; a finish action can only end `expired` or `failed` when nothing remote followed its push reservation and the rejection is bound to the action's own approved decision — the exact evidence a retried (successor) finish will need.

**Ruled out:**
- Treating dev's red on `f22cecf2` as a code regression: `f22cecf2` is docs-only over the green `7ef6ef48`, all three reds are charter-listed or infrastructure, and attempt 3 is 3/3 green.
- Treating the M2a tightening as refusing a legitimate expiry or rejection: the judge traced every writer and schema check (above), and the base expiry/rejection rows still pass unchanged in whole `host/store` plain and race.
- Treating the judge's surviving `l` mutant as a test gap: its own edit added a disjunct that never fires; the substantive JOIN mutant (`l2`) is killed.

**Next:** row 243 **V4 S11j**:
- the full successor finish (fresh card, receipt carry) on a real-history fixture instead of the `/v1/commit` stub (measured in the S11i plan §1.2) — not to be cut a third time without a measured reason;
- then the second runner process, N3 (title-only row and double), start-to-PR Chrome, the judge-456 carries, and the RouteWorker order dependence (selectable subtests).

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter467/readings.md`.

## 468 — 2026-12-01 — row 243 V4 sprint 11j LANDED (PR #786, merge `2f5d6d57`), round 1, outcome A: every `TestOperatorFinishRouteWorker` subtest is selectable by `-run` with per-row exact draw deltas (M1, 100, test only); the successor finish — an expired or definitively failed finish with a retained commit retried as a new signed action on one fresh V3 card at the exact retained HEAD, source proof checked and receipts carried in one SQLite transaction, no second check or commit, old authority inert — with an executable QUICKSTART walkthrough over real World history (M2, 1,286 cumulative); N3 title-only fence witness (M3, 1,370, test only); judge sonnet PASS 80, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11j, the record-467 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN (`mission_decisions.sh --check`).
- No S11j plan, branch, PR or worktree at pick (`git log origin/dev --grep S11j` names only the 467 record; PR search none; all four slots clean).
- Design `w-world-address-bar-verbs-v4` quorum artifact present (round 2 PROCEED 3/3, 2026-11-18).
- **Controller lapse:** the controlplane claim (required when a sibling holds a dirty shared tree) was sent after routing (~21:20), not before.

**Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (14 comments, all the loop's own). Step 6a: 0 crash notices (control 107:4); 5 transcript-scan notices, all on #635, the same five earlier fires iterations 451–467 reported (key names only in the private controlplane notice). `mission-world` inbox: 0 unread. No rotation due.
- **Weekly external-issue sweep** (first run found since the 2026-11-30 rotation): 0 orphans of 1 open issue enumerated (#752 itself, charter 0 / log 10 / archive 0 / dashboard 1); positive control fired, negative control fired.

**Gate 1:** base `ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd@2026-12-01T17:48:01Z`. Skill drift check: no copy differs from origin. The main checkout was 39 behind origin with attended uncommitted work, so it was not touched; state read from origin. No open PRs from this account. Dev CI on `ffc2a7aa` (run 46698669633) 3/3 success at attempt 1.

**Routing evidence:** base=2f5d6d57ec31b4dcede14608b7243f1451f2af13@2026-12-01T22:21:25Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty; codex probe rc 0.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, foreground, full report on disk). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 603,336 (~68 min); executor `codex:gpt-6.2-sol` 56,310 (~3 min); evaluator Agent `sonnet` 133,405 (57 tool calls, ~34 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter468-row243-v4s11j`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `ffc2a7aa` (`base-1`, groups A and B overlapped): cmd-plain 11 (row-271 real-binary e2e), cmd-race 1 (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, row 266) at 739 s, daemon-plain 3, daemon-race 4 (the three SeTools e2e plus `TestSeToolsRunBenchmarkTasksEndToEnd`), broker-plain 1 (`TestAilangRunCapsOnTheToolBinary`, load), every other leg 0.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `1cd41001`, **outcome A** (1,370 of the 1,400 cap).
- **M1, 100 lines (test only):** the base's parent-level draw aggregate (`operator_finish_issue_test.go:218–222`) is replaced by each refusal row's own exact draw delta, including zero; the continuation fixture (read-back, push, PR/label, record, detach, revoke) runs once in its named row or in parent setup when filtered out. Planner recorder audit: 215 selectors pass.
- **M2, 1,286 cumulative:** admission (`host/store/operator_finish_successor.go`, 218 lines) admits only the newest committed terminal boundary of the episode in `expired` (frozen expiry, no push or exactly one linked reserved v1 push) or `failed` (exact linked approved v2 push with recorded definitive rejection), and refuses every later label/PR/record/cleanup step; the runner (`cmd/ailang-worldd/operator_finish_successor.go`, 77 lines) re-derives the review from the retained HEAD, tree, checks and World membership, claims and carries in one transaction, and the existing card freeze issues one fresh V3 request. Four `operatoraction.ail` lines (361, 365, 367, 382) drop the expired line's "no fresh review yet" clause; `countAllowed` start 13 / finish 11 and `finishPushLine` 10 unchanged; schema 10 unchanged.
- **Premises found false (planner, with file:line):** a pre-check report hash cannot be matched because the preceding MCP check legitimately advances the episode report (the successor signs the current report and matches the pinned checks instead); `git diff` on a dirty fixture rewrote index bytes even with `GIT_OPTIONAL_LOCKS=0` (hence `diff.autoRefreshIndex=false` with NUL numstat); moving only the aggregate leaves filtered rows starved of the reservation fixture.
- **M3, 84 lines (test only):** `readback/f6-title-only` holds HEAD at the retained SHA with a signed different title; `readback/f6-head-title` is the double.

**Controller (outside the sandbox):**
- **Premise check:** the judge-467 selector reproduced rc 1 at `ffc2a7aa` ("drew randomness 0 times, want 9") before the planner ran.
- **Round trip:** `diff M1/M2/M3` from the plan onto a fresh `git archive ffc2a7aa` is `diff -r` rc 0 against `st-M1/M2/M3` for cmd, host, docs, scripts and sketches.
- **Stem check:** the controller's own derivation (36 tests stem-matched to the touched Go files) is 36/36 in the planner's 388-name list; a fabricated name reads absent.
- **M1 focused:** acceptance, route-order, cmd race and named legs rc 0 (`s11j-extra-draw-root`, `-filtered`, `s11i-inherited-empty-review-route` KILLED; the comment must-live SURVIVED); guards red on `host/verifygate TestMissionConfigDefaultFlowIntegration/valid_ledger` only, at load ≈21 while the judge ran — charter-listed load flake, M1 does not touch `host/`, and the same guard passed in M2's cumulative tree and in the M3 commit gate.
- **M2 focused:** GATE_RESULT issue=0 — 62 named mutants KILLED at their rows, the must-live SURVIVED, 0 instrument failures; guards all rc 0.
- **M3 focused:** named legs as labelled (2 KILLED, 2 must-live SURVIVED), guards rc 0; acceptance red on `host/daemon TestSeToolsRunBenchmarkTasksEndToEnd` only ("the mock saw [\"GET  \" \"POST …\"]"). Attribution: M3's `host/` tree is byte-identical to M2's, which passed the same selector; alone, the stage export failed 2 of 4 while the stage worktree passed 3 of 3 and the pristine base failed 1 of 3 with the identical extra-`GET` symptom (and is in the base daemon-race fail set) — a pre-existing, charter-listed flake.
- **cmd race budget** (paired base/stage package time, route tests plus the new walkthrough): minimums M1 −15.95 s (noisy, judge running), M2 +5.68 s (13.04/5.68/15.27), M3 +2.47 s (7.16/2.47/17.84) against the 12 s cap.
- **Chrome paired (M3):** cmd 3/3 vs 3/3, daemon 3/3 vs 3/3.
- **M3 whole** vs base fail sets: cmd-plain (11 = 11), cmd-race (0 ⊂ 1; 468 s), daemon-plain (3 = 3), daemon-race (3 ⊂ 4; 547 s), store plain 0 and race 0 (84 s), worktree and surfacepage plain and race 0. The outside task hit the tool's 2-hour background cap after store-plain; the five remaining legs were re-run with the plan's own helpers (GATE_RESULT 0).

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1, M2 and M3 and `FINAL_APPLY_RC 0`; manifests 7/7, 25/25, 25/25; `cmp` to the stages equal.

**Commits:** plan **`1cd41001`** (committed after the executor ran); **M1 `8d861421`** (100; accept 0); **M2 `2798e798`** (1,286; accept 0); **M3 `dd1df882`** (1,370; accept 0; guards: attempt 1 refused only on the two attributed flakes (`TestSeToolsRunBenchmarkTasksEndToEnd` in the daemon acceptance leg; `TestMissionConfigDefaultFlowIntegration` in whole verifygate) at load ≈30; attempt 2: accept 0 and every guard rc 0 (verifygate whole, broker whole and its subprocess-site test, lawratchet, both operator law drift tests, semantic share and its arms, pinned `verify_ail.sh`)).
- Tree equality: `8d861421^{tree}` = candidate `4efeb2d9^{tree}` = `01d9e1b5`; `2798e798^{tree}` = `d2f142cd^{tree}` = `7a91996d`; `dd1df882^{tree}` = `98754218^{tree}` = `d85248d1`.
- Closing-keyword scan of every commit message and the PR body: 0 hits (control fired).

**Judge** (Agent `sonnet`, ~34 min, own slot `judge-1` at candidates M1 `4efeb2d9` / M2 `d2f142cd` / M3 `98754218`): **PASS 80**, 0 blocking.
- **M2 admission and authority:** `succeeded`, `uncertain`, `cancelled` (with and without commit), an expired action with a dispatched push, a failed action with a later step, another episode and a non-newest boundary all refuse with unchanged evidence at named rows; moved HEAD and dirty tree die at `walkthrough/head` and `walkthrough/dirty-worktree`; the old card cannot dispatch for either action; claim and carry are one transaction (`rollback` row kills `s11j-carry-atomic`); no second check or commit.
- **Rule 3k:** `TestOperatorFinishRetainedWalkthrough` reads `docs/QUICKSTART.md` itself and executes each printed line; the fresh-review remedy is withheld unless the live catalogue verifies; the history fixture is genuine (`store.Open` + `Commit` before the daemon opens).
- **Mutants:** 38 own (22 KILLED, 14 SURVIVED, controls as labelled, 4 non-compiling redone); 11 planner ids re-run outside the sandbox, all as labelled; non-vacuity 4/4. Laws, census (1,370; control 100), subprocess-site and context-root guards pass; no schema change.
- **Non-blocking (test-strength gaps, carried to S11k):** `freshReview` fail-open mutant survives (no cmd row sends an unproven boundary through it; production refuses every non-`ErrOperatorMissing` error — read by the controller at `operator_finish_successor.go:12–21`); `verifyRetainedFinish`'s `DeepEqual` re-derivation unexercised; `!i.baseMatches`, `local-sha`, `local-phase` survivors; the remedy can show for an older expired action while the newest boundary is another action; no deletion-only or mode-only dirty-tree row (production code reports them — hand-tested by the judge); new cmd tests cost about +12–20 s of test time under `-race` at load 7–11 (the controller's paired package-time minimum is +2.47 s).
- `verify_ail.sh` exited 1 in the judge's environment on `contract quality gate: Extra data`, identical at the pristine base; the planner's and the commit gate's isolated-state runs are rc 0 (the observatory-DB pollution class).

**Gate 3b:** PR #786 CI 3/3 at attempt 1 on head `dd1df882` (run 46755507095: verify, Go build+test, race; race `cmd/ailang-worldd` 617.6 s, `host/daemon` 568.2 s, `host/store` 156.3 s against the 900 s bound), with `origin/dev` at `1fa399aa` (attended PRs #780, #783, #784, #785 merged during the sprint; `comm -12` against this diff empty). `1fa399aa`'s own dev CI was red on row 288 (instance 5); this fire's `rerun --failed` made it 3/3 green before the merge. #786 was `MERGEABLE CLEAN` and merged `--match-head-commit` → `2f5d6d57`; merge CI run 46758796562 **3/3 success at attempt 1** (race `cmd/ailang-worldd` 351.6 s, `host/daemon` 377.0 s) → **LANDED**.

**Found:**
- **`TestSeToolsRunBenchmarkTasksEndToEnd`** reproduces at the pristine base outside the race job (1 of 3 alone, extra empty `GET` to its mock) — the charter lists it as load-sensitive; it is not load-only.
- **The Bash tool's 2-hour background cap** bounds a controller outside-leg batch; a sequential focused+Chrome+whole batch for a three-milestone sprint exceeded it (≈2 h 6 min). Split the batch across two background calls.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: a finish that expired or was definitively rejected can be retried as a fresh signed review of the same retained commit, with its checks carried rather than re-run, and the old approval cannot authorize anything.

**Ruled out:**
- Treating the M3 daemon red as the sprint's: M3 does not change `host/`, M2's identical daemon tree passed, and the pristine base fails the same way.
- Treating the M1 verifygate red as the sprint's: M1 changes only `cmd/` tests, and the same guard is green in M2's cumulative tree and the M3 commit gate.
- Treating the judge's +12–20 s cmd race reading as a budget breach: it is the new tests' own duration; the plan's budget is the paired package wall-time delta, whose minimum is +2.47 s (cmd-race whole 468 s against the 900 s bound).

**Next:** row 243 **V4 S11k**: the judge-468 test carries (`freshReview` unproven-boundary row, `DeepEqual` re-derivation, base/local-sha/local-phase, newest-boundary remedy, deletion/mode-only dirty rows, trim new cmd race time), then the second runner process, start-to-PR Chrome and the judge-456 carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter468/readings.md`.

## 469 — 2026-12-02 — row 243 V4 sprint 11k LANDED (PR #788, merge `fadbff8e`), round 1, outcome A as cut, test only (production diff empty): judge-468's thirteen surviving mutants die at named `-run`-selectable rows, `last-kind` and `local-phase` proven equivalent by killed doubles (M1, 343); two real runner processes share credentials and the episode lock — the second excluded while the first lives, taking over after a clean exit or SIGKILL with a new nonce and generation over the same single commit under the original step owner (M2, 724); M3 start-to-PR Chrome and M4 cut to S11l on a measured red; judge sonnet PASS 87, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11k, the record-468 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN.
- No S11k plan, branch, PR or worktree at pick.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (`mc_quorum_gate2` rc 0; round 2 PROCEED 3/3, 2026-11-18).
- **Controller lapse (second fire running):** the controlplane claim was sent after the planner spawn, not before.

**Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (16 comments, all the loop's own; the watermark file was absent, so the read was DEGRADED and covered the whole issue). Step 6a: 0 crash notices (control 107:4); 5 transcript-scan notices, all on #635, the same five earlier fires that iterations 451–468 reported (key names only in the private controlplane notice). `mission-world` inbox: 0 unread. No rotation due; the weekly external-issue sweep already ran in 468.

**Gate 1:** base `bab76fa924f02168e774e3db5a3685a2ff233cf7@2026-12-01T23:08:56Z`. Skill drift check: no copy differs from origin. The main checkout was 63 behind origin with 28 attended uncommitted entries, so it was not touched; state read from origin. No open PRs from this account. Dev CI on `bab76fa9` (run 46764178681) 3/3 success at attempt 1.

**Routing evidence:** base=fadbff8e0ef36f277e482a8410439c32e45fbb78@2026-12-02T01:42:20Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran on the Agent tool (`sonnet`, foreground, full report on disk). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (session; tok: not reported); planner `codex:gpt-6.2-sol` 491,644 (~46 min); executor `codex:gpt-6.2-sol` 48,903; evaluator Agent `sonnet` 112,409 (45 tool calls, ~23 min).
- Judge independence: **cross-vendor** (Anthropic sonnet vs OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter469-row243-v4s11k`, pristine `base-1`, `judge-1` (detached candidates), `record-1`.

**Baseline** on pristine `bab76fa9` (`base-1`): cmd-plain 11 (row-271 real-binary e2e), cmd-race 0 (625 s), daemon-plain 3 (SeTools e2e), daemon-race 4 (the three plus `TestSeToolsRunBenchmarkTasksEndToEnd`, 512 s), verifygate-plain 1 (`TestMissionConfigDefaultFlowIntegration`), broker 0, every other leg 0.

**Planner** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `78a76af5`, outcome A claimed for M1–M4 (1,111 lines, test only).
- **M1, 343:** a cmd row for each judge-468 survivor — a conflicting dirty boundary sent through `freshReview`, issue-time report drift against the signed manifest (`DeepEqual`), a moved base, review and read-back config, the carried owner and open check, the local receipt SHA, tracked mode-only and deletion-only changes, malformed numstat fields, and the fresh-review remedy shown only for the newest terminal action (store and CLI/card). `last-kind` and `local-phase` are argued equivalent, each with a killed double (`last-kind-double`, `local-phase-sha-double`).
- **M2, 381 (724 cumulative):** `TestOperatorRunnerProcessHandoff` re-executes the test binary as two runner processes (stdin command pipe, fd-3 reply pipe) over production `runnerKernelLock`, `OpenOperatorEpisodeLock`, heartbeat, `ClaimOperatorAction`, `reconcileCommit` and the git commit path.
- **M3, 313:** `TestOperatorStartToPRInChrome` — one browser start to the exact PR URL with a dropped start reply, reconnect, and a lost PR-create reply reconciled read-only. **M4, 74:** judge-456 carries (first-Enter diagnostics, the route fixture's historical comment, the decided-but-unread V3 Chrome row, the served-app liveness double under Node).
- **Premises found false (planner):** a reserved receipt SHA blocks the local phase on its own; the older-remedy defect does not reproduce unmutated; the writer lock is the right seam for the second process; the card's PR anchor needs a reload.

**Controller (outside the sandbox):**
- **Premise check:** all 13 judge-468 survivors re-applied at the pristine base and SURVIVED there (`judge-base-repro`), so each M1 kill is new.
- **Round trip:** `diff M1`–`M4` from the plan onto a fresh `git archive bab76fa9` is `diff -r` rc 0 against the stage trees.
- **Stem check:** 20/20 of the controller's own stem derivation in the planner's 364-name list; a fabricated name reads absent.
- **M1 focused:** GATE_RESULT 0 — the 13 named mutants KILLED at their rows, must-live SURVIVED; cmd race paired minimum +2.59 s of 12 (prior S11j cost +8.04 s).
- **M2 focused:** GATE_RESULT 0 — `m2-runner-lock`, `m2-episode-lock`, `m2-live-owner` KILLED, `m2-must-live` SURVIVED; race minimum −1.96 s; guards rc 0.
- **Chrome paired at M2:** cmd base 2/3 vs stage 2/3; daemon base 2/3 vs stage 3/3; the stage red is the known first-bar-entry `asks:[]` flake at load ≈12.8, and base failed once on each package (GATE_RESULT 0).
- **M4-stage whole** (a superset of M2) vs base fail sets: every leg equal to or inside base; race totals cmd 587.6 s, daemon 593.6 s, store 64.9 s, surfacepage 8.6 s.
- **M3/M4 cut:** the M4-stage Chrome leg failed `TestOperatorStartToPRInChrome/lost-reply-reconnect` 3 of 3 (`operator_start_finish_chrome_test.go:89: EOF`, `passkey_page_driver_test.go:104: driver: signal: killed`, ~120 s; it stalls waiting for the dropped-reply outcome text), while the same Chrome leg passed 3 of 3 at base. Its named-mutant control was also red. The controller cut M3 and M4 to S11l and landed M1+M2 (the plan's §8 remainder grows by those two).

**Executor** (`codex:gpt-6.2-sol`): `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1–M4 and `FINAL_APPLY_RC 0`; snapshots of 3, 4, 6 and 8 files, manifests verify, `cmp`-equal to the stages.

**Commits:** plan **`78a76af5`**; **M1 `a041eacc`** (343; accept 0, guards 0); **M2 `c5a8f09d`** (724; accept 0, `commit-guards.sh` OK — the controller's one edit to the planner's commit fence moved the guards from M4 to M2, now the last milestone).
- Tree equality: M1 `8062ab09` and M2 `8e7df93d` are the judge's candidate trees exactly.
- Closing-keyword scan of every commit message and the PR body: 0 hits (control fired).

**Judge** (Agent `sonnet`, ~23 min, own slot `judge-1` at candidates M1 `477a48c5` / M2 `f795b5a9`): **PASS 87**, 0 blocking.
- **M1:** all 13 carried mutants KILLED at their named rows, each failure caused by the mutated predicate; nine also re-checked to SURVIVE at base (the controller's base repro covers all 13).
- **Equivalence:** `last-kind` holds (the source SQL requires a commit step and the earlier-step loop refuses any non-last commit); `local-phase` holds by code reading (a reserved journal never fills `Commit.SHA`).
- **M2 genuine:** two OS processes over production lock/claim/commit code; SIGKILL asserted; takeover read from production state (generation +1, new nonce, step owner, journal phase, `rev-list --count` 1); no production hook.
- **Mutants:** 20 own (lock-shared ×2, generation and nonce reuse, skipped observe, must-die all KILLED; must-live SURVIVED; 2 instrument failures not counted), 20 planner ids re-run outside the sandbox, all as labelled; non-vacuity 3/3; existing tests only strengthened; census 724 (control 343); subprocess-site and context-root guards pass.
- **Non-blocking (carried to S11l):** the `len(steps) > 32` cap is untested; a 2-field numstat record is untested (would panic at `fields[2]`); `liveRunner` comparing generation only and a widened claim stale window survive; the new tests' own `-race` cost read 14.7 / 6.8 / 7.9 s against 12 (the paired package-time minimum is −1.96 s).

**Gate 3b:** PR #788 CI 3/3 at attempt 1 on head `c5a8f09d` (run 46787484035: verify, Go build+test, race; race `cmd/ailang-worldd` 347.7 s, `host/daemon` 375.1 s, `host/store` 98.4 s against the 900 s bound), with `origin/dev` unmoved at `bab76fa9`. #788 was `MERGEABLE CLEAN` and merged `--match-head-commit` → `fadbff8e`; merge CI run 46789318773 **3/3 success at attempt 1** (race `cmd/ailang-worldd` 358.5 s, `host/daemon` 380.4 s, `host/store` 101.0 s) → **LANDED**.

**Found:**
- **A Chrome leg the planner could not run in its sandbox can still red a whole milestone tail.** Listener/Chrome rows are `UNINFORMATIVE UNDER SANDBOX`, so `lost-reply-reconnect` was first executed by the controller; the S11l plan should treat it as unproven.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: the retried-finish and successor-path guards are now pinned by named rows, and a two-process runner handoff (exclusion, then takeover after exit or SIGKILL) is proven over real OS processes.

**Ruled out:**
- Landing M3/M4 on the plan's outcome claim: the Chrome row is red 3/3 at stage and green 3/3 at base.
- Treating the M2 Chrome stage red as the sprint's: it is the known first-bar-entry flake, and base failed as often.

**Next:** row 243 **V4 S11l**: M3 start-to-exact-PR Chrome (diagnose the `lost-reply-reconnect` stall first), M4 judge-456 carries, judge-469's four carries.

Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence `design_docs/verification/world-iter469/readings.md`.

## 470 — 2026-12-02 — row 243 V4 sprint 11l LANDED (PR #790, merge `bee1722b`), round 2, outcome A (M1 + M2 + M3), test only (production diff empty): the landed runner-handoff test no longer depends on macOS's `/var` TMPDIR, and judge-469's four survivors die or are proven equivalent (M1, 235); start to the exact PR in Chrome — dropped start reply, Reconnect on the same inert action, a lost PR-create reply reconciled read-only, World evidence of the exact check outcome — after the controller diagnosed S11k's stall as a fresh-HOME headless Chrome that never navigates (M2, 593); judge-456 carries (M3, 716); judge sonnet round 1 FAIL 66 (a second `world.db` writer) → round 2 PASS 88, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11l, the record-469 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN.
- No S11l plan, branch, PR or worktree at pick.
- Design `w-world-address-bar-verbs-v4` quorum artifact present (`mc_quorum_gate2` rc 0; round 2 PROCEED 3/3, 2026-11-18).

**Gate 0:** stamped first.
- `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (18 comments, all the loop's own). The watermark file was absent, so the read was DEGRADED and covered the whole issue.
- Step 6a: 0 crash notices on #752 and #635, and 5 transcript-scan notices on #635 — the same five earlier fires that iterations 451–469 reported.
- `mission-world` inbox: 0 unread. No rotation due.

**Gate 1:** base `84bbd3cb6eee58d1d513d00557c0546b2ea59a8f`. The main checkout carries an attended session's uncommitted work, so it was not touched; state was read from origin. Dev CI on `84bbd3cb` was green.

**Routing evidence:** base=bee1722ba7005a8f8d1f466e5546bdb43c6c1c6e@2026-12-02T06:57:04Z
- **Undegraded fire.** `MISSION_ROUTING_NOTE` empty.
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `recipe` for the planner and executor, so they ran as `codex exec` recipes; the REQUIRED judge ran twice on the Agent tool (`sonnet`, foreground, full reports on disk). **Every required role spawned; none failed to spawn.**
- Token use:

  | Role | Tokens |
  |---|---|
  | controller `claude-opus-5-5` | not reported |
  | planner round 1 `codex:gpt-6.2-sol` | 370,961 |
  | planner round 2 | 242,681 |
  | executor round 1 | 52,206 |
  | executor round 2 | 47,460 |
  | judge round 1, Agent `sonnet` | 133,640 |
  | judge round 2, Agent `sonnet` | 119,076 (48 tool calls, ~25 min) |

  The controller stopped its own first planner launch about 2 minutes in, to add the TMPDIR finding to the brief; its partial output is kept aside.
- Judge independence: **cross-vendor** (Anthropic sonnet against the OpenAI codex author and applier). Metered: **$0.00**.
- Slots: sprint `exec-1` on `sprint/world-iter470-row243-v4s11l`, pristine `base-1`, `judge-1` (detached candidates, rebuilt for round 2), `record-1`.

**Baseline** on pristine `84bbd3cb` (`base-1`, TMPDIR unset):

| Leg | Fails |
|---|---|
| cmd-plain | 12: 11 row-271 real-binary e2e, plus `TestOperatorRunnerProcessHandoff` |
| cmd-race | 1: `TestOperatorRunnerProcessHandoff` |
| daemon-plain | 3: SeTools e2e |
| daemon-race | 4 |
| every other leg | 0 |

**Controller diagnosis before planning (outside the sandbox):**
- **The S11k Chrome stall.** S11k's `lost-reply-reconnect` hung in its FIRST `open("/surface")`. The controller used step timestamps, a request-logging wrapper around `d.Handler()`, and a SIGQUIT goroutine dump of a test binary it started itself. They showed:
  - the server never received a `/surface` request;
  - every connection was idle in `readRequest`;
  - the daemon error log was empty.

  The test set `HOME` to a fresh temp dir BEFORE `startPasskeyBrowser`, and a headless Chrome with an empty HOME never navigates. Swapping only those two lines made the whole test pass, while HOME-first was red 3 of 3. Every passing Chrome test in the repo already starts the browser first.
- **The landed S11k test fails on a default macOS rig.** `TestOperatorRunnerProcessHandoff` checks `filepath.Dir(cfg.Credentials) != cfg.Home`. Under the default TMPDIR (`/var/folders/...`, a symlink to `/private/var`), the child derives the canonical path (`host/store/credentials.go`) while the fixture hands it `/var/...`. The test fails at base with TMPDIR unset and passes with a non-symlinked TMPDIR. CI's Linux `/tmp` hid it.

**Planner round 1** (`codex:gpt-6.2-sol`, sandboxed, rc 0) → plan `483e1101`, outcome A claimed, 681 lines, test only.
- M1: the fixture resolves its root with `EvalSymlinks`, plus three must-die rows and judge-469's four carries.
- M2: S11k's M3 ported with the browser-first fix, plus a HOME-first must-die control.
- M3: judge-456 carries.

**Controller round 1:**
- The round trip matched the stage trees (`diff -r` rc 0, M1–M3).
- M1 focused, outside:
  - `judge-base-repro`: all 4 survivors SURVIVE at base.
  - The named rows KILLED as labelled, and `own-steps-cap` was EQUIVALENT-PROVEN by its double.
  - TMPDIR pair rc 0; cmd race minimum −1.24 s.
- **Instrument defect:** the planner's `callers.sh` and `gates.sh` called `rg`, which exists only as a shell function inside the sandbox. Outside, the census read red (`VIEW_PR_DEFINITIONS` empty) and the gofmt gate passed vacuously on an empty file list. The controller checked both by hand (1 `ViewPR` definition; gofmt clean) and routed the fix to round 2.

**Judge round 1** (Agent `sonnet`): **FAIL 66**.
- **B1:** `lost-reply-reconnect` failed 3 of 3 at the then-`operator_start_finish_chrome_test.go:123` with `store: another process already holds the writer lock` on `world.db`. Round 1 had switched to `finishRouteForLaunch(t, true, …)`, whose retained-history seed opens a second writer after the in-process `daemon.New`. The controller reproduced it outside, 1 of 1.
- **B2:** the M2 Chrome mutants could not be measured while that row was red.
- M1 was LAND-able. M3 carried a ledger discrepancy (`m4-live-double`).

**Planner round 2** → plan `db6b6eba`.
- **B1, preference (a):** the test now seeds the canonical retained outcome BEFORE `daemon.New` takes the writer lock and keeps the `finishWorldEvidence` assertion. Returning to `history=false` was not needed (the judge had measured it failing that assertion).
- **M1** is byte-identical to round 1.
- **`m4-live-double`** is now one direct edit, KILLED at `detached-and-superseded`.
- **Scripts:** `rg` was replaced by grep everywhere, and the gofmt gate now fails loudly on an empty input list.

**Controller round 2:**
- Round trip `diff -r` rc 0 for M1–M3.
- M1 gates GATE_RESULT 0: census 1, and gofmt over 4 real inputs.
- **M2 Chrome, paired:** cmd base 3/3, stage 3/3, witnesses 3/3; daemon 3/3, 3/3. `m2-home-first-must-die`, `m3-exact-pr-link` and `m3-lost-pr-readback` KILLED; `m3-must-live` SURVIVED (its design). No SKIP.
- **M3 Chrome:** 3/3 against 3/3; `j-daemon-outcome-guard` KILLED at `decided-unread`.
- **M2 and M3 focused:** GATE_RESULT 0. The M2 race readings were swamped by load (83 at peak, with the judge and the commit gate overlapping); the M3 cmd race minimum was +1.63 s.
- **M3 whole against the base sets:** GATE_RESULT 0, every leg equal to or inside base. Race totals: cmd 704 s, daemon 471 s, store 67 s, surfacepage 6 s.

**Executor round 2** (`codex:gpt-6.2-sol`): `FINAL_APPLY_RC 0`. The snapshots have 4, 6 and 8 files, the manifests verify, and every file is `cmp`-equal to its stage.

**Commits:** plan `483e1101` → `db6b6eba`; **M1 `755c83dd`** (235), **M2 `7e70ea77`** (593), **M3 `e508b0bd`** (716). Each commit gate ran accept, browser and, at M3, guards.
- The first M3 attempt refused on one guard, `host/broker` `TestPublishApprovalRefusalSetWithALandedPositiveControl`: every subrow read `POST=1` before any dispatch, while a whole-package leg was running. The package is untouched, and the test passes 3/3 alone on the M3 tree and at base. The full gate re-ran green.
- Tree equality: all three commits equal the judge's round-2 candidate trees.
- Closing-keyword scan of every commit message and the PR body: 0 hits.

**Judge round 2** (Agent `sonnet`, at candidates tree-equal to the commits): **PASS 88**, 0 blocking.
- **B1 is fixed and not vacuous.** `lost-reply-reconnect` passed 3/3 at M2 and 3/3 at M3. Skipping `w.record` is KILLED (outcome count), and shifting the receipt entry by one is KILLED at the World-evidence clause; with that clause weakened, the shift survives.
- **B2:** the HOME-first control is KILLED (a 120 s hang in the first navigation).
- **M3 discrepancy:** reproduced as the plan now states.
- **Own mutants:** 12 KILLED. The survivors are three single-layer "same inert action" mutants (defence in depth across the JS draft, the daemon lookup and the store; all layers off is KILLED), `r2-pr-match-sha-ignored`, and two must-live controls.
- **Non-vacuity** holds per milestone, and existing tests were only refactored or strengthened.
- Census 235 (control) and 716; production diff empty; subprocess-site and context-root guards pass.
- Both Chrome tests SKIP cleanly in CI before any seed or `t.Setenv`.
- `-race` adds 1.5 s.

**Gate 3b:** PR #790 CI 3/3 at attempt 1 on head `e508b0bd` (run 46825979404: verify, Go build+test, race), with `origin/dev` unmoved at `84bbd3cb`. #790 was `MERGEABLE CLEAN` and merged `--match-head-commit` → `bee1722b`; merge CI run 46828683897 **3/3 success at attempt 1** → **LANDED**.

**Found:**
- **A fixture's HOME is part of a browser test's environment.** Headless Chrome launched with an empty HOME never navigates, and the only symptom is a driver hang ~120 s later. The ordering is now pinned by a must-die control. The shared driver's inherited-HOME reach is carried to S11m.
- **A planner's sandbox tools are not the controller's.** `rg` exists only as a sandbox shell function on this rig, so the planner's own scripts passed inside and failed — or passed *vacuously* — outside. Gates must fail loudly when their input list is empty.
- **A test can be green in CI and red on every default macOS rig.** The landed S11k handoff test assumed TMPDIR has no symlink; Linux CI's `/tmp` hid it for an iteration.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: a browser walk from Start to the exact PR — through a dropped start reply and a lost PR-create reply — now passes outside CI, along with judge-469's and judge-456's carries.

**Ruled out:**
- Returning M2 to `history=false`: it drops the World-evidence assertion, and the seed-before-daemon order keeps it.
- Attributing the M3 broker guard red to the sprint: the package is untouched, and the test passes alone on the tree and at base.
- Landing on the planner's round-1 outcome claim: its M2 row had never executed until the controller and judge ran it outside.

**Next:** row 243 **V4 S11m**:
- judge-470's and judge-469's remaining carries: `j-numstat-name-field1`, `j-live-connected-only`, `j-lateReply-guard-off`, `j-focus-guard-off`, `j-claim-readiness-any`, `j-liveRunner-nonce-only`;
- the shared Chrome driver's inherited-HOME reach;
- a Chrome-row pin for the PR `HeadRefOid` match;
- a World-evidence oracle independent of the seed.

CI never runs the Chrome rows. Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence: `design_docs/verification/world-iter470/readings.md`.

## 471 — 2026-12-02 — row 243 V4 sprint 11m LANDED (PR #793, merge `ea65c895`), round 1, outcome A (M1 + M2 + M3), test only (production diff empty): judge-470's six survivors die at named rows (M1, 130); the start-to-PR Chrome row checks World evidence against the commit the runner POSTed rather than the test's seed (M2, 153); the shared Chrome test driver no longer reaches the real login keychain and reaps Chrome's process group (M3, 296); judge sonnet PASS 85, 0 blocking [PRODUCT]

**Pick:** row 243 V4 S11m, the record-470 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET.
- **Ledger:** 127 rows, 0 OPEN.
- No S11m plan, branch, PR or worktree at pick; no open PRs from this account; every mission slot clean (iteration 470 completed).
- Design `w-world-address-bar-verbs-v4` quorum artifact present (`mc_quorum_gate2` rc 0; round 2 PROCEED 3/3, 2026-11-18).
- **Premise, first-party:** `j-live-connected-only` (judge-470's exact `app.js` edit) SURVIVED `TestOperatorReviewDetachedLiveness` at base `42dbcaad`, with the unmutated control green; all six survivors' anchors present at the cited lines.

**Gate 0:** stamped first.
- `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives (20 comments, all the loop's own). The watermark file was absent, so the read was DEGRADED and covered the whole issue.
- Step 6a: 0 crash notices on #752 and #635, and 5 transcript-scan notices on #635 — the same five earlier fires that iterations 451–470 reported.
- `mission-world` inbox: 0 unread. No rotation due. Running skill: all 14 skill files byte-identical to `origin/dev` in both the resolved symlink target and the pin copy.

**Gate 1:** base `42dbcaad55d7dcad5ee237a6e427c2b670e7ad44`. The main checkout carries an attended session's uncommitted work (local `dev` 77 behind origin), so it was not touched; state was read from origin. Dev CI on `42dbcaad` green (3 checks).

**Routing evidence:** base=42dbcaad55d7dcad5ee237a6e427c2b670e7ad44@2026-12-02T07:54:57Z
- **Degraded fire.** `MISSION_ROUTING_NOTE`: planner and executor codex lane `gpt-6.2-sol` unusable (probe rc 75 — over daily ration); `MISSION_OVER_RATION=codex google`.
- Resolver output, followed verbatim: planner `agent-tool opus fail-closed:env-pin` (`derive-planner-lane.sh` agreed); executor `recipe claude:claude-haiku-5-5 declared:provider-pin` (probe through `mission_scoped_run.sh claude-role -- claude-sub`, rc 0); evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc).
- The standing request asked for every role through the Agent tool "exactly as the routing table specifies". The table returned `agent-tool` for the planner and evaluator, so they ran on the Agent tool (both foreground, full reports on disk); the executor's `recipe` ran as a subscription-only `claude -p` under the scoped wrapper. **Every required role spawned; none failed to spawn.**
- Token use:

  | Role | Tokens |
  |---|---|
  | controller `claude-opus-5-5` | not reported |
  | planner, Agent `opus` | 357,396 (185 tool calls, ~63 min) |
  | executor `claude:claude-haiku-5-5` | ≈65,707 (input 4, cache-create 18,021, cache-read 45,812, output 1,870) |
  | judge, Agent `sonnet` | 95,340 (33 tool calls, ~17 min) |

- Judge independence: **same vendor, different model** (Anthropic sonnet against the Anthropic opus author and haiku applier) — weaker than the usual cross-vendor pairing, forced by the codex ration; the judge was told so and asked to be more adversarial. Metered: **$0.00** (the executor's CLI printed a notional `total_cost_usd` 0.005; it ran on the subscription via `claude-sub`).
- Slots: sprint `exec-1` on `sprint/world-iter471-row243-v4s11m`, pristine `base-1`, `judge-1` (detached at M3), `record-1`.

**Baseline** on pristine `42dbcaad` (`base-1`, isolated AILANG state, TMPDIR unset):

| Leg | Fails |
|---|---|
| cmd-plain | 11 (the row-271 real-binary e2e) |
| cmd-race | 0 (853 s) |
| daemon-plain / daemon-race | 4 / 4 (`TestSeTools*`) |
| every other leg | 0 |

`TestOperatorRunnerProcessHandoff` now passes on a default macOS TMPDIR (S11l's fix holds).

**Planner** (Agent `opus`, not sandboxed this fire, so it ran every row itself including Chrome) → plan `d46a15bf`, outcome A claimed, 1,842 lines, test only.
- Reproduced all six judge-470 survivors SURVIVING at base on the judge's named tests before writing rows.
- **False premises found in the controller's brief:** (1) the PR `HeadRefOid` clause (`episode_finish_dispatch.go:183`) did not need a new row — it is already killed at base by `TestFinishProductionGHIdentity/wrong-oid` and `TestOperatorFinishRouteWorker/pr/mismatch`, through the production `ViewPR` path; (2) `j-claim-readiness-any` was already killed at base by `host/store` `TestOperatorClaimBeforeExpiry/readiness` (judge-470 only ran the cmd test); (3) `TestProductionContextRoots` lives in `host/store`, so a cmd selector naming it matches nothing; (4) the `host/daemon` Chrome tests do not use the shared driver.
- **M3 finding (measured):** without `--use-mock-keychain`, headless Chrome's storage depends on the login keychain under HOME — an empty HOME stalls 120 s (iteration 470's "fresh HOME never navigates" explained), and with the inherited HOME every Chrome test reached the real login keychain. A forced budget expiry left Chrome helpers writing into the profile while `t.TempDir` cleanup ran.

**Executor** (`claude:claude-haiku-5-5`): ran the plan's `bash apply` fence once: `FINAL_APPLY_RC 0`, nine markers. Snapshots of 4, 6 and 9 files; every manifest verifies; the applied tree is `cmp`-equal to the planner's M3 stage.

**Commits:** plan `d46a15bf`; **M1 `9734511a`** (130), **M2 `b4d05008`** (153), **M3 `94ee3fa9`** (296). Each commit gate ran the plan's fast, Chrome and stem legs (stem fail sets equal to base); M3's also ran the whole-package guards (surfacepage, store, lawratchet, verifygate, broker subprocess census, cmd roots — every verdict SAME as base) and re-ran all 28 named mutants (`NAMED_MUTANTS_MATCH`). Production diff: one test-data file, `cmd/ailang-worldd/testdata/passkey_cdp.mjs`. Closing-keyword scan of the commit messages and PR body: 0 hits.

**Controller whole legs** on an independent export `cmp`-equal to M3: cmd-plain 11 fails (= base), cmd-race 0 (690 s), store-race 0, surfacepage-race 0 — no new red in any leg.

**Judge** (Agent `sonnet`, own slot at `94ee3fa9`): **PASS 85**, 0 blocking (Correctness 27, Tests 24, Security 17, Standards 8, Scope 9).
- All six survivors SURVIVE at base and die at the new named rows by the mutated predicate; agreed `j-claim-readiness-any` was already dead at base, and its own `readiness <> 'none'` mutant shows the new row adds a real kill.
- HeadRefOid removal killed by both existing rows; `own-outcome-run2` dies at the new oracle (`operator_start_finish_chrome_test.go:184`) and survives at base; `TestOperatorStartToPRInChrome` passed twice with Chrome.
- M3: confinement test passed twice; other Chrome walkthroughs pass at base and M3 with similar timings; pgid kill guarded by `pid > 0` and a 5 s drain bound; skips cleanly without Chrome and fails with `WORLD_REQUIRE_PASSKEY_BROWSER=1`; `GOOS=linux go vet` clean.
- **Non-blocking:** (1) the private HOME is not observable — removing it survives (Chrome writes nothing under HOME with the mock keychain), so the test witnesses the keychain, not the HOME; (2) a single-pid kill or no drain also survives, so "helpers keep writing during cleanup" is not pinned; (3) the M2 oracle omits `StdoutOk`, `CompileOk`, the stdout/stderr heads and `GraderVersion`; (4) `third-field-is-path` dies by its control line rather than the varied deletions field (still non-vacuous); (5) same-nonce-other-generation is reachable through the store API; whether the production runner reuses a nonce is unmeasured.
- Ledger: 55 rows in `$HOME/.ailang/state/world-iter471/judge/mutants.ledger`, every edit asserted applied and compiled; non-vacuity shown per milestone; race +0.1 to +1.4 s.

**Gate 3b:** PR #793 CI 3/3 at attempt 1 on head `94ee3fa9` (run 46851306495), with `origin/dev` unmoved at `42dbcaad`. #793 was `MERGEABLE CLEAN` and merged `--match-head-commit` → `ea65c895`; merge CI run 46854293636 red at attempt 1 on an untouched-package flake (`host/broker` `TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot`: `lstat …/.git/objects/maintenance.lock` vanished mid-snapshot; zero `host/broker` diff, the same tree green on the PR head, 3/3 green alone at base locally), **3/3 success at attempt 2** after `rerun --failed` → **LANDED**.

**Found:**
- **Headless Chrome reads the login keychain under HOME.** That is why an empty HOME stalled the browser for 120 s (iteration 470's diagnosis was right about the order and now has a mechanism), and it means the shared driver used to reach the real keychain. `--use-mock-keychain` removes the dependency.
- **A judge's "survived" can be a single-test reading.** `j-claim-readiness-any` survived judge-470's cmd test but was already dead in `host/store`; enumerating every test in the touched package before writing a row saved one.
- **A git fixture can race git's own auto-maintenance.** Merge CI attempt 1 went red in untouched `host/broker`: the snapshot walk `lstat`ed `.git/objects/maintenance.lock` after git removed it. First recorded instance; the fixture does not pass `-c maintenance.auto=false -c gc.auto=0`. Carried, not fixed here.
- **An unsandboxed planner removes the outside-leg round trip.** With the codex planner over ration, the Agent `opus` planner ran every Chrome row itself, and the controller's commit gates and whole legs agreed with its readings first time.

**Progress:** 1.0 clauses 1–7 MET; goal unmoved. On `dev`: the judges' S11 carries are closed, and the browser tests no longer touch the operator's login keychain.

**Ruled out:**
- A new HeadRefOid row: two existing non-Chrome rows already kill the clause through the production path (planner and judge both measured).
- Attributing the merge-CI broker red to the sprint: `host/broker` has no diff in the merge, the identical broker tree passed on the PR head, and the test passes 3/3 alone at base.
- Equivalence for `j-liveRunner-nonce-only`: same nonce with a new generation is reachable via `PutOperatorHeartbeat` (`host/store/operator_runner.go:51–59`), so a killing row was written instead.

**Next:** row 243 **V4 S12** — the confined herdr hand-off (V4 design §E4; D-WORLD-119 = A, attended 2026-11-24), carrying judge-471's test-strength findings (an observable for Chrome's HOME/keychain footprint or drop that claim; group-vs-pid kill; the M2 oracle's missing fields) and `host/daemon` `startWorkbenchChrome`'s real-keychain reach. CI never runs the Chrome rows. Also carried: disable git auto-maintenance in the `host/broker` exec-long git fixture (merge-CI flake, instance 1). Row 274 follows row 243 V4 (D-WORLD-130 = A). Evidence: `design_docs/verification/world-iter471/readings.md`.

## 473 — 2026-12-02 — row 243 V4 sprint 12 LANDED (PR #795, merge `365d5a63`), round 2, outcome A (M1 + M2 + M3 + round-2 fix): the confined herdr hand-off — a fixed herdr adapter with named fail-closed blockers, a durable hand-off reservation before any ticket or `pane run`, a single-use 0600 ticket and no `HERDR_*` to the agent (M1); one read-back after `pane run`, exact-receipt adoption and never a second dispatch, a required controlling TTY (M2); judge-471 carries (M3, test only); resumed from iteration 472, which died mid-plan on a rig reboot; judge sonnet r1 FAIL 58 → r2 PASS 83, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET — goal unmoved; row 243 V4's planned sprint split (S1–S12) is now complete, carries go to S13.

**Iteration 472 (orphan, credited here).** Fire `world-1796212438-60905` started 12:54, sent its CLAIM for row 243 V4 S12, measured the E4 herdr contract on a synthetic server (`~/.ailang/state/world-iter472/e4-readings.md`: `pane run` replies empty on success; a restarted server reuses the pane id with a new terminal id and no metadata), baselined base `99f843a0`, and ran a codex planner that wrote a 237 KB plan with compiled patches and rehearsals. The rig rebooted at about 14:02 while the planner was in its final store-gate check. No commit, branch or record; the plan sat uncommitted in slot `plan-1`. It also disclosed one incident of its own: a bare `herdr workspace create` against the live server created a workspace in Mark's session, closed within a minute.

**Pick:** row 243 V4 S12, the record-471 Next, carried on as the resume of 472.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 127 rows, 0 OPEN.
- Orphan traces: the 472 CLAIM message, `~/.ailang/state/world-iter472/` (planner log to 13:58, scratch, stage trees), the uncommitted plan in `plan-1`. No open PR, no branch.

**Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (23 comments, all the loop's own; watermark file absent, so the read was DEGRADED and covered the whole issue). Step 6a: 0 crash notices on #752 and #635 (none for 472 either; inferred, not measured: the reboot ended its driver before it could post one, and the pre-reboot driver log in `/tmp` is gone); 5 transcript-scan notices on #635, the same five earlier fires that iterations 451–471 reported. Running skill: all 14 files byte-identical to `origin/dev` in both the resolved symlink target and the pin copy (28 compared).

**Gate 1:** base `99f843a02b476e54cec5b89469ef426928dd92df`. The main checkout carries an attended session's uncommitted work (local `dev` 84 behind origin), so it was not touched; state was read from origin. Dev CI on `99f843a0` green (3 checks).

**Routing evidence:** base=99f843a02b476e54cec5b89469ef426928dd92df@2026-12-02T13:16:43Z
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (`derive-planner-lane.sh` agreed); executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc). Codex probe rc 0 (from the slot; a probe from `/tmp` failed rc 1 "not inside a trusted directory" — the cwd, not the lane).
- The standing request asked for every role "exactly as the routing table specifies": the planner and executor ran on the codex recipe the table names, the evaluator on the Agent tool (both rounds). **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.2-sol` iteration 472 (tok: not reported, killed) + 473 resume 101,267 · executor `codex:gpt-6.2-sol` r1 48,660 (mechanical apply) + r2 152,775 (the fixes) · evaluator Agent `sonnet` r1 129,716 (47 tool calls, ~11 min) + r2 77,021 (27 tool calls, ~8 min). Metered $0.00.
- Judge independence: cross-vendor (Anthropic sonnet against OpenAI codex authors).

**Inner loop.**
1. Planner resume (bounded 45 min, used 4): re-ran the M3 store gate (rc 0) and the nine unfinished named-mutant compile checks (rc 0); `PLAN_STATUS: FINAL`, plan sha256 `e73d5af5`.
2. Controller outside legs on the stage trees: M1/M2/M3 focused green except one stem red, `TestEpisodeFinishCredentialsMismatch` — **red at base too** under the plan's `PLAN_STICKY_TMP=1` harness (TMPDIR under the `$STATE/p` symlink; the test compares a symlinked and a resolved path), green on base and M1 without it. Instrument, not regression. The plan's Chrome leg failed in 1 s: `PLAN_PRIVATE_HOME=1` hid the go1.26.6 toolchain (`GOPROXY=off`); re-run with `GOMODCACHE`/`GOPATH` pinned to the real ones — `host/daemon` stage clean where base fails 3 Chrome tests; `cmd/ailang-worldd` one different extra red per stage reading under load, each green 2/2 alone later.
3. Executor r1 (codex, mechanical): `FINAL_APPLY_RC 0`, every APPLY/ACCEPT/SNAPSHOT marker; snapshots `cmp`-equal to `st-M1..M3` (29/31/38 files), manifests verified.
4. Commits: **my first per-commit gates were vacuous** — the awk marker `"````bash commit-$M"` inside double quotes is a bash command substitution, so the extracted gate was 0 bytes and `/bin/bash` on it returned 0. Caught from the empty logs; re-run with the marker in a variable and a ≥20-line assertion (acceptance `ACCEPT_OK` at each commit, 14/15/20 PASS lines).
5. Judge round 1: **FAIL 58**. B1 `cmd/ailang-worldd/testdata/herdr-e4/missing.out` never committed (`.gitignore` `*.out`; my byte-identity check compared the disk, not git). B2 M1 always published `_herdr`, breaking `TestOperatorLaunchWorker/catalogue/{Agent,RemoteCredentials}` (`assertUnpublished`) — both reproduced first-party (B2 green at base, red at `st-M1`/`st-M3`; the plan's stem selectors never ran that test). Non-blocking: 23 survivors, chiefly the ticket-open checks and the adoption tuple.
6. Round 2: commits rebuilt with every snapshot file force-added and a blob-level check (`git show HEAD:<f>` vs snapshot); codex executor r2 fixed B2 (`_herdr` only alongside a published preset; an absent key already reads as the `executable` block) and added rows killing J04/J05/J06/J34 (worker ticket), J12/J13/J14/J18 (adoption tuple), J25, J26, J32; J03/J07 argued equivalent, J08 needs another uid.
7. Judge round 2: **PASS 83, 0 blocking.** B1/B2 closed (clean `git archive` exports of `cbd55b74` and `5f7760a2`); every claimed kill re-applied and died on the named check; J03/J07 equivalence measured; non-vacuity shown. Gaps carried: K1 (absent `_herdr` read as ready) and K3 (preset published without `_herdr`) survive — both fail safe; J25b (missing destination) untested; the post-dispatch observation is a single read (design E4 says "exactly once"). Intermediate commits M1–M3 carry the B2 red; they landed together with `cbd55b74`.
8. Round-2 tree outside: new rows and `TestOperatorLaunchWorker` green; focused, whole cmd/daemon plain+race equal base apart from the sticky-TMPDIR instrument red; guards OK (lawratchet, operator-laws, roots, broker-subprocess, semantic check/test, census, verifygate, broker); race leg rc 0; three Chrome rows 2/2 alone.
9. Attended merges #796, #797 (row 274 M2) and #798 (row 274 M3) landed on `dev` during the sprint, #797 touching `cmd/ailang-worldd/main.go` and `host/surfacepage/app/app.js` as the sprint did. A trial merge onto `0e001301` in the `check` slot was conflict-free: build, vet (incl. `GOOS=linux`), `verify_ail.sh` green; `host/surfacepage` 114/114 (dev 113/113); herdr rows 53 pass; whole `cmd/ailang-worldd` = exactly the 11 row-271 reds. #798 had no file overlap.

**CI:** PR #795 at `fa23f238` red (B1/B2, as judged). At `cbd55b74` the race job went red on `host/surfacefollow` `TestBackoff` ("timed out waiting for test synchronization") — zero diff in that package, 3/3 green locally under `-race`, instance 1 of a new flake — and 3/3 green at attempt 2 (run 46897754515). Merged `--match-head-commit` → `365d5a63` on top of `7a5f7efe`; merge CI **3/3 success at attempt 1** (run 46908486714: verify, Go build+test, race) → **LANDED**.

**Ruled out:** the `TestEpisodeFinishCredentialsMismatch` red as a regression (red at base under the same harness); the cmd Chrome extra reds as regressions (each green alone, base had its own); `TestBackoff` as sprint-caused (untouched package).

**Frictions (for the retro):** (1) a backtick fence marker in a double-quoted bash string silently emptied a gate — the commit gate needs a non-empty assertion, which iteration 471's template lacked; (2) "byte-identical to the snapshot" was checked on disk, not in git, and `.gitignore` hid a fixture — Gate 4 already carries this rule ("`git add` silently skips an ignored path"), aimed at banked evidence; it applies equally to a sprint commit, which is where it bit; (3) the plan's stem selectors missed an existing guard test in the same package as the production change, which only a whole-package leg or the judge would catch — run the whole leg before the judge, not after.

**Next:** row 243 V4 **S13** — the judges' carries: an absent `_herdr` key blocks (K1), a published preset carries `_herdr` (K3), the missing-destination admission row (J25b), the ticket uid check in an unprivileged-testable helper (J08), a synthetic real herdr 0.9.3 run of the full hand-off, and re-measuring real Chrome with HOME relocated in `startWorkbenchChrome`. Row 274 is being worked attended (#797, #798).

## 474 — 2026-12-02 — row 243 V4 sprint 13 LANDED (PR #802, merge `85b5fa6f`), round 1, outcome A (M1 + M2): the judge-473 carries — an absent `_herdr` key reads as blocked, a published preset carries `_herdr`, the missing-destination admission row, the ticket stat check in a testable helper (M1); "pending confirmation" for an accepted `pane run` still reserved after its one read-back, a live private herdr 0.9.3 hand-off row, and Chrome test drivers that set `CFFIXED_USER_HOME` (M2); planner three rounds on controller measurements; judge sonnet PASS 84, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET — goal unmoved; row 243 V4 S13 closes judge-473's K1/K3/K3b/J25b/J08 carries and turns "UNMEASURED against a real herdr" into a measured, env-gated row.

**Pick:** row 243 V4 S13, the record-473 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 127 rows, 0 OPEN.
- Orphan traces: none (no unrecorded claim, branch or PR from an earlier fire). Open PR #801 belongs to the attended session; not touched. CLAIM sent to controlplane before planning.

**Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent. #752: 0 allowlisted directives (26 comments, all the loop's own; watermark file absent, so the read was DEGRADED and covered the whole issue). Step 6a: 0 crash notices on #752 and #635; 5 transcript-scan notices on #635, the same five earlier fires that iterations 451–473 reported. Running skill: 14 files compared in both the resolved symlink target and the pin, no drift. Inbox: a controlplane notice that the mission Go build cache is 98 GB (notice at 40 GB).

**Gate 1:** base `0026a22dd560efd8e074fc49906156623678d537`. Local `dev` 2 behind origin; state read from origin. Dev CI on `0026a22d` green (3 checks).

**Routing evidence:** base=85b5fa6f89518ba7bb296dc9640de8f72bda44e2@2026-12-02T19:56:26Z
- Resolver output, followed verbatim: planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`; executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer (no new doc). Codex quota 4.0% used of 10.2% allowed.
- The standing request asked for every role "exactly as the routing table specifies": the planner and executor ran on the codex recipe the table names (the Agent tool is not a path for a recipe role), the evaluator on the Agent tool. **Every required role spawned; none failed to spawn.**
- Token use: controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.2-sol` r1 353,625 + r2 151,790 + r3 151,285 · executor `codex:gpt-6.2-sol` 61,189 (mechanical apply) · evaluator Agent `sonnet` 109,228 (37 tool calls, ~14 min). Metered $0.00.
- Judge independence: cross-vendor (Anthropic sonnet against OpenAI codex authors).

**Inner loop.**
1. Planner r1 (`PLAN_STATUS: FINAL`): two milestones, ~658 LOC, nothing cut; per-milestone stage trees, focused gates, named mutants, an env-gated live herdr row behind a guard script (verb allowlist, `env -i`, private HOME, session `s13`), and a Chrome leg.
2. Controller outside legs. **Chrome r1 "census incomplete":** the plan's `ps -Eww` HOME census cannot read Chrome's environment on macOS (control: my own shell's HOME is visible) — instrument. The leak it aimed at is real: an A/B run showed Chrome writes `~/Library` Crashpad `settings.dat` and RLZ files under `CFFIXED_USER_HOME`, falling back to the real home, and ignores `HOME`. Sent as planner r2: `startWorkbenchChrome` strips any inherited `CFFIXED_USER_HOME` and sets it to the private home (fake-child row asserts it); the same in the passkey page driver and `testdata/passkey_cdp.mjs`. Chrome leg r2 PASS 7: base leaked 3/3, stage 0/3, no survivors.
3. **Live herdr r2 flake:** "local socket name length exceeds sun_path". herdr also creates `herdr-client.sock`; with `os.MkdirTemp`'s 8/9/10-digit suffix the path is 103/104/105 characters, so r1's pass was luck. Planner r3: a short `/private/tmp` root and a guard on both socket lengths (`TestOperatorHerdrLiveSocketLength`). Live row then 3/3 PASS and `HERDR-ADOPT` KILLED. The real herdr server was untouched: 14 workspaces before and after, no `s13`/`w474h`/`iter474` string in its log.
4. Executor (codex, mechanical): `FINAL_APPLY_RC 0`; FAST M1 PASS 10, FAST M2 PASS 18; snapshots = stage trees (5 and 16 files); every committed blob = its snapshot (`git show HEAD:<f>`, iteration 473's rule).
5. Whole legs: cmd plain+race base vs M1 and base vs M2 identical fail sets (the 11 row-271 reds under the se-tools role), 0 new; daemon plain+race M2 = base (3 base reds), 0 new; surface and window rows 0 red; a pristine baseline without the se-tools role: store, daemon, cmd all green. `host/daemon` `TestSeToolsRunBenchmarkTasksEndToEnd` red once at M1 (stray loopback `GET` under concurrent legs) — 3/3 green alone at stage and at base. `host/verifygate` `TestMissionConfigDefaultFlowIntegration/valid_ledger` red at BASE only (10 s fixture timeout under load), so that leg stopped before the repo suite; CI's full suite and the judge's guards cover it.
6. Judge: **PASS 84, 0 blocking.** K1 (store + surface), K3, K3b, J25b and J08 each re-applied and killed on the intended assertion; the helper refactor is behaviour-identical (same clauses, order, error class); the pending path is reachable only with an accepted run and a `reserved` phase, with exactly one `pane run` and one snapshot on every path; the live row passed twice with three non-vacuity mutants (wrong verb, wrong ticket, wrong pane) all killed; 22 diff-anchored mutants, 20 killed. I reproduced the K3 kill first-party (`operator_catalogue_test.go:39`). Non-blocking carries: N1 the stat row covers only the uid clause (Size and IsRegular survive; Size also at base); N2 `scripts/marketing_capture.py` still launches real Chrome with the inherited HOME and `CFFIXED_USER_HOME` (confirmed first-party; the script keeps HOME on purpose); N3 "pending" is one read, so a worker that failed its ticket check also reads "pending" (launch-status still says "uncertain"); N4 two equivalent mutants (NoSpawn after reserved, the observed-phase check) with no row.

**CI:** PR #802 opened during a declared GitHub Actions major outage (incident from 18:48Z; no run for ~18 min). Attempt 1 (run 46948225126) race job red on `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/cleanup` at 125 s — zero diff in that package, the row-247/258 fixed-context flake class, green locally under `-race` at stage and base in ~28 s; attempt 2 3/3 green. Merged `--match-head-commit` → `85b5fa6f` on top of `0026a22d`; merge CI **3/3 success at attempt 1** (run 46957646922: verify, Go build+test, race) → **LANDED**.

**Ruled out:** the setools e2e red and the verifygate base red as regressions (load; green alone / red at base); the marketingcheck red as sprint-caused (untouched package); the `ps -E` census as a valid instrument on macOS.

**Frictions (for the retro):** (1) the controller shell is zsh and bit twice in one fire — an unquoted `$m` did not word-split, and `read -r st path` overwrote `PATH` through zsh's tied `path` array; the memory note covers the first, not the second; (2) a live test whose path length depends on `MkdirTemp`'s random suffix passed by luck in r1 — any unix-socket path under a temp root needs a length assertion on every socket the server creates, not just its own; (3) a planned instrument (`ps -E` on another process) cannot work on macOS — a control row would have shown it before the leg; (4) the Actions outage delayed CI ~18 min; (5) concurrent whole legs produced two load reds that needed solo reruns.

**Next:** row 243 V4 **S14** — judge-474's carries: the ticket-stat row extended to Size/IsRegular/Perm/Nlink (N1); a ruling or a confined launch for `scripts/marketing_capture.py`'s inherited HOME/`CFFIXED_USER_HOME` (N2); rows for reserved-with-NoSpawn and an unknown phase (N4), and optionally a bounded poll before "pending" (N3). The live attended herdr run under D-WORLD-119 = A stays Mark's; row 274 stays with the attended session.

## 475 — 2026-12-03 — row 243 V4 sprint 14 LANDED (PR #804, merge `34bcddfa`), round 1, outcome A (M1 + M2): the judge-474 carries — a row per clause of the herdr ticket stat check and a fail-closed launch classifier whose NoSpawn and unknown-phase branches now have rows (M1); marketing shots give real Chrome a private `CFFIXED_USER_HOME` (M2); N3 cut; judge sonnet PASS 88, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET — goal unmoved. Row 243 V4 S14 closes three of judge-474's four carries: N1 and N4, which were test-strength gaps, and N2, the last real-Chrome launch that still reached the real `~/Library`. N3 is cut by design.

**Pick:** row 243 V4 S14, the record-474 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 127 rows, 0 OPEN.
- Orphan traces: none. Slot plan-1 held the already-committed S13 plan files as untracked residue, salvaged by the slot reset. Open PR #801 belongs to the attended session and was not touched.
- I sent a CLAIM to controlplane before planning.
- The quorum reader returned REVIEWED for `w-world-address-bar-verbs` (`w-world-address-bar-verbs-2026-11-16T09-53-06Z.json`).

**Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives in 27 comments, all the loop's own. The watermark file is absent, so the read was DEGRADED and covered the whole issue.
- Step 6a: 0 crash notices on #752 and #635. 5 transcript-scan notices on #635, the same five earlier fires iterations 451–474 reported.
- Running skill: SKILL.md and all `resources/*.md` were compared in the resolved symlink target and in the pin. No drift.
- Inbox: nothing addressed to this mission.

**Gate 1:** base `4a2c8d13f1d4cdd799d579a2549baa32238fc9e8`. Local `dev` is 2 behind origin, so I read state from origin. Dev CI on `4a2c8d13` green (3 checks).

**Routing evidence:** base=4a2c8d13f1d4cdd799d579a2549baa32238fc9e8@2026-12-02T21:10:22Z
- Resolver output, followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`
  - evaluator `agent-tool sonnet declared:alias-pin`
  - no designer (no new doc)
- Codex probe rc=0. `MISSION_OVER_RATION=google`, which none of these roles use.
- The standing request asked for every role "exactly as the routing table specifies". The planner and executor ran on the codex recipe the table names (the Agent tool is not a path for a recipe role); the evaluator ran on the Agent tool. **Every required role spawned; none failed to spawn.**
- Token use:
  - controller `claude-opus-5-5`: not reported
  - planner `codex:gpt-6.2-sol`: 336,288, one round
  - executor `codex:gpt-6.2-sol`: attempt 1 35,109, attempt 2 47,914, both mechanical
  - evaluator Agent `sonnet`: 61,528, 18 tool calls, ~14 min
- Metered $0.00. Judge independence: cross-vendor (Anthropic sonnet against OpenAI codex authors).

**Inner loop.**
1. **Planner** (`PLAN_STATUS: FINAL`, one round). Two milestones, 162 changed lines; N3 cut. Per-milestone compiled patches; a mutation matrix with 8 ticket rows × 6 edits (40 off-target cells pass); paired base/stage outside legs; a real-Chrome A/B harness with synthetic `HOME` and `CFFIXED_USER_HOME` roots under `/private/tmp`. I audited the harness for writes outside the worktree before running it: it never touches the real `~/Library` or herdr.
2. **Premise, reproduced first-party.** At base, dropping `st.Size() == 32` from `validOperatorHerdrTicketStat` leaves every `TestOperatorHerdr*` row green. The base tree was restored and its status is empty.
3. **Executor.**
   - Attempt 1 stopped at the plan's `expected detached base` check (rc=2, nothing applied), because the controller had acquired the exec slot on a branch. That was the correct stop.
   - After detaching, attempt 2 reached `FINAL_APPLY_RC 0`: FAST M1 PASS 17, FAST M2 PASS 18. Both snapshot manifests verified, and the executor tree is `cmp`-equal to the planner stage trees.
   - The commits were built from the snapshots, the pre-commit fences ran (`COMMIT M1 PASS count=17`, `COMMIT M2 PASS count=18`), and every committed blob equals its snapshot.
4. **Outside legs, paired against base.**
   - Family M1 PASS (4 packages) and family M2 PASS (5 packages), 0 new.
   - Whole `cmd/ailang-worldd` plain and race at M1 and M2: 25 = 25, 0 new. These are the row-271 se-tools reds.
   - Whole `scripts/marketingcheck` plain and race: green both ways.
   - Guards M1 PASS. Guards M2 re-run solo: PASS, 0/0.
   - Real-Chrome A/B PASS 6/6. Every base arm leaked Crashpad/RLZ into the inherited synthetic `~/Library`; every stage arm kept them inside its profile; all six navigated to a nonce URL and rendered the expected raster. The real `~/Library` Crashpad `settings.dat` kept its 18:50 mtime.
   - Whole-repo plain pair: 1 = 1, 0 new.
5. **Gate-instrument aborts.** Three times the planner's `gates.py` aborted on an unexpected BASE red with `new=[]`:
   - `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` under `-race` at base only. That file is untouched and the stage was green.
   - verifygate `TestMissionConfigDefaultFlowIntegration` at base while the judge ran. It was 0/0 solo.
   - `host/pins` `TestReleaseLiteralsExplainedByManifest` at base and stage. `git ls-files` exits 128 in a `git archive` export (`scan_test.go:256`), so this is an instrument red.

   I read every `PAIRED … new_red=0` line myself and re-ran the skipped legs separately. The repo-wide race half was not re-run locally; CI's race job covers it.
6. **Judge: PASS 88, 0 blocking.**
   - Each of the five ticket clauses dies on its intended assertion (`operator_herdr_guards_test.go:346`). The fixtures hold under umask 000/022/077.
   - The classifier is a verbatim move.
   - The two mutants judge-474 called equivalent now die: NoSpawn after reserved dies on `reserved-no-spawn`; dropping the phase check dies on `unknown-phase`.
   - The fake-Chrome row dies for no override, for an overridden HOME, and for no forwarded env.
   - `1c617fb0` passes alone. The guards, vet, `verify_ail.sh` and marketingcheck are green.
   - I reproduced the Nlink kill first-party: only `hard-link` fails, at `:346`.
   - Non-blocking carries:
     - `chrome-version` launches Chrome without the override (confirmed, `marketing_capture.py:205`)
     - survivor: `classifyOperatorHerdrLaunch(launch, nil)` at the call site
     - survivor: dropping `.resolve()` on the profile
     - the plan cites E4 for wording that is §4.4's

**CI:** PR #804 3/3 green at attempt 1 on `f3d22bc7`. Merged `--match-head-commit` → `34bcddfa`. Merge CI **3/3 success at attempt 1** (run 46999197407: verify, Go build+test, race) → **LANDED**.

**Ruled out:**
- The three base-only or shared reds as regressions: they are absent from the stage, untouched by the diff, or an instrument artifact of the export trees.
- Executor attempt 1 as a plan defect: it was a controller slot-acquire error.

**Frictions (for the retro):**
1. The controller acquired the exec slot with a BRANCH, but the plan's apply contract requires a detached HEAD. This cost one executor run (35k tokens). Iteration 474 worked because its executor slot was detached. The fix is to acquire detached and create the branch at commit time, which is what iteration 474's `build_commits.sh` did.
2. The planner's paired gate aborts on any unreviewed BASE red even when `new=[]`, so one base flake skipped the rest of a chain three times. Each skipped leg had to be re-run by hand. A base-only red should be recorded and the chain should go on.
3. The planner's base/stage trees are `git archive` exports, so `host/pins` cannot run `git ls-files` there. That red is identical on both arms and says nothing about the change.

**Next:** row 243 V4 **S15**, judge-475's carries:
- the `chrome-version` launch
- a call-site row for the read-error plumbing
- the `.resolve()` survivor
- the E4 citation

The live attended herdr run under D-WORLD-119 = A stays Mark's; row 274 stays with the attended session.

## 476 — 2026-12-03 — row 243 V4 sprint 15 LANDED (PR #806, merge `46ddcf38`), round 1, outcome A (M1): the judge-475 carries and the last carry sprint for row 243 V4 — `chrome-version` gives Chrome a private `CFFIXED_USER_HOME` (real Chrome measured writing nothing even at base, so this is uniformity, not a leak fix), a real store read-conflict row kills `classifyOperatorHerdrLaunch(launch, nil)`, a symlinked-TMPDIR row kills the dropped `.resolve()`, and the S14 plan cites design §4.4/S12 for the single observation; judge sonnet PASS 90, 0 blocking; files row 289 (the verifygate default-flow fixture timeout flake) [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET — goal unmoved. Row 243 V4 S15 closes all four of judge-475's carries. The design's §8 sprint split (S1–S12) landed at iteration 473; S13–S15 were judge carries. From here judge-476's non-blocking notes are logged in this entry, not sprinted (D-WORLD-109 (2)), so row 243's loop scope is done. Mark's attended live herdr run and no-terminal exit episode stay his.

**Pick:** row 243 V4 S15, the record-475 Next.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 127 rows, 0 OPEN (`mission_decisions.sh --check` valid).
- I weighed stopping row 243 here: V4 §8's split ended at S12, and S13–S15 are chains of non-blocking judge notes, which is the tail D-WORLD-109 (2) was ruled to stop. I took S15 because the record named it and it is inside row 243's granted scope, and told the planner it is the last carry sprint.
- Orphan traces: none. Slot plan-1 held S14's already-committed plan files (salvaged by the reset). Open PR #801 belongs to the attended session and was not touched.
- I sent a CLAIM to controlplane before planning. The quorum reader returned REVIEWED for `w-world-address-bar-verbs` (the v4 artifacts of 2026-11-18).

**Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives in 28 comments, all the loop's own. The watermark file is absent, so the read was DEGRADED and covered the whole issue.
- Step 6a: 0 crash notices on #752 and #635. 5 transcript-scan notices on #635, the same five earlier fires iterations 451–475 reported.
- Running skill: SKILL.md and all 13 `resources/*.md` compared byte-identical to origin in the resolved symlink target and in the pin.
- Inbox: nothing addressed to this mission.

**Gate 1:** base `40937a5d6643bc20a99640ab4c654032020d867f`. Local `dev` is 14 behind origin, so I read state from origin. Dev CI on `40937a5d` green (3 checks).

**Routing evidence:** base=40937a5d6643bc20a99640ab4c654032020d867f@2026-12-03T01:09:41Z
- Resolver output, followed verbatim:
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`
  - evaluator `agent-tool sonnet declared:alias-pin`
  - no designer (no new doc)
- Codex probe rc=0. `MISSION_OVER_RATION=google`, which none of these roles use.
- The standing request asked for every role "exactly as the routing table specifies". The planner and executor ran on the codex recipe the table names (the Agent tool is not a path for a recipe role); the evaluator ran on the Agent tool. **Every required role spawned; none failed to spawn.**
- Token use:
  - controller `claude-opus-5-5`: not reported
  - planner `codex:gpt-6.2-sol`: 204,804, one round
  - executor `codex:gpt-6.2-sol`: 55,791, mechanical, attempt 1
  - evaluator Agent `sonnet`: 46,748, 10 tool calls, ~4 min
- Metered $0.00. Judge independence: cross-vendor (Anthropic sonnet against OpenAI codex authors).

**Inner loop.**
1. **Planner** (`PLAN_STATUS: FINAL`, one round, ~25 min). One milestone, 59 changed lines in four files, a 204-line plan (S14's was 2,019 lines, which judge-475 marked down). Its paired gate now records base-only and shared reds and carries on, as the directive asked after S14's three aborts. Five named mutants were killed in rehearsal.
2. **Premise, first-party.** At base `chrome_version()` calls `spawn([chrome, '--version'], log)` with no `env`, so the child inherits CFFIXED. The Q5f survivor is the call `classifyOperatorHerdrLaunch(launch, err)` at `operator_herdr.go:209`.
3. **Executor.** I acquired the exec slot DETACHED this time (iteration 475's lesson), and attempt 1 reached `FINAL_APPLY_RC 0`: `FAST M1 PASS count=5`, the snapshot manifest verified 4/4, and the round trip was `diff -r` 0. The executor tree, the snapshot and the planner's stage tree are `cmp`-equal on all four files. Commits were built from the snapshot after `COMMIT M1 PASS count=5 extracted_lines=6`, and every committed blob equals its snapshot.
4. **Outside legs, paired against base.**
   - Real-Chrome `--version` A/B PASS 2/2: both arms returned `Google Chrome 158.0.8127.107`. **No Library entry anywhere on either arm**: the synthetic HOME, the inherited outer CFFIXED and the child's private home were all empty. So base `chrome --version` does not write Library. C1 buys a uniform rule, not a leak fix, and the plan and commit say so. The real `~/Library` Crashpad `settings.dat` mtime did not change.
   - Whole `cmd/ailang-worldd`, plain and race: 25 = 25 shared, 0 new. These are the row-271/287 se-tools reds.
   - Whole `scripts/marketingcheck`, plain and race: green on both arms.
   - Families (`cmd/ailang-worldd`, `host/daemon`, `host/store`, `host/surfacepage`, `scripts/marketingcheck`) and the broker subprocess guard: 0/0.
   - Whole `host/verifygate`: `TestMissionConfigDefaultFlowIntegration/invalid_ledger` red at stage only, at 10.12 s against its 10 s fixture budget. I attributed it before counting it:
     - Solo, 3× per arm: stage failed 2/3, base passed 3/3.
     - An interleaved A/B, 4× per arm at load average 11–18 (a sibling mission was building): base failed 2/4, stage 3/4. Every subtest duration on both arms sat at 8.9–10.2 s.
     - The two trees differ only in the four sprint files, none on the fixture's path. Remote CI passed `host/verifygate` on the exact commit.
     - Verdict: a shared timing flake on a 10 s fixture under rig load, not the diff. It is mentioned in ten live-log entries (451–476) and had no queue row, so this iteration files **row 289** (D-WORLD-109 (2): a flake becomes a row at its third recorded instance).
   - Whole repo, `-p=2` pair: 0 new. Base-only reds were the same verifygate flake (3 entries), and the stage arm was fully green. The planner's tracked-inventory wrapper removed the `host/pins` export-tree instrument red that iteration 475 hit.
5. **Judge: PASS 90, 0 blocking.**
   - C1: the new fake-Chrome row sees the child's real env. Four mutants die: env not forwarded (`supervisor_test.go:451`), HOME overridden (`:446`), the private dir not removed (`:454`), and the prefix changed (`:451`). Behaviour is otherwise unchanged. The wording is honest.
   - C2: `ReadOperatorLaunch` really does return an observed snapshot together with `ErrOperatorConflict` for a version-2 observed launch, so this is production behaviour. `classifyOperatorHerdrLaunch(launch, nil)` dies on `launch-read-conflict`. I reproduced that kill first-party on an export of `b007ecde`: stage passes, and the mutant fails at `operator_herdr_guards_test.go:234` with "observed launch with read conflict must remain uncertain: <nil>". `t.Cleanup` restores the row, and the whole `TestOperatorHerdr*` set passes.
   - C3: dropping `.resolve()` in `shot` dies at `FakeChromeHome:417`. The child was handed the `tmp-alias` path.
   - C4: the S14 plan wording is accurate.
   - Guards green: vet, `verify_ail.sh` (16 identities, 42 tests), marketingcheck, the `TestOperatorHerdr*` set and the broker subprocess guard.
   - I checked the judge's ledger: 8 entries, each kill with its failing assertion.
   - Logged, not sprinted (D-WORLD-109 (2)):
     - Q1d: `.resolve()` on the version dir is unguarded (equivalent under a physical TMPDIR).
     - A code or doc note that `chrome --version` was measured not to write Library.
     - N3 stays deferred.

**CI:** PR #806 3/3 green at attempt 1 on `b007ecde`. Merged `--match-head-commit` → `46ddcf38`. Merge CI **3/3 success at attempt 1 (run 47029239562: verify, Go build+test, race)** → **LANDED**.

**Ruled out:**
- The verifygate `TestMissionConfigDefaultFlowIntegration` red as this diff's: it reds at base in the same A/B, and the stage differs only in files off its path.
- The 25 cmd reds as this diff's: they are the identical set on both arms, plain and race.

**Frictions (for the retro):**
1. **The controller shell's `path` variable.** A `while read -r st path` loop in zsh reassigned PATH, so `cmp` and `ls` vanished and a byte-equality check printed DIFF for four identical files. I re-ran it under `bash -c`. This is the known zsh trap (iteration 474's blob loop); a loop variable must never be named `path` in this shell.
2. **Row 243 kept generating carry sprints after its design split was done.** Each judge's non-blocking notes became the next sprint (S13 → S14 → S15). I stopped the chain here by logging judge-476's notes.
3. **The 10 s verifygate fixture is on every recent iteration's known-flaky list,** and no row existed. Filed now as row 289.

**Next:** row 243's loop scope is done. Judge-476's notes are logged above, Mark's attended live herdr run and no-terminal exit episode stay his, and row 274 stays with the attended session. The next Gate 2 picks among the attended-filed rows this unblocks:
- **287** `w-real-binary-tests-in-ci` (tagged "NEXT, loop"; no design needed). It fixes the 25 se-tools reds every sprint's whole-`cmd` leg carries.
- **269** Phase 2, **272** `w-skill-grants`, **273** `w-agent-world-context-and-messages` (each "NEXT after row 243 V4"). Their designs are r0, so a quorum runs at pick.

No attended groom orders these four against each other. So the next iteration takes **287 first**: it is the only one tagged for the loop with no design gate, and it removes the standing red set. Then 269 Phase 2, 272 and 273 in row order, unless Mark redirects on #752.

## 477 — 2026-12-03 — row 287 `w-real-binary-tests-in-ci` LANDED (PR #808, merge `e29dad03`), round 2, outcome A (M1 + M2 + M3 + round-2 fix): the 14 stale real-binary tests pin today's se-tools (twelve published, the Read-only trio), every exactly-N-requests mock ignores a localhost scanner's `GET /`, and a new `go real AILANG binary gate` CI job runs the five real-binary packages with `WORLD_TOOL_AILANG_BIN` and fails on a skip; judge sonnet r1 FAIL 64 (the new job red on Linux) → r2 PASS 90; row 271 resolved by it [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET — goal unmoved. Clause 3's verification integrity gains a real CI leg: the tests that run the real AILANG binaries had skipped in every CI run because no job set `WORLD_TOOL_AILANG_BIN`, and 14 of them had rotted since row 228. They now run on every push, and a skipped one turns the job red. Row 287's exit (the job green on two consecutive merges) is at 1 of 2: green on this merge; the record PR's merge is the second.

**Pick:** row 287, the record-476 Next ("NEXT, loop", no design; filed attended 2026-11-30, Mark: "yes do follow ups"). Row 287 subsumes row 271.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 127 rows, 0 OPEN (`mission_decisions.sh --check` valid).
- **Premise, first-party at `03be0f57`:** without `WORLD_TOOL_AILANG_BIN` the tests SKIP (`setools_descriptor_test.go:16` prints `WORLD_TOOL_AILANG_BIN set=false; skipping`); `grep -c WORLD_TOOL_AILANG_BIN .github/workflows/ci.yml` = 0; with it set they fail (`live exact-eight census: 10 tools`; Read-only sees `[ailang-read workspace-list workspace-search]`).
- **Base red set, measured:** row 287's exact command (`go test -timeout 40m -count=1 -p 1 ./host/broker ./host/daemon ./host/projection ./cmd/ailang-worldd ./host/pins`, all three roles on pinned v0.64.1, isolated state) → **14 top-level reds** (3 `host/daemon` + 11 `cmd/ailang-worldd`; 28 rows with subtests), **1,023 s** wall. The "25" in log entry 476 is the same set counted as 11 top-level + 14 subtests in `cmd/ailang-worldd`.
- Orphan traces: none (slots held 476's merged work). Open PR #801 is the attended session's; not touched. CLAIM sent to controlplane before planning.

**Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch absent.
- #752: 0 allowlisted directives in 29 comments (watermark file absent → DEGRADED whole-issue read).
- Step 6a: 0 crash notices on #752/#635; 5 transcript-scan notices on #635, the same five earlier fires iterations 451–476 reported.
- Running skill: SKILL.md and all 13 `resources/*.md` byte-identical to origin.
- Inbox: two `mission-fleet` `harness-resolved` messages for `quorum:gpt6-1-sol-openai-api-credits-exhausted` (resolved upstream by sunholo-data/ailang PR 2347, `41c628b948fadddd597fc4d2a66e011d83d387ce`; the first reply's short sha was hand-typed wrong, the correction names the full one). No World queue row carries that ticket, so nothing to unpark; acknowledged.

**Gate 1:** base `03be0f57934eeb61cfe1c6c08663c2c0e790e854`. Local `dev` was 19 behind origin; fast-forwarded (clean tree). Dev CI on `03be0f57` green (3 checks).

**Routing evidence:** base=03be0f57934eeb61cfe1c6c08663c2c0e790e854@2026-12-03T05:10:16Z
- Resolver output, followed verbatim:
  - planner: no design doc → `opus fail-closed:no-doc`; with the charter (the row is the spec) → `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`. The role carries a provider pin, so the codex recipe ran (gate-3 rule: a fail-closed answer beside a provider pin routes to the pin). Both answers recorded.
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`
  - evaluator `agent-tool sonnet declared:alias-pin`
  - no designer (no new doc)
- Codex probe rc=0 (a first probe from `/tmp` failed rc=1 on "Not inside a trusted directory" — an instrument error of where I stood, re-run from the plan slot).
- The standing request asked for every role "exactly as the routing table specifies". Planner and executor ran on the codex recipe the table names (the Agent tool is not a path for a recipe role); the evaluator ran on the Agent tool, both rounds. **Every required role spawned; none failed to spawn.**
- Token use:
  - controller `claude-opus-5-5`: not reported
  - planner `codex:gpt-6.2-sol`: 324,979, one round
  - executor `codex:gpt-6.2-sol`: 33,192 (mechanical apply, attempt 1) + 52,773 (round-2 fix)
  - evaluator Agent `sonnet`: r1 129,992 (63 tool calls, ~14 min); r2 53,936 (16 tool calls, ~10.5 min)
- Metered $0.00. Judge independence: cross-vendor (Anthropic sonnet against OpenAI codex authors).

**Inner loop.**
1. **Planner** (`PLAN_STATUS: FINAL`, one round, ~40 min, 165-line plan). Three milestones: M1 exact expectations (48 LOC, 3 files), M2 scanner-proof mocks (309 LOC, 14 files incl. a new `host/testhttp` probe helper), M3 the CI job + `host/verifygate` census updates (112 LOC, 5 files). Row 271's open question answered from code: Read-only IS meant to see `workspace-list`/`workspace-search` (row 228 design §3.1; `transitions.json:839,928`; `host/transitionreg/bind.go:132`). 17 local mutants killed in rehearsal.
2. **Executor** (mechanical, attempt 1): `FINAL_APPLY_RC 0`, commit gates PASS 2/4/15, snapshot round trips `diff -r` 0 for M1–M3. Commits built from the snapshots; executor tree = snapshot = planner stage (21/21 `cmp`), every committed blob = its snapshot.
3. **Draft PR #808 opened before judging** so the 40-min Linux job ran in parallel with the judge.
4. **Judge round 1: FAIL 64** (unscaled ~88, capped for a red CI job). The new job was red on ubuntu-24.04: `host/broker TestAilangRunOutcomeShapesOnTheToolBinary`'s V58 hyphen-path arm required the strict MOD010 refusal, but under `/tmp` the v0.64.1 binary auto-relaxes MOD010 (`loader.IsTempPath`: `/tmp/`, `/var/folders/`, the child's `os.TempDir()`) and admits the run. macOS hands the child the resolved `/private/...` path, so only the strict branch ever ran on the rig. M1 and M2 held under 21 judge mutants; the sentinel step, replayed over the failed log, saw all 34 PASS. I reproduced the failure from the CI job log first-party before routing a fix.
5. **Round-2 fix (executor, `f885e56e`, +19 −5, one test file):** the arm resolves the fixture root and picks its exact expectation — strict refusal off-temp; under `/tmp` an admitted run whose stderr carries `WARNING MOD010 (temp-path)` naming `'-policy'`. Both prove the path is a file, never a flag. Controller mutant outside the sandbox: forcing the temp branch on macOS fails on the relaxed-branch assertion (rc 1); file restored byte-identical.
6. **Judge round 2: PASS 90, 0 blocking.** PR CI on `f885e56e` (run 47048414516, job 144053871633): `V58 hyphen path: temp-relaxed run`, `REAL BINARY PASS count=34`, 0 `--- FAIL`, all five packages ok (broker 168 s, daemon 205 s, projection 13 s, worldd 143 s). I re-read that log first-party. Judge-r2 mutants: forced-true and inverted predicate killed; dropping the strict branch's "flag provided" check survives (guards a regression the binary cannot show today); dropping the strict "-policy" check is equivalent.
7. **Outside legs, paired against base (planner's `outside.sh M3`):**
   - Real-binary suite: base red = the 14 tests (28 rows), reproduced. Stage red = `host/broker TestExecProtectedCheckTimeout/reserve-after-before` only ("after-phase must keep a full bound after a slow before-phase", 9.3 s) — in a file the sprint never touched, run while two judges overlapped the suite. Interleaved A/B alone, 3× per arm: base 3/3 pass, stage 3/3 pass; green in both Linux CI runs. Attributed to load timing, not the diff. **0 real-binary reds on stage.**
   - Whole `host/verifygate` (`-json`, incl. the new fourth-job census) and the broker subprocess guard: 0/0 on both arms. `outside.sh zero-realbin` returned rc 1 on that same attributed timing red alone.
   - The plan's named mutants, outside the sandbox against the real rig: **M1 28/28 KILLED, M2 16/16 KILLED**, 0 survivors, 0 instrument errors, each at its named assertion with a passing unmutated control.

**CI:** PR #808 4/4 green on `f885e56e` (verify, Go build+test, race, and the new real-binary gate). Merged `--match-head-commit` → `e29dad03`. Merge CI 4/4 green at attempt 2 (run 47050458637): the `go real AILANG binary gate` was green at attempt 1; the race leg was red at attempt 1 on row 265's known flake `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top` (`commit_budget_test.go:323`, 409 HeadConflict; an untouched file; its fifth recorded instance) and green on `rerun --failed` → **LANDED**.

**Ruled out:**
- `TestExecProtectedCheckTimeout/reserve-after-before` as this diff's: untouched file, 3/3 alone on both arms, green on Linux CI twice.
- A CI-env fix (`TMPDIR` under `$RUNNER_TEMP`) for the V58 red: it would leave the arm location-sensitive on any Linux checkout, and lengthen socket paths for every test in the job; the test-side branch keeps both outcomes exact.

**Logged, not sprinted (D-WORLD-109 (2)):** judge carries —
- N1: add `TestRunCapsStartupVerifiesVariantsOnTheToolBinary`, the `workspace_test.go` real-tool tests and the worktree_delta tool tests to the sentinel list.
- N2: make `go test -timeout` shorter than the job's 40 min so a hang yields a goroutine dump.
- N3: `host/testhttp` could live under `internal/`.
- N4: a `demoFakeA2A` "no dispatch" assertion cannot see a mis-pathed dispatch (now 404'd uncounted); count mis-addressed requests separately.
- N5: the V58 predicate checks `/tmp/` only; the binary also relaxes under the child's `os.TempDir()` — a Linux TMPDIR outside `/tmp` would red loudly, not silently.

**Frictions (for the retro):**
1. **The planner's stage trees ran the outside legs while two judges overlapped them,** which produced the one stage-only timing red. The outside chain and the judge should not share the rig's peak; the A/B is what cleared it.
2. **A macOS rig cannot reach the Linux branch of a location-sensitive test.** Opening the PR as a draft before judging is what surfaced the red inside the iteration rather than after merge.
3. **A codex probe run from `/tmp` fails on codex's trusted-directory check,** not on the lane. Probe from the worktree.

**Next:**
- Row 287's exit: confirm the `go real AILANG binary gate` is green on the record PR's merge (the second consecutive merge) and mark the row DONE.
- Then **269** Phase 2, **272** `w-skill-grants`, **273** `w-agent-world-context-and-messages` in row order (each r0 → quorum at pick), unless Mark redirects on #752.

## 478 — 2026-12-03 — row 272 `w-skill-grants` S1 LANDED (PR #810, merge `64fdd314`), round 2, outcome A (M1 + M2 + M3 + round-2 fix): opt-in `skill-list` / `skill-read` se-tools read tools serve an operator `--skills-dir` corpus of knowledge skills to confined episodes on every harness, under a new `Ailang.Discover/skills` scope the default preset does not grant; judge sonnet PASS 91 → r2 PASS 92; row 269 Phase 2 PARKED needs-human-review on D-WORLD-141; row 287's exit MET [PRODUCT]

**Progress**: 1.0 clauses 1–7 MET, so the goal is unmoved. Clause 3/5 (confinement and agent UX) gains its first World-served skills path. A confined agy, claude or codex episode can list and read the operator's knowledge skills through World's MCP surface, with the same refusals on every harness. Nothing reaches an episode unless the operator passes `--skills-dir` and the session holds the skills grant. Row 287's exit is **MET**: the real-binary job was green on `e29dad03` and on the record merge `90c7b40a` (job 144080444852 in run 47056311481).

**Pick:** the record-477 Next was rows 269 Phase 2, 272 and 273 in row order, each an r0 that goes to quorum at pick.
- **Clause map:** 1.0 clauses 1–7 MET, none UNMET. **Ledger:** 127 rows with 0 OPEN at pick, and 128 rows with 1 OPEN (D-WORLD-141) at record. `mission_decisions.sh --check` is valid.
- **Row 269 Phase 2 (parked):**
  - r0 was BLOCKED at the pick-time quorum 3/3 plus the controller ($0.059).
  - The designer `codex:gpt-6.2-sol` wrote r1 (515 lines, 147,824 tok). r1 chose to restart the serving job under a maintenance fence.
  - The r1 re-quorum was BLOCKED 3/3 ($0.146), on §2.4 activation alone. The restart contradicts the row's attended "no full daemon restart". Fable also showed that live registration machinery already exists. I verified that claim first-party: the daemon promotes boot-snapshot profiles live in `host/daemon/workspace.go:286-365`.
  - That is a product direction, so it went to Mark as **D-WORLD-141**: A extends the live promote path, B restarts under a fence, and C (recommended) splits activation into its own design that measures A first. If unanswered, Phase 2 stays parked.
  - The r1 doc and its quorum log are in this record.
- **Row 272 (picked):**
  - r0 was BLOCKED 3/3 ($0.021).
  - The designer `pi:ollama/kimi-k3:cloud` wrote r1 (449 lines). The lane died on provider_quota (rc 19 after 959 s) with the file complete, and I recorded the dead lane.
  - The r1 re-quorum was BLOCKED by fable, astra and gemini, with glm ABSENT on the same Ollama Cloud quota ($0.062). No reviewer disputed the direction, so the ratified narrow-refinement carve-out applied: r2 (501 lines) is the reviewers' verbatim fixes:
    - scope `Ailang.Discover/skills`;
    - an opt-in `--skills-dir` with no default;
    - `O_NOFOLLOW` plus `Nlink==1`;
    - a sorted scan with a 256-entry cap;
    - astra's §4.4 sentence.
  - I measured fable's conditional first: `scopeMatches` compares exact scope strings (`host/broker/decide.go:111`) and preset scopes are free strings (`cmd/ailang-worldd/preset.go:111`), so the scope is enough and no new effect is needed.
- Open PR #801 belongs to the attended session and was not touched.

**Gate 0:** `gh` = `sunholo-voight-kampff`; billing CLEAN; kill switch not tripped.
- #752: 0 allowlisted directives in 30 comments. The watermark file is absent, so this was a DEGRADED whole-issue read.
- Step 6a: 0 crash notices. There are 5 transcript-scan notices on #635: the same five earlier fires (world-1795730668-41608, -1795769251-75944, -1795786215-30397, -1795842267-52962, -1795875747-15818).

**Gate 1:** base `90c7b40ab11a94c0d0107c3224b23b8331d1cbf0`, the iteration-477 record merge. Dev CI was green on it, and the real-binary job was green on it (row 287's second green merge).

**Routing evidence:** base=90c7b40ab11a94c0d0107c3224b23b8331d1cbf0@2026-12-03T11:46:07Z
- Resolver output, followed verbatim:
  - **designer:** `recipe claude:claude-opus-5-5 declared:provider-pin` is the seed. The rotation file held claude, so the next entry ran: `codex:gpt-6.2-sol` for row 269. Row 272 went to `pi:ollama/kimi-k3:cloud`, because GLM sits on the quorum.
  - planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`
  - evaluator `agent-tool sonnet declared:alias-pin`
- The standing request asked for every role "exactly as the routing table specifies". The recipe roles ran on their CLI recipes, since the Agent tool is not a path for a recipe role. The evaluator ran on the Agent tool with `model: sonnet` in both rounds. **Every required role spawned.** One lane died mid-role: kimi on provider_quota, after its file was complete. It is recorded with `mission-lane-dead.sh`.
- Token use:
  - controller `claude-opus-5-5`: not reported
  - designer `codex:gpt-6.2-sol` (row 269 r1): 147,824
  - designer `pi:ollama/kimi-k3:cloud` (row 272 r1): 198,011 in, 101,699 out, 7,160,274 cache-read
  - planner `codex:gpt-6.2-sol`: 391,890, one round
  - executor `codex:gpt-6.2-sol`: 30,072 for the mechanical apply, plus 66,605 for the round-2 fix
  - evaluator Agent `sonnet`: r1 122,076 (29 tool calls, ~16 min); r2 resumed the same agent, 132,594 cumulative (5 tool calls, ~1.3 min)
- Quorum spend was $0.288 over four rounds; otherwise metered spend was $0.00. Judge independence is cross-vendor: Anthropic sonnet judged OpenAI codex authors.

**Inner loop.**
1. **Planner** (`PLAN_STATUS: FINAL`, one round, 210-line plan plus JSON). It compiled three milestones:
   - M1: `.ail` laws and descriptors, +579/−2.
   - M2: the Go handler, daemon and CLI, +1046/−14.
   - M3: mirrors, censuses, CI sentinels 34 → 36 and QUICKSTART, +270/−72.

   That totals 1,983 changed lines, against design §10's estimate of ≈500–650; the plan names where the difference comes from. The census is fourteen published names, and the default stays the twelve. Rehearsal killed 63/63 local mutants and compiled 15 outside variants.
2. **Executor** (mechanical, attempt 1). The run printed `FINAL_APPLY_RC 0`; commit gates passed 1/3/5; the snapshot round trips gave `diff -r` 0 for M1–M3. The executor tree matched the planner stage (36/36 `cmp`). I built the commits from the snapshots, with `pre-commit.sh` PASS at each boundary; every committed blob equals the stage (36/36).
3. **Draft PR #810 opened before judging.**
4. **Judge round 1: PASS 91, 0 blocking.**
   - Every hostile fixture in §7 was refused: symlinked dir and SKILL.md, hard link, FIFO, bad names, oversize, a 257-entry catalogue, `world_grants` claims (top-level, indented, CRLF, quoted), duplicates, invalid UTF-8, and a corpus inside the workspace, through a symlink, or through a case alias.
   - A 20,000-read swap race produced 0 leaks.
   - About 40 judge mutants were run; every refusal branch and cap was killed. The survivors are outwardly equivalent defence in depth: `O_NONBLOCK`, a single file-type check, the dir lstat.
5. **PR CI red on c88cc43e.** Three jobs failed on two deterministic `cmd/ailang-worldd` tests that the plan's legs never ran:
   - `TestEpisodeStartDefaultGrantsAndAllowedTools` (`episode_test.go:389`, "12 tools, want 14"): the default preset deliberately excludes the skill tools.
   - `TestQuickstartSection9FlagsMatchTheCLI`: the new §9 `session new sk1` line was not covered by the test's fixture or census.
6. **Round-2 fix** (executor, `14215d64`, test-only, +35/−15). The first test now pins the exact twelve default names and all fourteen with the skills grant. The second pins both §9 lines and requires a census of exactly 2/2/1. Outside the sandbox, the whole `cmd/ailang-worldd` package was green in 542 s.
7. **Judge round 2: PASS 92, 0 blocking.** Each new assertion is at least as strict as the one it replaces; six drift mutants were killed. The judge agreed that production code was right.
8. **Outside legs** (the planner's `outside.sh M3` on the stage, paired against base):
   - daemon `TestSkill` real fixtures: 0/0.
   - broker subprocess guard: 0/0.
   - trial launch vectors: 0/0.
   - `host/verifygate`: stage-only `TestMissionConfigDefaultFlowIntegration` red, "default-flow fixture timed out" at 10.2 s while the judge ran. An interleaved A/B, run alone, gave base 1/3 fail and stage 1/3 fail at load 11, so it is row 289's shared flake.
   - Real-binary suite (five packages, `-p 1`, all three binary variables on the pin): base red = `TestExecProtectedCheckTimeout/reserve-after-before` only (the load-timing row seen at 477, an untouched file); stage new reds = exactly the two `cmd/ailang-worldd` tests round 2 fixed (the stage predates the fix), every other real-binary test including the new skill rows PASS. The whole-repo leg (`go test ./...`, paired) finished after the merge: base 0 reds; stage new reds = exactly the same two tests round 2 fixed, nothing else (`outside.sh M3` rc 1 on those two alone, 6 legs, 3 clean pairs plus the verifygate flake, realbin and whole-go on the pre-fix stage).

**CI:** PR #810 4/4 green on `14215d64` (verify, Go build+test, race, real-binary gate with `REAL BINARY PASS count=36` and `TestSkillToolsEndToEnd` PASS). Merged `--match-head-commit` → `64fdd314`. Merge CI **4/4 success at attempt 1** (run 47099071531: verify, Go build+test, race, real-binary gate) → **LANDED**.

**Ruled out:**
- Changing production code to put the skill tools in the default grants. The design makes them opt-in, the judge agreed, and the default census is exactly twelve.
- Taking the verifygate timeout as this diff's red, for the A/B reason above.

**Logged, not sprinted (D-WORLD-109 (2)):** the judge's carries:
- N1: decide whether the `world_grants` exclusion should be case-insensitive and flow-style aware, and add a test that names the choice.
- N2: bind the `.ail` `ensures` bounds to Go with boundary rows, so the drift test also dies on an `ensures` edit.
- N3: replace the `ok &&` skip in `TestSeToolsSharedCoreIsByteIdentical` with a named allowlist.
- N4: make the CI sentinel step assert exactly 36, not `-gt 0`.
- N5: measure whether a no-corpus refusal charges the grant, and run probes SK-CL1/SK-CX1/SK-AG1 (harness-native suppression, §4.4).
- N6: cover `doctorSkills` with an empty `--workspace-root`.
- **The attended land path is Mark's:** the `world-publish transitions` republish, then a daemon restart with `--skills-dir` (design §10).

**Frictions (for the retro):**
1. **The plan's local gates never ran the whole `cmd/ailang-worldd` package,** and the outside whole-repo leg comes last in a chain of more than an hour. Linux CI on the draft PR found the two stale census tests first, which is the third iteration in a row where draft-before-judge paid off. Planners should put a whole-package leg for every touched package into the fast gate.
2. **Two designer lanes and one quorum seat sat on one Ollama Cloud quota.** The kimi designer died at 959 s, and glm was absent from the same round. A designer lane that shares a provider quota with a quorum seat can cost both in one fire.
3. **Both designs were blocked twice.** Row 269's block was a product question (a restart, against Mark's attended words), and only a ledger row could settle it. Row 272's was narrow and closed with the carve-out. Telling the two cases apart at the r1 quorum is what kept the fire from spending a third design round.
