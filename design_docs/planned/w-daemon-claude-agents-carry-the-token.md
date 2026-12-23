# w-daemon-claude-agents-carry-the-token — scheduled, HTTP-launched and assistant claude agents get the shared token, or are refused

**Status:** r3 (2026-12-23, iteration 601), quorum fixes applied as written (rounds 1 and 2). Charter row 321; the requirement is REFILL TRANCHE 2026-12-16 item (0b), Mark, attended.
**Item:** small hygiene, clause-2. Exit: a claude schedule runs with `~/.claude/.credentials.json` and the keychain item byte-identical before and after; with the token absent it refuses.
**Estimated:** M1 ≈ 225 changed lines, M2a ≈ 245, M2b ≈ 45, M3 ≈ 65. Each milestone is capped at 250.
**Measurement base:** `ef418c18`. Controller measurements of 2026-12-23 are labelled "controller".

## Problem

Every claude on this machine shares one setup-token, `CLAUDE_CODE_OAUTH_TOKEN`. It has no refresh token, so sharing it is safe. The daemon's launchd job sets only `PATH` (V1). A claude that the daemon starts therefore has no token and uses the refreshable login. Rotating that login has broken other sessions three times.

The path from the launcher to the agent already works: `childenv.AllowedForAgent` forwards the variable to claude only (V2). Nothing in the daemon supplies it (V3). A present token wins over the login, and a bad one fails with a 401 and leaves the credentials file unchanged (controller M3, M5). So the whole fix is to supply the token, or refuse.

## Decision

1. **One resolver, in the daemon, before any launch.** New file `host/daemon/claude_token.go`. `lookupClaudeToken()` returns a value and a state. It looks at the daemon's own environment first, then at `~/.config/ailang/secrets.env`, opened fresh on every call. A non-empty environment value decides; the file is then not opened. Nothing is cached, and the value is never put on the `Daemon` struct.
2. **States:** `env`, `file` (usable); `absent`, `unreadable`, `insecure`, `malformed` (not usable); `unread` (not looked up).
3. **Only for claude.** The effective agent is the `--agent` override when given, else the preset's `agent`. The override applies to fallback presets too, as today (V6). The preset is read once: its bytes are hashed, compared with the digest the allowance check used, and only then decoded. If it cannot be read or decoded, or the digest differs, the agent is unknown, and an unknown agent needs the token like claude does. A codex or agy launch never opens the file. If the preset changes after this check, the launcher refuses it by digest (V7).
4. **Refuse before anything exists.** The check runs after the allowance (and exec profile) checks and before the first `MkdirAll`. A refusal leaves no task file, log, process, session or allowance draw.
5. **Scheduler tick.** The check joins the candidate loop beside `allowance` and `exec_profile`: a refused candidate is skipped and the next preset is tried. The block kind is `claude_token` and its detail is the full message of point 8. With fallback presets, today's combined block is always labelled `allowance` (V5); it becomes `claude_token` when the first refused candidate was refused for the token, and is otherwise unchanged.
   - **It does not count against the breaker.** A missing token is not the agent's failure. The path calls `recordScheduleBlock`, never `RecordFinish`, exactly as an allowance refusal does.
   - **`next_run` stays due.** Only `RecordStart` moves it (V5). The next 30 s tick reads the file again, so the schedule starts by itself once the operator adds the token. An unchanged block is not rewritten or logged again (V5).
6. **HTTP launches.** `POST /surface/episode-launch` answers 409 `ClaudeTokenUnavailable`. `run-now` applies the same check in its candidate loop, so it can fall back; when the first refusal was the token and nothing else can launch, it answers the same 409.
7. **Handing over.** `episodeLaunchExec` gains `Env []string`. `agentrun.StartDetached` gains a variadic `extraEnv`, appended after the scrubbed parent environment, so the last assignment wins. No CLI flag. An ACP worker gets the launcher's environment, so for an agent other than claude the launcher removes `CLAUDE_CODE_OAUTH_TOKEN` from the worker's environment first, by the episode's effective agent; today it passes through (V14). Nothing else changes for launches from a terminal.
8. **The message.** One function builds it from the state alone, so it cannot hold a value or a file line: `claude needs CLAUDE_CODE_OAUTH_TOKEN and it is <state>: checked the daemon's environment, then ~/.config/ailang/secrets.env; run "claude setup-token", then add the line export CLAUDE_CODE_OAUTH_TOKEN='<token>'`. `insecure` adds `chmod 600 ~/.config/ailang/secrets.env`. An unknown agent adds `(the preset's agent could not be read)`.
9. **The assistant** (`invokeAssistantLLM`) uses the same resolver for its claude engine, before the binary is resolved, and appends the token to that child's environment. On refusal it returns a typed error and the existing chain continues. `formatAssistantFallbackError` cuts errors to 100 characters and turns auth-like text into "run claude login", the wrong remedy here (V8). It must return the typed error's message whole.

**File rules.** Open with `O_NONBLOCK`, then check the opened handle: regular file, at most 64 KiB, owned by this user, no group or other bits. Wrong owner or mode is `insecure`; the other failures are `unreadable`; a missing file is `absent`. **Symlinks are followed.** Shells and dotfile managers follow them, and the checks apply to the file actually opened, so a link cannot weaken them. The connector secret reader also resolves links (V9); it wants mode exactly 0600, while this file belongs to the operator's shell, so a stricter mode such as 0400 is fine too and only group or other access is refused.

**Line rules.** Optional blanks, optional `export` and blanks, `CLAUDE_CODE_OAUTH_TOKEN=`, then a bare, `'single'` or `"double"` quoted value and only blanks after it. The value must match `[A-Za-z0-9._~+/=-]{1,4096}`. That allowlist excludes `$`, backtick, backslash, whitespace and stray quotes, so nothing is ever expanded or guessed. The last assignment decides: malformed is `malformed`, empty is `absent`. Every other line is skipped. An environment value must match the same allowlist; if it does not, the state is `malformed` and the file is not tried.

## Law (S3), and why this is not a package

`agentLaunchAdmitted(agent, tokenState) -> bool` joins `design_docs/sketches/scheduleblock.ail`: codex and agy pass in any state; every other agent, unknown included, passes only on `env` or `file`. Contract: `ensures { result == (agent == "codex" || agent == "agy" || tokenState == "env" || tokenState == "file") }`. No state means "use the login". It is mirrored as `schedule.AgentLaunchAdmitted` in `host/schedule/block.go` and replayed by `TestScheduleBlockSketchDrift` (10 rows become 20). Calling it with `unread` first is how the code decides whether to look the token up at all. Checked on v1.0.0 (V10). Reading a file and starting a process are host effects (S2), so the rest stays in Go.

## Census: where the daemon, its children or launchd can start a claude

| Site | Can it start claude? | Here |
|---|---|---|
| Scheduler tick, host/daemon/surface_schedules.go:1047 | Yes: preset agent or `spec.Agent` | **Fixed**, M2a |
| `run-now` over HTTP, surface_schedules.go:1342 | Yes, same spawn function | **Fixed**, M2a |
| `POST /surface/episode-launch`, surface_episode_launch.go:332 | Yes | **Fixed**, M2b |
| ACP, episode_launch_acp.go:67, host/acp/client.go:126 | Yes, when the preset sets `protocol: acp` | **Covered**, AC13: `runACPEpisode` runs only inside `launchEpisode`, in the launcher process that `StartDetached` created with the extra environment, never in the daemon, and its child gets that process's environment minus the registry variables (V14) |
| Assistant engine, surface_app_assistant.go:1869 | Yes: `claude`, or last in `auto` | **Fixed**, M3 |
| Assistant CLI tools, surface_app_assistant.go:612 | Only `doctor`, which can probe a host with `--version` (doctor_hosts.go:117) | No: a version probe, not an agent run |
| CLI `schedule run-now`, cmd/ailang-worldd/schedule.go:426 | Yes, but it runs the launcher in the caller's shell, not the daemon | No: a terminal launch, unchanged by design |
| Operator runner worker, operator_launch.go:380, :514 | Yes; its environment is a fixed list with no token | **Known limit 1** |
| host/swarm, spec.go:55 | It could, but nothing imports it (V11) | No: not reachable |
| Connectors, host/connector/stdio.go:52 | Only if an operator configures claude as an MCP server command | No: the environment is an allowlist plus declared secrets, so declare the token there |
| App pages: docparse surface_app_runs.go:168, AgentQ surface_app_agentq.go:145 | No: fixed binaries; AgentQ runs read-only queries | No |
| App launch buttons, surface_app_launch.go | Only through the operator runner | Known limit 1 |
| UI feedback, review brief, auto GC, onboarding | No process start (V11). Feedback text only joins a scheduled task | No |
| Delivery, scheduler_delivery.go:618 | No: `gh` and git | No |
| Agent commands, host/broker/exec_long.go:587 | Only if a profile exposes claude; `HOME` is a private cache directory, so no file login is found | No |
| Model and AILANG effects, host/broker/handlers_model.go:74, handlers_ailang.go:673 | No: the pinned `ailang`, a private `HOME`, `PATH` of system directories only | No |
| Fleet mission driver, tools/launchd/mission-template.plist | Yes, but it is a separate launchd job | No: fleet-owned (D-WORLD-DRIVER-1) |

## Acceptance criteria (one mutant, one killing test each)

1. **AC1. The law and its mirror agree.** Mutant: the mirror admits `absent`. `TestScheduleBlockSketchDrift`.
2. **AC2. The parser accepts exactly the stated forms.** Mutant: a malformed last line falls back to an earlier good one. `TestParseClaudeToken`: bare, single, double, with and without `export`; `$`, backtick, backslash, inner space, unclosed quote, trailing text; last wins; empty is absent; neighbouring secrets skipped.
3. **AC3. File safety.** Mutant: the mode check is dropped. `TestClaudeTokenFileRules`: 0640 is insecure, a symlink to a 0600 file works, a symlink to a 0644 file is insecure, a directory, a FIFO and an oversized file are unreadable without hanging.
4. **AC4. Environment first, file fresh.** Mutant: the first file read is cached. `TestClaudeTokenLookupOrder`: a set environment never opens the file; with it unset, a rewritten file is seen by the next call.
5. **AC5. The token reaches the child process.** Mutant: `extraEnv` is dropped. `TestStartDetachedExtraEnv`: a real child sees the fixture value, it beats an inherited one, and registry variables stay scrubbed.
6. **AC6. A claude schedule without a token refuses and leaves nothing.** Mutant: the check moves after the task file. `TestSchedulerClaudeTokenAbsent`: no launch and no new file under `sessions/` or `launch/`; kind `claude_token` in `schedules.json`; breaker 0; `next_run` unchanged; no second log line on the next tick; adding the token makes the following tick launch. A store reopened on the same file still holds the `claude_token` block unchanged.
7. **AC7. A token refusal falls to the next preset.** Mutant: the refusal ends the loop. `TestSchedulerClaudeTokenFallback`: claude then codex launches codex. With `spec.Agent` = claude both are refused and the combined kind is `claude_token`.
8. **AC8. Codex and agy never look.** Mutant: the lookup runs for every agent. `TestCodexLaunchNeverReadsToken`: a lookup seam that fails the test, for a codex preset, an agy preset, and a claude preset with `--agent codex`; all launch with no extra environment.
9. **AC9. An unknown agent needs the token.** Mutant: unknown is treated as codex. `TestUnreadablePresetNeedsToken`: a preset that changed after its digest was taken, and one that does not decode, are refused without a token.
10. **AC10. HTTP launches refuse by name.** Mutant: the error goes to `approvalInternal` (500). `TestEpisodeLaunchClaudeTokenAbsent` and `TestRunNowClaudeTokenAbsent`: 409, the class, the variable, the file and the remedy; no task file.
11. **AC11. The value never leaks.** Mutant: the message includes the offending line. `TestClaudeTokenNeverAppears`: with a canary value, usable and then malformed, search the argv, task file, launch log, daemon log, response bodies and `schedules.json`. As a control, the same search finds the canary in `Env` on the usable run.
12. **AC12. The assistant carries or names it.** Mutant: the formatter's truncation applies. `TestAssistantClaudeToken`: a stub `claude` on a test `PATH` sees the token; without one the stub never runs, the note holds the whole remedy, and the reply is still `instant`. The codex stub gets no added token.
13. **AC13. An ACP claude's child sees the token.** Mutant: `StartWorkerStdio` drops `CLAUDE_CODE_OAUTH_TOKEN` from the child's environment. `TestRunACPEpisodeChildSeesToken` in cmd/ailang-worldd/episode_launch_acp_test.go: with a fixture token and a fixture registry key in the launcher's environment, `runACPEpisode` starts a real child that records its environment; the token is there and the registry key is not. The same table runs codex and agy: their child sees neither. Second mutant: the removal for other agents is dropped.

Test hygiene: `newApprovalRig` sets the lookup seam to a fixture, because its shared preset is a claude one (V12). No test may read the operator's real file.

## Files

| File | Change | Prod | Test |
|---|---|---|---|
| host/daemon/claude_token.go, claude_token_test.go (new) | lookup, parser, message, agent decision | 95 | 85 |
| host/schedule/block.go, block_test.go; design_docs/sketches/scheduleblock.ail | law and mirror | 21 | 6 |
| design_docs/semantic-laws.json:6; scripts/verify_ail.sh:418, :865 | bind the law; add its name and row count | 6 | — |
| host/daemon/daemon.go | lookup seam field | 4 | — |
| host/agentrun/agentrun.go, agentrun_test.go | `extraEnv` | 6 | 25 |
| host/daemon/surface_schedules.go, surface_schedules_test.go | tick, run-now, spawn | 42 | 95 |
| host/daemon/surface_episode_launch.go, surface_episode_launch_test.go; surface_approve_rig_test.go | check, `Env`, fixture | 22 | 38 |
| cmd/ailang-worldd/episode_launch_acp.go, episode_launch.go, host/acp/client.go; episode_launch_acp_test.go | AC13; drop the token for other agents | 15 | 35 |
| host/daemon/surface_app_assistant.go, surface_app_assistant_test.go | M3 | 16 | 40 |
| cmd/ailang-worldd/schedule.go:37; docs/QUICKSTART.md:2857 | name `claude_token` and its remedy | 8 | — |

## Milestones

- **M1 (≈ 225):** the law, its gates, the resolver and its tests, and the seam field. Nothing calls it yet. AC1 to AC4.
- **M2a (≈ 245):** `StartDetached`, `Env` and its hand-over in the default launcher, the rig fixture, the tick, `run-now`, the ACP test, the help text and QUICKSTART. AC5 to AC9, AC11, AC13, and AC10's `run-now` test.
- **M2b (≈ 45):** the `episode-launch` check. AC10's `episode-launch` test, and that response body joins AC11's search. Split off because the ACP test takes M2 to about 260.
- **M3 (≈ 65):** the assistant. AC12.

**Conflict surface.** Open PRs #1150, #1027 and #1028 touch none of these files (V13). No store, schema, plist or CLI change.

## Known limits

1. **Scope exception: the operator runner is not covered.** The ratified requirement is about claude agents the scheduler launches. Refusing every claude in the runner would break an attended, passkey-approved launch that works today with a login. It gets charter row 323h. Its worker environment is a fixed list without the token, so a claude it starts always uses the login, however the runner was started. It is attended, passkey-approved, and not installed on this machine (controller). Its paths come from its approved configuration, so a fix belongs in a row of its own before that runner is used with claude.
2. The launcher's git children inherit the token, as in a terminal launch today. An agent can also print its own environment into its transcript; the launcher scans only for the session token.
3. A daemon started by hand keeps the token its shell had. After a rotation, restart it. A revoked token fails with a 401 and does not fall back (controller M5).
4. A multi-line quoted value of another variable that contains a line shaped like our assignment would be read as ours.

## Rollout, and what stays attended

The change is live after an attended service upgrade. Before it, the tests prove that the token reaches a real child process, that the launcher forwards it to claude only (`TestLaunchChildEnvAllowlist`, existing), and that the tick, `run-now`, `episode-launch` and the assistant refuse claude without it. The controller proved that claude runs on the token alone. Still attended: the operator runs one real claude schedule from the upgraded service and compares two digests taken before and after it: `shasum -a 256 ~/.claude/.credentials.json`, and `security find-generic-password -s "Claude Code-credentials" -w | shasum -a 256`. Both must be equal; only the digests are kept. A keychain digest starting `e3b0c442` is the hash of empty input: the item was not read, and the check does not count. **Controller M3 and M5 did not measure the keychain, so the keychain half of the exit criterion is proven only by this attended run.** No live schedule uses claude today (controller M6), so the upgrade blocks nothing.

## Verification Log

- **Controller M1–M6, 2026-12-23.** M1: the installed plist's environment has one key, `PATH`. M2: the secrets file is regular, mode 0600, one `export …='…'` line, equal to the shell's value. M3: `claude -p` with an empty `HOME`, `PATH`, `USER` and the token: rc 0, no credentials file created. M4: the same without the token: rc 1, "Not logged in". M5: the real `HOME` with an invalid token: rc 1, 401, credentials file sha256 unchanged. M6: live schedules are codex and agy only; four claude presets could be scheduled. Not repeated here.
- **V1.** `sed -n 220,240p cmd/ailang-worldd/service.go` → with no environment argument the plist gets `{{"PATH", runnerSystemPath}}` (:234). The service call at :558 passes none.
- **V2.** `sed -n 124,165p host/childenv/childenv.go` → claude gets `CLAUDE_CODE_OAUTH_TOKEN` and `CLAUDE_CONFIG_DIR`, codex gets `CODEX_HOME`, agy nothing. `sed -n 583p cmd/ailang-worldd/episode_launch.go` → `launchChildEnv(os.Environ(), start.Agent, …)`. `run` reaches it in the same process (run_cmd.go:54, episode_preset.go:418).
- **V3 (empty, with control).** `grep -rn CLAUDE_CODE_OAUTH_TOKEN --include='*.go' host/daemon host/agentrun host/schedule` → nothing. Control: the same grep on host/childenv/childenv.go → :124, :128.
- **V4.** `cat host/agentrun/agentrun.go` → `StartDetached` (:51) sets `childenv.Scrubbed(enrichDetachedPath(os.Environ()))` and takes no extra environment. ACP: `StartWorkerStdio` (:31) passes the whole scrubbed parent environment.
- **V5.** `sed -n 1005,1085p host/daemon/surface_schedules.go` and host/schedule/store.go → the memory gate runs before the candidate loop and blocks the whole schedule; allowance and exec profile refusals `continue` to the next candidate. A spawn error calls `RecordFinish(… false …)`, which feeds the breaker (store.go:602); refusals call `recordScheduleBlock`. With fallbacks the kind is the literal `"allowance"`. `NextRunAtUnix` is recomputed in `RecordStartWithPreset`, not in `SetBlocked` (:181) or `RecordSkip` (:553). `SetBlocked` returns false on an unchanged kind and detail.
- **V6.** `sed -n 403,520p host/daemon/surface_schedules.go` → `MkdirAll` and `CreateTemp` come before the launcher; `--agent` is taken from `spec.Agent` for any preset. `surfaceScheduleItem.Blocked` is served as `blocked`; `schedule list` prints kind and detail (cmd/ailang-worldd/schedule.go:164).
- **V7.** `sed -n 372,382p cmd/ailang-worldd/episode_preset.go` → an allowance mint carries the digest of the preset the launcher read. `sed -n 404p host/approval/allowance.go` → a different digest is `ErrAllowancePresetMismatch`. `run` adds `--from-allowance` unless `--prompt` is given, and the daemon never gives it.
- **V8, V9.** `sed -n 1851,1965p host/daemon/surface_app_assistant.go` → `claude -p … --no-session-persistence --tools ""` with the daemon's environment; `auto` tries claude last in both orders; "401", "not logged in" and "unauthorized" become "auth expired (run claude login)"; other errors are cut to 100 runes. Connector secrets: `sed -n 331,370p host/connector/config.go` → `EvalSymlinks`, regular file, mode exactly 0600.
- **V10.** Throwaway `design_docs/sketches/tmp321.ail` on `~/.pinned-ailang/v1.0.0/ailang` (32083c8), after `ailang prompt`: `check` → "No errors found!"; `test` → "11 tests: 11 passed, 0 failed, 0 skipped" (10 rows, 1 property); `ai-check` → outcome verified, verified 1, counterexample 0, skipped 0, errors 0. Control, body also admitting `absent`: `test` → 2 failed; `ai-check` → counterexample 1. File deleted.
- **V11 (empty, with controls).** `grep -rln 'host/swarm"' --include='*.go' .` → nothing; control `host/agentrun"` → eight non-test files. `grep -nE 'episodeLauncher|toolprobe\.|agentrun\.|exec\.Command'` on surface_ui_feedback.go, scheduler_present.go, auto_gc.go and surface_onboarding_actions.go → nothing; control on surface_episode_launch.go and scheduler_delivery.go → :58, :332 and :618. Every other row: `grep -rnE 'exec\.Command|toolprobe\.|StartWorker|StartDetached' --include='*.go' host cmd`, each hit read at the cited line.
- **V12, V13.** `sed -n 18,45p host/daemon/surface_episode_launch_test.go` → the shared `demo-preset` has `"agent": "claude"`. `grep -rn 'func TestMain' host/daemon` → nothing; control in cmd/ailang-worldd → main_test.go:30. **V13.** `gh pr list --state open --json number,title,files` → #1150 host/surfacepage; #1028 website; #1027 design docs and charter.
- **V14 (ACP chain).** `grep -rnE '(runACPEpisode|launchEpisode|StartStdio)\(' --include='*.go' cmd host | grep -v _test.go` → `runACPEpisode` is called only at episode_launch.go:609, inside `launchEpisode` (:277); `launchEpisode` only at episode_launch.go:272 (`episode launch`) and episode_preset.go:418 (after the mint); `StartStdio` only at episode_launch_acp.go:187 and in the unimported host/swarm (runner.go:176). The daemon execs its own binary with `run …` (surface_schedules.go:480, surface_episode_launch.go:318) through `StartDetached` (:58); `run` reaches :418 in that process (V2). host/acp/client.go:126 calls `StartWorkerStdio`, which sets `childenv.Scrubbed(os.Environ())` (agentrun.go:33); `Scrubbed` (childenv.go:51) removes only the four `RegistryVariables` (:32). The launcher never changes its environment: `grep -rnE 'syscall\.Exec\(|os\.(Setenv|Unsetenv|Clearenv)\(' --include='*.go' cmd host | grep -v _test.go` → nothing; control, the same `os.` pattern on `_test.go` files → main_test.go:31 and others. Controller, throwaway test: `StartStdio` with a fixture token and registry key; the real child saw the token and not the key. Not repeated here.
- **V15 (kind consumers).** `grep -rnE '"allowance"|Blocked\.Kind|blocked\.kind' --include='*.go' --include='*.js' --include='*.mjs' host cmd scripts integrations | grep -v _test` → on block kinds: the comparison store.go:194, the writers surface_schedules.go:1035 and :1070, and the display schedule.go:164; every other hit is the `allowance` command word. The only branch on a kind is `awaiting_review` (surface_schedules.go:692) plus `paused`, `event` and `not_due` (:677). `sed -n 111,158p host/schedule/store.go` → loading checks the file's schema string only; a kind is a plain string. `grep -c allowance design_docs/sketches/scheduleblock.ail` → 0 (control `blockChanged` → 1).
- **V16 (runner).** `ailang-worldd service runner status` on this machine → "runner file is absent or inaccessible"; no runner job in the LaunchAgents directory (control: the daemon's job is there). It is a separate launchd job (`runnerLabel`, operator_service.go:22), not a child of the daemon.

## Quorum log

- **Round 1 on r1:** rejected 3 of 3 present (codex:gpt-6.3-astra, oc-glm-5-4, oc-kimi-k3-1-pro), gemini-4-neon absent (unreachable).
- **ACP** (oc-glm-5-4, oc-kimi-k3-1-pro): "covered" was asserted, not shown. Cure: the chain in the census and V14, and AC13 with its mutant; M2 split into M2a and M2b.
- **Keychain** (codex:gpt-6.3-astra): the exit says byte-identical, the rollout compared a modification date. Cure: sha256 of the file and of the keychain secret, and a plain statement that only the attended run proves the keychain half.
- **Round 2 on r2:** rejected 3 of 3 present (same three), gemini-4-neon absent (unreachable). Each objection carried a concrete fix and none disputed the direction, so r3 applies the fixes as written, without a third round.
- **ACP for other agents** (codex:gpt-6.3-astra): a token already in the environment reaches a codex or agy ACP worker. Fix: remove it by effective agent; AC13 covers all three.
- **Kind consumers** (oc-glm-5-4): readers of the block kind were not listed. Fix: V15, the reopen check in AC6, and the reason for the different mode rule.
- **Operator runner** (oc-kimi-k3-1-pro): the title and rollout claimed every path. Fix: the reviewer's second option, a named scope exception, a narrower title and rollout, and V16.
