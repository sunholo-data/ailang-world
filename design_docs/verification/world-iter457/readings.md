# World iteration 457 — readings (row 243 V4 S11)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter457/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (47 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iterations 451–456 reported.
- `mission-world` inbox: 0 unread (control: the read listing returns rows). No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Main checkout `dev` `43fe9dfb`, 11 behind `origin/dev` `c0e597a6`; state read from origin. Gate-1 base `c0e597a6…@2026-11-29T19:38:51Z`. Dev CI on `c0e597a6`: 3/3 success.
- Ledger valid, 125 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-456 Next, row 243 V4 S11.
- No `s11`/`iter457` branch, worktree or PR; `git log origin/dev --grep S11` names only record 456 and the S10e plan.
- Open own-account PRs #741 (docs) and #745 (row 275 S3, attended) are not this mission loop's.

## Routing
- Resolver: planner `agent-tool opus fail-closed:env-pin` (derive-planner-lane same); executor `recipe claude:claude-haiku-5-5
  declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Driver note: codex `gpt-6.2-sol` over ration (rc 75).
- Executor lane probe `claude-sub -p 'reply with exactly: ok' --model claude-haiku-5-5` via `claude-role`: rc 0, `ok` (scope kept 1, stripped 7).

## Baseline (pristine `c0e597a6`, outside, isolated state, v0.64.1 for all four roles)
- 0 failures: store plain/race, authority plain/race, agentrun plain/race, verifygate (163 s), verbs, broker (257 s), surfacepage plain/race,
  checkrun race, worktree race. cmd-plain 11 (row-271 e2e). daemon-plain 3. daemon-race 3 (626 s).

## Planner (Agent opus, ~70 min, 367,293 tok, 133 tool calls) → plan `ad90ca1f`, outcome B
- M1 698 (the push), M3 734 cumulative (expired-line reword). M2 (label/PR/record) cut to S11b.
- Premises found false, controller-read: `cmd/ailang-worldd/episode_finish_dispatch.go:101` `ViewPR` → `--json url,number,isDraft,state`;
  `grep -rn record-observed cmd host` → 0 (control `Phase: "record"` → 3 hits).
- Ledger 27 ids on M3: 26 KILLED, 1 must-live. Race added: cmd +0.94 s, daemon +0.00 s. Chrome finish 3/3 vs 3/3.
- Controller round trip (`ctl_roundtrip.sh M1 M3`, fresh `git archive c0e597a6`): `diff -r` cmd/host/docs rc 0 at both stages.

## Executor (`claude-haiku-5-5`, 2 turns, in 4 / out 1,515 / cache read 43,294 / cache create 21,371, 103 s)
- `exec_run.rc` rc=0; `APPLY_OK M1`, `ACCEPT_OK M1 fast`, `SNAPSHOT_FILES M1 status=15 deleted=0 manifest=15`, `SNAPSHOT_OK M1`,
  `APPLY_OK M3`, `ACCEPT_OK M3 fast`, `SNAPSHOT_FILES M3 status=17 deleted=0 manifest=17`, `SNAPSHOT_OK M3`, `FINAL_APPLY_RC 0`.
- Both snapshot manifests verify; every snapshot file `cmp`-equal to the planner's `st-M1`/`st-M3`. Main checkout untouched.

## Commits (controller, `commit_ms.sh` under `bounded.py`)
- Plan `ad90ca1f`. M1 `a91eecaf`: `ACCEPT_OK M1 outside`, `ACCEPT_OK M1 outside-1777`, broker subprocess-site test ok → NUMSTAT 698.
- M3 `8e7dd4b8`: `ACCEPT_OK M3 outside`, `ACCEPT_OK M3 outside-1777`, appmanifest ok, `SEMANTIC_SHARE_OK`, `COMMIT_GUARDS_OK` at attempt 1 → NUMSTAT 734.

## Controller whole-package compare (`outside.sh st-M3 M3 whole`)
- `GATE_RESULT issue=1 pending=0`: cmd-plain 11 vs 11; daemon-race 3 vs 3; store plain/race, verifygate, broker, surfacepage, worktree race,
  cmd race 0 vs 0; **daemon-plain adds `TestSeToolsRunBenchmarkTasksEndToEnd`**. Race bounds: cmd 537.5 s, daemon 707.7 s (≤ 900 s).
- Attribution (`ctl-mut/attrib.sh`, alone, interleaved stage/base, isolated state, load 5.8–7.9): stage 1 ok, base 1 ok, stage 2 ok,
  base 2 ok, stage 3 FAIL, base 3 ok → stage 2/3, base 3/3. Failure text (stage 3 and the whole leg): `setools_run_e2e_test.go:216: the
  mock saw ["GET  " "POST value123 application/json"], want exactly the one api_call_json POST` — a stray request at the test's loopback
  mock. `git diff --stat c0e597a6 8e7dd4b8 -- host/daemon` = `surface_operator_read.go` +5/−2 only. Verdict: environment, not S11.

## Judge (Agent sonnet, ~27 min, 111,902 tok, 45 tool calls): PASS 84, 0 blocking
- 24 own mutants: 17 KILLED, 2 intended controls, 5 SURVIVED (`j-lock-early`, `j-env-dropped`, `j-select-owner`,
  `j-remote-check-dropped`, `j-receipt-before`). Planner ids re-run reproduce. Race +10.3 s (two named tests, 2 paired readings, load 9–12).

## Controller re-measure (judge worktree at `8e7dd4b8`; paired unmutated controls rc 0; edits hash-checked)
- Controls: `TestOperatorFinishRouteWorker` ok (15.0 s); broker `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential` ok.
- `env-dropped` (`host/worktree/push.go:22` `childenv.Scrubbed(env)` → `childenv.Scrubbed(nil)`, build ok) → route test ok, broker guard ok
  → **SURVIVES both**.
- `push-base-sha` (`card.SHA` → `start.Base.SHA` in the `PushIsolated` call, vet ok) → **KILLED** at `TestOperatorFinishRouteWorker/push/once`.
- Tree restored clean.

## Publish
- `mission_evidence_secret_scan.sh` on the 19 branch files + PR body: `verdict=clean values=18 scanned=20 hits=0 control=ok` (run under `/bin/bash`).

## Gate 3b
- PR #748 attempt on `8e7dd4b8`: verify gate success; host build + test FAILURE and race gate FAILURE, both `TestOperatorFinishRouteWorker`
  at `operator_finish_route_test.go:484` → `operator_finish_push_test.go:38` `git … commit-tree -m not an ancestor …: exit status 128: Author identity unknown`
  (job logs fetched with `--allow-escape-sequences`, 191,872 B / 171 `=== RUN` and 37,961 B; ANSI stripped).
- Local repro attempts (all green, recorded as the instrument limit, not a refutation): `GIT_CONFIG_GLOBAL=/dev/null`; plus `user.useConfigOnly`
  via `GIT_CONFIG_COUNT`; an empty `HOME` with `useConfigOnly = true` — the rig sets its own temp `HOME` and `worktree.Env` strips `GIT_*`.
  Probe: `env -i HOME=<empty> git var GIT_AUTHOR_IDENT` → `Voight Kampff <…@Voights-Mac-Studio.local>` (auto-detected); with `useConfigOnly` → `fatal: no email was given`.
- Controller fix `e72e99a9` (one line). `ctl-mut/fixcheck.sh`: vet native + linux ok; route test plain rc 0 (8/8 `push/*` PASS); `-race` rc 0 (19.7 s);
  mutant `if false && before != "" && before != card.SHA` → KILLED at `push/remote-moved`; tree restored. Secret scan: clean, scanned 2, hits 0, control ok.
- Judge addendum (same sonnet judge, resumed): fixture-only; no other identity-dependent git call in the S11 test diff; PASS 84 stands.
- PR #748 CI on `8e7dd4b8` red on host build + test and the race gate (`TestOperatorFinishRouteWorker`: `git commit-tree` with no author identity at `operator_finish_push_test.go:38`; the Linux runner cannot auto-detect one, macOS derives it from the host name, so every local gate was green) → controller fix `e72e99a9` (one test line, the route test's own `-c user.name=Fixture -c user.email=fixture@invalid` pattern from `:356`; all eight `push/*` rows pass plain and `-race`, the remote-moved mutant still KILLED at its row; judge addendum: fixture-only, no other identity-dependent git call, PASS 84 stands) → PR CI 3/3 on `e72e99a9` (verify gate, host build + test, race gate all success) → `MERGEABLE CLEAN`
- Merge `04ad1e5`: merge CI 3/3 at attempt 1 (run 46316601374: race, host build + test and ailang-code verify gates all success)
