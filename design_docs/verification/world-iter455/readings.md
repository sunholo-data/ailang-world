# World iteration 455 — readings (row 243 V4 S10d)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter455/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (44 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iterations 451–454 reported.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Main checkout `dev` = `origin/dev` = `1d7191ea` at Gate 1. Gate-1 base `1d7191ea…@2026-11-29T11:27:57Z`. Dev CI on `1d7191ea`: 3/3 success.
- Ledger valid, 124 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-454 Next, row 243 V4 S10d.
- `0c1e09e3` is an ancestor of `1d7191ea`; `git diff 0c1e09e3 1d7191ea -- cmd host docs app` → 0 lines; no `iter455`/`s10d` branch,
  worktree or PR. Quorum reader rc 0 for `w-world-address-bar-verbs-v4` (r1 blocked 1 reject/2 pass → r2 PROCEED 3/3, absent []).

## Routing
- Resolver: planner `agent-tool opus fail-closed:env-pin` (derive-planner-lane same); executor `recipe claude:claude-haiku-5-5
  declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Driver note: codex `gpt-6.2-sol` over ration (rc 75).
- Executor lane probe `claude-sub -p 'reply with exactly: ok' --model claude-haiku-5-5` via `claude-role`: rc 0, `ok` (scope kept 1, stripped 7).

## Baseline (pristine `1d7191ea`, outside, isolated state)
- 0 failures: store plain/race, authority plain/race, agentrun plain/race, verifygate (358 s), verbs, broker (319 s), surfacepage
  plain/race, checkrun race, worktree race. cmd-plain 11 (row-271 e2e). daemon-plain 4. daemon-race 3 (835 s).

## Planner (Agent opus, ~80 min, 434,733 tok, 175 tool calls) → plan `b31a7df8`, outcome B
- M1 412 (N1 expiry transition + N4), M2 585 cumulative (confirm link). S10e = plan §8 (≈ 300).
- Premises found false: C-01's liveness mutant at `app.js:1562` is already killed in Chrome (`operator_browser_chrome_test.go:450`);
  no `card.js` / card-page hash pin exists.
- Controller round trip (`ctl_roundtrip.sh M1 M2`, fresh `git archive 1d7191ea`): `diff -r` cmd/host/docs rc 0 at both stages, every diff file 0 bytes.
- Controller spot checks: `ExpireOperatorFinishCard` sets `state='expired', owner=NULL, terminal_at=?` — consistent with
  `operator_schema.sql` CHECKs `(owner IS NOT NULL) = (state IN (claimed, running, awaiting-pr-confirmation, uncertain))` and
  `(terminal_at IS NOT NULL) = (state IN (succeeded, failed, expired, cancelled))`.

## Executor (`claude-haiku-5-5`, 3 turns, in 4 / out 1,687 / cache read 43,043 / cache create 21,177, 96 s)
- `exec-apply.rc` rc=0; `APPLY_OK M1`, `ACCEPT_OK M1 fast`, `SNAPSHOT_FILES M1 status=12 deleted=0 manifest=12`, `APPLY_OK M2`,
  `ACCEPT_OK M2 fast`, `SNAPSHOT_FILES M2 status=15 deleted=0 manifest=15`, `FINAL_APPLY_RC 0`.
- Both snapshot manifests verify; every snapshot file `cmp`-equal to the planner's `st-M1`/`st-M2`. Main checkout untouched.

## Commits (controller, `commit_ms.sh`)
- Plan `b31a7df8`. M1 `c2c43907`: `ACCEPT_OK M1 outside`, `ACCEPT_OK M1 outside-1777`, broker subprocess-site test ok → NUMSTAT 412.
  (First launch was an INSTRUMENT FAILURE: `/opt/homebrew/bin/timeout` absent, rc 127, nothing ran, tree unchanged; re-run under `bounded.py`.)
- M2 `f335b564`: `ACCEPT_OK M2 outside`, `ACCEPT_OK M2 outside-1777`, appmanifest ok, `COMMIT_GUARDS_OK` at attempt 1 → NUMSTAT 585.

## Controller whole-package compare (`outside.sh st-M2 M2 whole`)
- `GATE_RESULT issue=0 pending=0`: cmd-plain 11 vs base 11; daemon-plain 3 vs 4; daemon-race 3 vs 3; store plain/race 0; verifygate 0;
  broker 0; surfacepage 0; cmd-race 0 vs its own base-tree leg 0. Race bounds: cmd 465.3 s, daemon 846.9 s (≤ 900 s, at load ~10–12).

## Judge (Agent sonnet, ~28 min, 107,718 tok, 38 tool calls): PASS 89 (27/25/19/9/9), 0 blocking
- Ledger 72 lines: 50 KILLED, 16 SURVIVED (5 equivalent, 2 real gaps J49/J56, the rest weakening probes, redone edits and controls),
  6 INSTRUMENT-FAILURE each redone. Expiry/reservation race probe passed in all three orders.

## Controller re-measure (judge worktree at `f335b564`; unmutated controls rc 0)
- `ctl-link-expiry` (drop `now < card.ExpiresAt` from the confirm link) → KILLED `TestOperatorFinishRouteWorker/link/expired`.
- `ctl-exp-push` (drop `NOT EXISTS … kind='push'` from `ExpireOperatorFinishCard`) → KILLED `TestOperatorFinishCardExpiry/reserved`.
- `ctl-j56` (route-test fake daemon back to a prefix proxy) → SURVIVED, reproducing judge J56 (test-of-test gap; carried).
- Tree restored clean.

## Mid-iteration `origin/dev` moves
- #735 and #736 merged (14 files: `cmd/ailang-worldd/{approve,episode,episode_test,session_new}.go`, `host/approval/admit_words*.go`,
  `host/daemon/{daemon_test,handlers,surface_confirm}.go`, `host/surfacepage/approve_model.go`, semantic-laws, charter), then #737 (docs only).
  Overlap with S10d's 17 files: 0 (control: the moved list intersects itself at 14).
- Scratch merge of the sprint branch onto `1c2863a0` (`5a9fa2e3`, not pushed): build, vet, test-compile, store, surfacepage, approval,
  daemon `SurfaceOperator|SurfaceConfirm|Confirm|Operator`, cmd `TestOperatorFinish|…|Episode|Approve|SessionNew`, `semantic_share.sh`,
  `test_semantic_share.sh`, `verify_ail.sh` all rc 0; `gofmt -l` lists only `host/daemon/surface_conversation.go`, identical on pristine base (judge-454 N5).

## Publish
- `mission_evidence_secret_scan.sh` on the 17 branch files: `verdict=clean values=18 scanned=17 hits=0 control=ok`; PR body: clean, hits 0, control ok.

## Gate 3b
- PR #738 attempt 1 on `f335b564`: verify gate success, host build + test success, race gate FAILURE on
  `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` only (`exec_seed_test.go:656`; charter load-sensitive list; red on GitHub at
  iterations 451 and 452, green on rerun). S10d touches 0 `host/broker`/`exec_seed*` files; the subtest passes 3/3 locally under `-race`
  on the sprint tree. `gh run rerun 46268430413 --failed`.
- PR CI attempt 2: **3/3** on `f335b564`
- Merge `ebc24f84`: merge CI 3/3 at attempt 1 (run 46271228423: race, host build + test and ailang-code verify gates all success)
