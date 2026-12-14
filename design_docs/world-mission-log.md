# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 516 — 2026-12-11 — row 273 `w-agent-messages-read-and-draft` S2e2 LANDED (PR #968): the messages transport projects only the allowlisted fields, wraps title and read payload as untrusted text, counts payload bytes before redaction and redacts every emitted string; E38 re-baselines the sprint cap to 2,470 after S2e2 crossed 1,500; judge sonnet PASS 90, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) finished S2e.
- S2e2 replaces S2e1's two-field internal result with the plan's full allowlist. Fields come in a fixed order: `id`, `to_inbox`, `from_agent_claimed`, `status`, `created_at`, `correlation_id`, `message_type`, `category`, `payload_bytes`, `title`, and `payload` on read only.
- Title and the read payload are single-key `{"untrusted_text":…}` objects, even when empty.
- `payload_bytes` counts the decoded UTF-8 bytes before redaction. Every emitted string is redacted after the authority check.
- A present non-string allowlisted field makes a row malformed. A malformed read is a store error. A malformed list row is dropped and counted while there is room to emit. Matching rows past the limit are not decoded or counted.
- The E36(a) witness now guards the production default runner against an overflowing, blocking child.
- Content reads still refuse at the S1 preflight, and nothing is live until an attended daemon restart.

**Pick:** row 273 Phase 3 S2e2. That was 515's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged. `mission_decisions.sh --check`: 134 rows valid.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN, kill switch absent (`mission-world.disabled`).
  - Directives: #845 had 0 allowlisted comments of 33. Neither watermark file exists (`mission-845-last-seen` absent), so the whole issue was read.
  - Step 6a: 0 crash and 0 transcript notices on #845/#752 (control 107:4 ok).
  - Inbox: one unread `mission-world` row, from `cli`, about a `credentials.db.writer.lock` busy-wait under concurrent episodes. It is already filed as queue row 301 by `814c14e8` (#967). One `controlplane` drift notice is the driver's own (source clone 53 behind; this fire ran pinned).
  - No rotation was due (#845 was created 2026-12-07), so there was no external-issue sweep.
- **Gate 1:** local dev = origin/dev = `814c14e8`. No open PRs. All 14 skill files at the resolved symlink, and all 14 in the pin, match origin.
  - Dev CI on `814c14e8` was green: CI success, check-runs 4, none not-green.
  - Two commits had landed since 515's record (`dce7dfd2` agentq app, `814c14e8` rows 301/302). Neither touches Go code, so the S2 base is equivalent to `0ea60a90`.
- **Already-landed check:** no S2e2 commit on origin/dev. **Orphan traces:** none. `plan-1` still holds 513's archived E33 residue.

**Routing evidence:** base=`814c14e886738eced9663ef147b97b206d2c4691`@2026-12-11T14:09:52Z (Gate 1; the Gate 3 snap at 14:11:51Z matched); Gate 3b target `a4c5a8955e2a243e39ae6583230997492d23d244`@2026-12-11T15:34:11Z (this iteration's own merge); Gate 4 base=`a4c5a8955e2a243e39ae6583230997492d23d244`@2026-12-11T16:10:59Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. No designer or planner, because the doc and the plan exist.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on branch `sprint/world-iter516-row273-s2e2` at `814c14e8`.
  - Probe rc 0. Directive `/tmp/codex_directive_iter516_s2e2.txt`, with delivery asserted and stdin closed. It quoted the S2e paragraph 2, E18, E33/E34(c), E36(a) and the E37 carry-forwards verbatim, and decided both carry-forwards.
  - rc 0 in about 8 minutes (14:13:51Z → 14:22:11Z), **104,514 tok**, `STATUS: CAP-EXCEEDED` (188 own lines, sprint 1,505).
  - Snapshot `.snap/S2e2` matched the tree and its manifest by sha256, and was moved to `~/.ailang/state/world-iter516/snap`.
- **Evaluator r1:** Agent `sonnet`, foreground, slot `judge-1` at `2b4636cc`: 65,773 tok, 17 tool calls, 188 s, **PASS 90**, 0 blocking. It returned an amendment-compliance table with every binding item compliant, as 515's friction 1 asked.
- Generator ≠ judge holds (codex executor, Anthropic judge). There was no round 2, because no controller code commit followed the judge. The follow-up plan commit `173905d6` is documentation only.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (104,514 tok) · evaluator Agent `sonnet` (65,773 tok).
- **Metered:** $0.
- **Operator's standing request met:** the executor ran on its routing-table lane (a `provider:model` role, so the codex recipe rather than the Agent tool), and the evaluator was spawned with the Agent tool. No role failed to spawn.

**What landed (PR #968; merge `a4c5a895`):**
- **`f897ce67` (executor) — S2e2.**
  - `host/connector/messages_read.go`: the `messageOutput` struct carries the full allowlist in fixed order, with an `untrustedMessageText` wrapper and an `omitempty` pointer for the read-only payload. `project` decodes nine optional string fields from the exact-key row map. A present non-string field, including `null`, returns not-ok. It counts `payload_bytes` with `len`, redacts every emitted field (the list payload is never emitted), and attaches the payload only for read.
  - **Tests:** `TestMessagesOutputAllowlist` (`fat_row.json`: the 12 measured keys plus `correlation_id` and the forbidden extras, payload `é界` = 5 bytes and 2 runes, per-field non-string rows, the late malformed row), `TestMessagesBodiesWrappedUntrusted` (`injection_body.json`, one-key wrappers on read title, read payload and list title), `TestMessagesContentFieldsRedacted` (E18), and `TestDefaultMessagesRunnerBoundsOverflow` (E36(a), in `ailang_messages_test.go`).
  - **Migration:** the positive expected strings of nine S2e1 rows changed to the full projection. The judge confirmed that no raw input, refusal row, error, drop count or limit changed.
  - **Size:** **188** own changed lines against the 250 checkpoint cap (`git diff --numstat 814c14e8 f897ce67`: +52/−12, +94/−10, +18/−0, +1, +1; allocation 158). The sprint total is **1,505**, which crosses the 1,500 cap by 5.
- **`2b4636cc` (controller, plan):** the S2e2 result and **E38**. **`173905d6` (controller, plan):** judge r1 recorded, with its NB1 and NB2 wording folded in and NB3 carried to S2f1.

**E38 (binding; the E34(b) cap amendment, judged this iteration):** S2e2, not S2f1, is the first crossing.
- **Option (i):** the sprint cap is re-baselined to **2,470**. The remaining allocations with margin are S2f1 163 (135 plus about 28 for E37's rows), S2f2 168, S2g1 201, S2g2 247 and S2h 185, which projects to 2,469.
- The per-checkpoint 250 cap is unchanged, and the stop rule applies again at 2,470.
- **Option (ii)** (S2h into S3) was rejected. It cannot cure a crossing that has already happened at 1,505. S2h's real gate is D-WORLD-148 either way.
- The judge re-derived every number and ruled (i) correct. It noted 1 line of slack, so a further judged amendment is likely.

**Judge (sonnet) r1 PASS 90 on `2b4636cc`:** 31 mutations, 24 of them valid, all killed. That includes M10, M10-CLAIM, both M10-SIZE forms, skipped `Redact` on each of title, from_agent, correlation_id, payload and `to_inbox`, M12, DROP-CATEGORY, null-as-empty, the dropped read payload, the late-row bound, E36-M18 and E36-M13.
- **Non-blocking:** NB1 (E38 slack) and NB2 (S2h 168 vs 185) were folded into E38. NB3 (`payload_bytes` counts decoded bytes, so invalid UTF-8 becomes U+FFFD, unpinned) goes to S2f1 beside the payload cap. NB4–NB6 need no action (wrapper key order is pinned by exact strings, the E36 witness takes 10 s only under a mutant, and strict list `payload` decoding follows E37(1)).
- **The executor's own mutation report** (18 mutants) agreed. Its sole killers were M10-SIZE (redacted), the four E18 arms, LATE, E36-M18 and E36-M13.
- **Controller reproduction** (outside the sandbox, `go test ./host/connector ./host/toolprobe`, each file restored byte-identical): E36-M18 (the default runner on the unbounded `toolprobe.OutputEnv`) and E36-M13 (the overflow `cancel` dropped) each fail **only** `TestDefaultMessagesRunnerBoundsOverflow`. Skipping `Redact` on the read payload fails only `TestMessagesContentFieldsRedacted`.

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter516/run-scratch/outside-s2.sh`, sha256 `fb118fb9…`: 515's runner re-pinned to `814c14e8`, plus `named-s2e2` and `named-s2e1-base` legs; isolated state per leg):
- **Base `814c14e8`** (pristine `base-1`): named-base 60, named-s2e1-base 165, connector 261, race-connector 261, toolprobe 5, connector-consumers 7, projection 160; compile, vet, vet-linux and census-scan rc 0.
- **Candidate `f897ce67`:** named-base 60, named-s2e2 181 (all 29 top-level names PASS), connector 277, race-connector 277, toolprobe 5, connector-consumers 7, projection 160, broker subprocess guard (`flake-start`) 3; compile, vet, vet-linux, fmt and census-scan rc 0.
- **Final tree `173905d6`:** whole `host/verifygate` rc 0 (169 PASS, 352 s); whole `go test -p 2 ./...` rc 0, **9,976 PASS / 91 skip / 0 fail** in 1,249 s (load about 8).

**Gate 3b:** PR #968 CI on head `173905d6` attempt 1 was **3/4**. `go host build + test gate` (job 150062948894) failed on `TestOperatorWorktreeWindow/ref_changed` in `cmd/ailang-worldd`, a package this diff does not touch.
- That test is recorded as flaky in the log archive (it passes alone at base and head), and it passed in the controller's whole run.
- A controller re-run with `-count=3` passed at both base `814c14e8` and candidate `173905d6`.
- `gh run rerun --failed` on run 48807841664: **4/4** (verify 150076192898, real-binary 150076190342, host 150076113584, race 150076116336). It was `MERGEABLE CLEAN` with base still `814c14e8`, so I merged with `--match-head-commit`, giving `a4c5a895`. The merge tree is byte-identical to `173905d6` (an empty `git diff --stat`).

**Dev CI on `a4c5a895`** (run 48815003256), with a run confirmed to exist for the merge SHA before polling:
- **Attempt 1 was 2/4.**
  - `go host build + test gate` failed on `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (teardown `Status:abandoned`, PGID 74504). That is queue row 299's known flake.
  - `go real AILANG binary gate` failed on `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, the runner's existing `flake-worldd` leg.
  - This diff touches neither package. The controller's `flake-exec` and `flake-worldd` legs were rc 0 at base `814c14e8` (3 and 1 PASS) and at head `173905d6` (3 and 1 PASS), and the whole run passed both.
- `gh run rerun --failed` gave **4/4 at attempt 2** (host 150100464447, real-binary 150100465304, race 150100467119, verify 150100468976) → **LANDED**.

**Ruled out:**
- Trimming S2e2 to fit under 1,500. The directive forbade trimming witnesses, and E34(b) exists for exactly this crossing.
- Option (ii) of E34(b), for the reasons in E38(c).
- Treating the PR's `TestOperatorWorktreeWindow` red as this diff's. The package is untouched, the test passes 3/3 at base and head, and it is a recorded flake.
- Taking the judge's mutation claims on trust. The controller reproduced the three E36 and redaction kills first-party.
- A round-2 judge. No controller code commit followed round 1.

**Frictions:**
1. **The executor's CAP-EXCEEDED was foreseeable from E36(c)'s own arithmetic.** 1,317 + 158 left 25 lines of room for a checkpoint whose history overshoots by about 30. The directive's "finish and mark CAP-EXCEEDED" instruction is what kept the run useful. A stop-before-crossing would have discarded 8 minutes of correct work and forced the same amendment anyway.
2. **Three distinct known flakes cost two re-runs.** The PR hit `TestOperatorWorktreeWindow/ref_changed`. Dev hit row 299 `TestDaemonBindsExecLongAndShutsItDown/shutdown` together with `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`. All three are in packages this diff does not touch, and all pass locally at base and head. Row 266 and row 299 already track the class.

**Process fix:** none in the shared skill. Friction 1 is World-local: when a checkpoint's allocation leaves less sprint room than the recent overshoot, the directive says "finish and report CAP-EXCEEDED" and the controller drafts the judged cap amendment in the same iteration. That is what happened here.

**Bar-moving check (Gate 5 2c):** the last three landings (514 S2d2, 515 S2e1, 516 S2e2) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (20 rows, 20 tagged).

**Next:** row 273 Phase 3 **S2f1 executor run** (codex): E37's miss classifier on the last non-empty stderr line past the advisory preamble, the four miss fixtures, the preamble and near-miss rows, the overflowed-stderr indistinguishability witness, the payload byte cap, and judge NB3 (decoded-byte count for invalid UTF-8). Allocation 163, checkpoint cap 250, sprint cap 2,470 (E38).
- Then S2f2, S2g1 and S2g2. A further crossing of 2,470 needs a new judged amendment.
- S2h and any live named-read grant wait on **D-WORLD-148**.
- Then the row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. Row 300 needs a measurement first. Rows 266, 297, 298 and 299 are hygiene under rule (d).
- S1 and S2 go live only with an attended daemon restart.

## 517 — 2026-12-11 — row 273 `w-agent-messages-read-and-draft` S2f1 LANDED (PR #970): read misses past the advisory preamble now return the same refusal as a foreign row, and an authorized read payload over 64 KiB is refused; judge sonnet PASS 82, 0 blocking; E39 binds the effective-id oracle and the per-arm witness gaps to S2f2 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) finished S2f1.
- A `read_message` failure now returns `MessageNotInGrantedInbox`, the same bare sentinel and text a foreign row returns, when every one of these holds:
  - the CLI exited with status 1 and wrote no stdout;
  - the last stderr line is one of rc.5's four exact miss forms for the id;
  - every earlier stderr line carries the Go `log` prefix (E37).
- The four forms follow rc.5's own `resolveMessageID` split. Below 36 characters: `no message found with prefix '<id>'` and `ambiguous prefix '<id>' …`. At 36 or more: `message not found` and `inbox message not found: <id>`.
- Every other failure stays the bare `MessagesStoreUnavailable`, and stderr is never attached. That includes exit 2, output plus error, a timeout or signal, near-miss text, a non-log preamble, an overflowed stderr, and any list or inbox failure.
- An authorized read whose decoded payload exceeds 65,536 bytes is refused as the new `MessageTooLarge`, after the `to_inbox` check. Lists are unchanged.
- NB3 is pinned: bytes are counted on the decoded string, so each invalid UTF-8 byte counts as U+FFFD (3 bytes).
- All of this is still behind the S1 content refusal at `Gateway.Call`. Nothing is live until S2g and an attended daemon restart.

**Pick:** row 273 Phase 3 S2f1. That was 516's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged. `mission_decisions.sh --check`: 134 rows valid.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN, kill switch absent (`mission-world.disabled`).
  - Directives: #845 had 0 allowlisted comments of 34. `mission-845-last-seen` is absent, so the whole issue was read.
  - Step 6a: 0 crash and 0 transcript notices on #845/#752 (control 107:4 ok).
  - Inbox: no unread `mission-world` messages.
  - No rotation was due (#845 was created 2026-12-07), so there was no external-issue sweep.
- **Gate 1:** local dev was 6 behind origin and was fast-forwarded (`git pull --ff-only`). Afterwards local dev = origin/dev = `bece5f12`. No open PRs.
  - All 14 skill files at the resolved symlink match origin.
  - Dev CI on `bece5f12`: CI success, check-runs 4, none not-green.
  - The only merges since 515's record were this loop's own (#968, #969), so no attended merges needed mapping.
- **Already-landed check:** no S2f1 commit on origin/dev. **Orphan traces:** none. `plan-1` still holds 513's archived E33 residue.
- **Premise check (controller, before the directive):** I read the four miss strings and the advisory prefix in the pinned `v1.0.0-rc.5` source, under `bash -c` because the zsh `$T:cmd` modifier ate the first attempt.
  - Short forms: `internal/messaging/inbox.go:532/536` and `internal/storage/firestore/messaging_inbox.go:201/205`.
  - Local full-ID form: `cmd/ailang/messages_crud.go`, the `msg == nil` branch.
  - Firestore full-ID form: `notfound.go` `ErrMessageNotFound`, wrapped `%w: %s`.
  - The id-length split: `cmd/ailang/messages_util.go:199`.
  - The advisory prefix: `internal/observatory/health.go:72/74`, which uses `log.Printf` with standard flags.
  - The planner's E33 trial accepted a bare `message not found`, which rc.5 never prints, so the directive warned the executor off it.

**Routing evidence:** base=`bece5f129dc7c76ccc20dd3b248356c19e13e9ae`@2026-12-11T18:09:43Z (Gate 1; the Gate 3 snap at 18:11:59Z matched); Gate 3b target `e988b115d84d3a4fca629ca4cee966d865e06d4e` (this iteration's own merge); Gate 4 base=`e988b115d84d3a4fca629ca4cee966d865e06d4e`@2026-12-11T18:48:00Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. No designer or planner, because the doc and the plan exist.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on branch `sprint/world-iter517-row273-s2f1` at `bece5f12`.
  - The first probe, run from `/tmp`, returned rc 1 with `Not inside a trusted directory and --skip-git-repo-check was not specified`. That was an instrument error, not a lane failure. Re-run from the slot, the probe returned rc 0 and `ok`.
  - Directive `/tmp/codex_directive_iter517_s2f1.txt` (22,454 B), with delivery asserted and stdin closed.
  - rc 0 in about 8 minutes (18:13:58Z → 18:22:03Z), **97,681 tok**, `STATUS: COMPLETE`.
  - Snapshot `.snap/S2f1` matched the tree and its manifest by sha256. It was moved to `~/.ailang/state/world-iter517/snap` and removed from the tree before any leg ran.
- **Evaluator r1:** Agent `sonnet`, foreground, slot `judge-1` at `430dbe9d`: 87,063 tok, 22 tool calls, 274 s, **PASS 82**, 0 blocking. It returned the amendment-compliance table and its own 42-mutant ledger, and left the tree clean.
- Generator ≠ judge holds (codex executor, Anthropic judge). There was no round 2, because no controller code commit followed the judge. The follow-up plan commit `6c8713a9` is documentation only.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (97,681 tok) · evaluator Agent `sonnet` (87,063 tok).
- **Metered:** $0.
- **Operator's standing request met:** the executor ran on its routing-table lane (a `provider:model` role, so the codex recipe rather than the Agent tool), and the evaluator was spawned with the Agent tool. No role failed to spawn.

**What landed (PR #970; merge `e988b115`):**
- **`430dbe9d` (executor) — S2f1.**
  - `host/connector/ailang_messages.go` (+7/−3): `messagesCLIError.hasStdout`, set in `runMessagesProbe`. The `read_message` arm of the error branch calls `readMessageMiss`.
  - `host/connector/messages_read.go` (+39/−0): `MessageTooLarge`, `maxMessagePayload = 64 << 10`, the log-prefix regexp, and `readMessageMiss` (`errors.As` to `*messagesCLIError`, an `ExitCode() == 1` cause, no stdout, exactly one terminator, no `\r` or trailing blanks, log-prefixed earlier lines, the exact last line by id length). The cap check follows the projection in `readMessageOutput`.
  - **Tests** (`messages_read_test.go` +180):
    - `TestReadMessageRefusalIndistinguishable`: foreign, plus the four fixtures, each plain and with a synthetic six-line advisory, plus two process rows through the production runner.
    - `TestMessagesReadStoreFailure`: 14 near-miss stderr rows; timeout, cancel, signal and exit 0; a non-CLI error; malformed JSON; output plus error on the seam and in a process; the list miss; exit 2 in a process; and the E37(c) overflowing-stderr process row.
    - `TestMessagesReadPayloadCap`: 65,536, 65,537, 21,846 × U+754C, 70 KiB, both NB3 rows, foreign before size, and the 70 KiB list row.
  - **Fixtures:** `absent_id.err`, `ambiguous_prefix.err`, `absent_full_local.err`, `absent_full_gcp.err`.
  - **Size:** **233** own changed lines against the 250 cap (`git diff --numstat bece5f12 430dbe9d`), 70 over the 163 allocation. The sprint total is **1,738 of 2,470**.
- **`6c8713a9` (controller, plan):** the S2f1 result and **E39**.

**E39 (binding, S2f2):**
- (a) **Effective id (judge NB1).** The classifier reads raw `args["id"]`, while the argv uses the trimming `stringArg`. A padded id is therefore generic when absent but a refusal when foreign. That is an absent/foreign oracle, unreachable while S1 holds. My directive's `args["id"].(string)` wording caused it. S2f2 derives the id once, uses it for the argv and the classifier, and adds a padded-id row.
- (b) **Per-arm exactness (NB2).** Add different-id rows for the ambiguous and gcp arms, trailing-text rows for the ambiguous, local and gcp forms, and 35- and 36-byte boundary rows.
- (c) **Preamble shape (NB3).** Add near-miss rows for the regex anchor, the space after the time, digit counts and an in-line `\r`, if they fit; otherwise S2g1.
- (d) **NB5.** Correct the test comment: E37's 707 bytes included the miss line, so the real preamble is about 650 bytes.
- (e) **Sizing.** The projection is 2,539 at allocation, so S2h crosses 2,470. A judged cap amendment is due before S2h, or earlier if S2f2 and S2g1 together overshoot by more than 116 lines.

**Judge (sonnet) r1 PASS 82 on `430dbe9d`:** 42 of its own mutants. It killed all four arm drops, the short-absent id binding, `len < 37`, both stdout conditions, three exit-status variants, the terminator, the trailing-blank checks, `errors.As`, the preamble loop, last-line selection, both M9-LEAK forms, both M9-LIST forms, and every cap mutant (`>=`, ±1, removed, wrong sentinel, truncate, before-authority, rune count, raw-JSON length).
- **Real witness gaps that survived:** id-ambiguous, id-gcp, gcp-suffix, ambiguous-suffix, `len < 35`.
- **Minor survivors:** the preamble `\r`, the regex anchor, the regex trailing space, digit counts.
- **Equivalent:** `stderr == nil`. **Untested:** typed-nil `cli`.
- It confirmed production is correct on every survivor input. Rubric: 27/30, 22/30, 15/15, 9/10, 9/15.
- **The executor's own mutation report** (24 mutants, all killed, restores verified) agreed wherever the two overlapped. It did not try per-arm id binding or the length boundary, because my directive's mutant list named neither (judge NB6).
- **Controller reproduction** (outside the sandbox, whole `./host/connector`, file restored byte-identical each time):
  - Dropping the E37 prefix check fails only `TestMessagesReadStoreFailure`.
  - Cap `>` → `>=` fails only `TestMessagesReadPayloadCap`.
  - Ignoring the id in the gcp full-ID arm **survived**. I measured that before the judge ran and did not tell the judge, so its id-gcp survivor is an independent second reading.

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter517/run-scratch/outside-s2.sh`, sha256 `4fdb8a0e…`: 516's runner re-pinned to `bece5f12`, plus `named-s2e2-base` and `named-s2f1` legs; isolated state per leg):
- **Base `bece5f12`** (pristine `base-1`): named-base 60, named-s2e2-base 181, connector 277, race-connector 277, toolprobe 5, connector-consumers 7, projection 160; compile, vet and vet-linux rc 0.
- **Candidate `430dbe9d` tree:** named-base 60, named-s2f1 227 (all 32 top-level names PASS), connector 323, race-connector 323, toolprobe 5, connector-consumers 7, projection 160; compile, vet, vet-linux, fmt and census-scan rc 0.
- **Final tree `6c8713a9`:** whole `host/verifygate` rc 0 (169 PASS, 1 skip, 198 s). `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential` ok. Whole `go test -p 2 ./...` rc 0, **10,022 PASS / 91 skip / 0 fail** in 804 s.

**Gate 3b:** PR #970 CI on head `6c8713a9` (run 48847881256) was **4/4 at attempt 1**. The PR was `MERGEABLE CLEAN` with its base still `bece5f12`, so I merged with `--match-head-commit`, giving `e988b115`. The merge tree is byte-identical to `6c8713a9` (an empty `git diff --stat`).

**Dev CI on `e988b115`** (run 48851173374), with a run confirmed to exist for the merge SHA before polling: **4/4 at attempt 1** (verify 150216700066, host 150216700220, race 150216699520, real-binary 150216700021; check-runs 4, none not-green) → **LANDED**.

**Ruled out:**
- Fixing the judge's witness gaps in a controller round 2 this iteration. None of them is a production defect (the judge confirmed production behaviour on every survivor input). The id rows belong with S2f2's effective-id work, which changes the same lines, and a round-2 judge would have cost a second evaluation for test-only rows.
- Reading NB1 as a reason to block. The oracle needs content reads, which S1 still refuses at `Gateway.Call`, and E33 already gives "read needs a valid string ID" to S2f2.
- Treating the first codex probe's rc 1 as a dead lane. It ran from `/tmp`, which codex does not trust. The same probe from the slot returned rc 0.

**Frictions:**
1. **My directive introduced NB1.** Decision A said `id := args["id"].(string)`, while the plan says "the effective ID" and the argv builder trims. In the directive I quoted the classifier's inputs from the decoder's side (S2e1 reads `args["inbox"]` raw, correctly, because the authority comparison must not trim) and did not check the argv side. Rule: when a directive names an input for a comparison against a CLI's echo, name the same derivation the argv uses.
2. **My directive's mutant list missed per-arm id binding and the length boundary,** so the executor reported "all killed" over a list that could not see the gaps (judge NB6). The judge's own-mutant instruction ("one per distinct condition and per match arm, each arm's form AND each arm's id binding separately") is what found them. Rule: an executor mutant list for a multi-arm matcher names one mutant per arm per bound value, not one per matcher.

**Process fix:** none in the shared skill. Both frictions are World-local directive-writing rules, recorded here for the next S2 directive.

**Bar-moving check (Gate 5 2c):** the last three landings (515 S2e1, 516 S2e2, 517 S2f1) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (20 rows, 20 tagged).

**Next:** row 273 Phase 3 **S2f2 executor run** (codex).
- Plan scope: effective read key and inbox/ID validation, limit conversion, and the exact list, peek and discovery argv witnesses.
- Plus E39(a)–(d): one effective id for the argv and the classifier with a padded-id row, per-arm id and suffix rows, 35- and 36-byte rows, preamble near-misses if they fit, and the 707-byte comment.
- Allocation 168 + about 25, checkpoint cap 250, sprint cap 2,470.
- Then S2g1 and S2g2. A judged cap amendment is due before S2h (projection 2,539).
- S2h and any live named-read grant wait on **D-WORLD-148**.
- Then the row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. Row 300 needs a measurement first. Rows 266, 297–299, 301 and 302 are hygiene under rule (d).
- S1 and S2 go live only with an attended daemon restart.

## 518 — 2026-12-12 — row 273 `w-agent-messages-read-and-draft` S2f2 LANDED (PR #972): read-tool arguments are validated as sent, one effective id feeds both the argv and the miss classifier, one bounded limit conversion, exact list/peek/discovery argv; judge sonnet PASS 87, 0 blocking; E40 binds three witness gaps to S2g1 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) finished S2f2, which closes S2f.
- **Key allowlist.** `list_messages`, `read_message` and `list_inboxes` refuse any key outside `ReadArgAllowed`.
- **Inbox.** The content tools require the inbox exactly as sent: a typed string, then a safe token, then `InboxNameOk`. Nothing is trimmed or coerced, so an exact NBSP name stays valid.
- **Id.** `read_message` requires a typed id with no Unicode whitespace.
- **Refusals.** Every refusal is a typed `MessagesArgumentsRefused` with zero runner calls.
- **Limit.** One limit conversion (`messagesListLimit`) feeds both the argv and the list output, bounded before narrowing.
- **Argv shapes.** List always names `--inbox`. Read is the exact peek slice. Discovery is exactly `messages inboxes --json`.
- **Classifier.** It reads the id from the argv that ran (E39(a)).
- **Not live yet.** Everything is still behind the S1 content refusal at `Gateway.Call`. Nothing is live until S2g and an attended daemon restart.

**Pick:** row 273 Phase 3 S2f2. That was 517's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged. `mission_decisions.sh --check`: 134 rows valid.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN, and the kill switch (`mission-world.disabled`) was absent.
  - Directives: #845 had 0 allowlisted comments out of 36. `mission-845-last-seen` is absent, so the whole issue was read.
  - Step 6a: 0 crash and 0 transcript notices on #845/#752 (control 107:4 ok).
  - Inbox: 3 unread `mission-world` messages, all fleet `harness-resolved` replies (2026-12-11 21:03Z).
    - `skill:idle-record-barred-on-degraded-no-pick-fire` (D-FLEET-45 = B, `4c791a908`) closes queue row **263**, now tagged RESOLVED.
    - `disk-full:rig-data-volume` (`74c1768e5`) and `messaging:pubsub-notify-wrong-project` (D-FLEET-53 = A) have no queue row. They were acknowledged only.
    - All three were marked read after the record.
  - No rotation was due: #845 was created 2026-12-07T07:13Z, after Monday 07:00 local, and has 36 comments.
- **Gate 1:**
  - Local dev = origin/dev = `eafd11fe`. No open PRs.
  - All 14 skill files at the resolved symlink match origin.
  - Dev CI on `eafd11fe`: check-runs 4, none not-green.
- **Already-landed check:** no S2f2 commit on origin/dev.
- **Orphan traces:** none. The slots held only 517's landed branches.
- **Premise check (controller, before the directive):** I read `messagesArgv`, `stringArg`, `intArg`, `InboxNameOk`, `validateMessagesDraftInbox` and every caller of the content tools.
  - Two findings shaped the directive:
    - `validateMessagesDraftInbox` trims with `strings.TrimSpace`, which strips U+00A0. Reusing it would have refused the plan's NBSP-exact positive rows. Decision A2 therefore uses the type assertion with `validateSafeToken` and `InboxNameOk` only.
    - Three existing rows had to move, and the directive named all three. Two read rows ("missing grant" and "non-string grant") no longer reach the runner. One store-failure row used a padded id.
  - Base gate list measured before sending (rule 4(a)), at base `eafd11fe`: connector 323, race 323, named-s2f1-base 227, toolprobe 5, consumers 7; compile, vet and fmt rc 0.

**Routing evidence:** base=`eafd11fe6f7fa3102ac90079200fc731355f60bd`@2026-12-11T22:09:39Z (Gate 1; the Gate 3 snap at 22:12:08Z matched); Gate 3b target `f58a47d16708e60f18248f28b4b83bffdf91ec5b` (this iteration's own merge); Gate 4 base=`f58a47d16708e60f18248f28b4b83bffdf91ec5b`@2026-12-11T23:45:14Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. There was no designer or planner, because the doc and the plan already exist.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on branch `sprint/world-iter518-row273-s2f2` at `eafd11fe`.
  - The probe ran from the slot and returned rc 0 and `ok`.
  - Directive `/tmp/codex_directive_iter518.txt`, with delivery asserted and stdin closed.
  - rc 0 in about 10 minutes (22:14:37Z → 22:24:30Z), **117,286 tok**, `STATUS: DONE`.
  - It needed no snapshot (a single checkpoint), and I committed it unchanged as `541fb41a`.
- **Evaluator r1:** Agent `sonnet`, foreground, slot `judge-1` at `541fb41a`: 108,243 tok, 17 tool calls, 465 s, **PASS 87**, 0 blocking. It returned the R1 compliance table, a mutant ledger of about 75, and the migration audit, and it left the tree clean.
- Generator ≠ judge holds: the executor was codex and the judge Anthropic. There was no round 2, because no controller code commit followed the judge. The follow-up plan commit `6a7feb5c` is documentation only.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (117,286 tok) · evaluator Agent `sonnet` (108,243 tok).
- **Metered:** $0.
- **Operator's standing request met:** the executor ran on its routing-table lane. It is a `provider:model` role, so it used the codex recipe rather than the Agent tool. The evaluator was spawned with the Agent tool. No role failed to spawn.

**What landed (PR #972; merge `f58a47d1`):**
- **`541fb41a` (executor) — S2f2.**
  - `host/connector/ailang_messages.go` (+66/−25):
    - the `messagesArgv` key allowlist, inbox and id validation, and argv shapes;
    - `messagesRequiredString`;
    - `messagesListLimit`;
    - the classifier now reads `cliArgs[len(cliArgs)-1]`;
    - the list output now uses `messagesListLimit`.
  - `host/connector/ailang_messages_test.go` (+44/−43): `TestAilangMessagesAllToolsAndArgValidation` has 13 whole-argv positives (nine limit vectors including E27 and `int64(1<<40)`, 500 with `--unread`, read, two discovery) and 15 typed refusal rows, each checked on `messagesArgv` and through `callAilangMessages` with zero runner calls.
  - `host/connector/messages_read_test.go` (+65/−7):
    - E39(a) padded-id row: identical refusal against the foreign and absent fakes, zero calls;
    - E39(b) different-id, trailing-text and 35/36-byte rows;
    - E39(c) four preamble near-misses;
    - E39(d) comment;
    - `zero limit` row.
  - **Size:** **250** own changed lines against the 250 cap (`git diff --numstat eafd11fe 541fb41a`), 57 over the ~193 allocation. The sprint total is **1,988 of 2,470**.
- **`6a7feb5c` (controller, plan):** the S2f2 result and **E40**.

**E40 (binding, S2g1):** (a) `inbox: ""` and `id: ""` rows (judge NB1; today `id: ""` would emit `--peek --json ""` if the empty half were dropped); (b) id rows with U+00A0 and a tab (NB2); (c) limit boundary rows — int64 0/1/50, float64 1.0/50.0, string `" 7 "`/`"500"`/`"abc"` (NB3; float64 first, it is what JSON clients send); (d) an absent-short trailing-text row (NB5); (e) sizing — with E38's allocations plus about 20 lines for (a)–(d), the projection is 2,641 (171 over 2,470). S2g1 alone cannot cross (≤ 2,238), so **a judged cap amendment is due before S2g2 if S2g1 lands above 235 lines, and before S2h in every case.**

**Judge (sonnet) r1 PASS 87 on `541fb41a`:** about 75 of its own mutants. Rubric: correctness 28/30, tests 21/30, scope 15/15, code 9/10, evidence 14/15.
- **Killed:** every key-allowlist arm separately; inbox type, name and safe-token; id type, safe-token and whitespace; every argv element and order; discovery forwarding; the classifier index; the list-output limit source; and every E39 and preamble mutant.
- **Equivalent:** a float upper bound of 51 (`ListLimit` clamps after it); dropping `ListLimit` after the float `min`; float lower bounds `>= 0` and `>= 0.5`; ignoring the string `Atoi` error; the classifier reading `args["id"]` (equal to the argv id once validated); and its `read_message` guard.
- **Platform-dependent:** LIMIT-FLOAT (narrowing before bounding). darwin/arm64 saturates, so it survives locally. On amd64 `int(1e20)` = `MinInt64`, so the `1e20` row kills it. That is UNMEASURED, because the rig has no Rosetta (`bad CPU type`).
- **Witness gaps** (production correct): NB1 empty strings, NB2 non-ASCII whitespace, NB3 limit boundaries, NB5 absent-short suffix. These went to E40. NB4 (the order of two missing keys) and NB7 (stale comment numbering) are cosmetic.
- **Migration audit:** all 13 of the executor's migrated rows are legitimate, and no positive expectation was weakened. It listed four benign changes the executor's table omitted.
- **Executor's own mutation report:** 29 mutants, 27 killed, with every restore SHA matched. CLASSIFIER-ID is equivalent and LIMIT-FLOAT is unmeasured on arm64. The judge reproduced both survivors.
- **Controller reproduction** (judge slot, whole `./host/connector`, restore sha `ae00382a…` both sides):
  - dropping the empty-string check survives;
  - float `> 1` survives;
  - int64 `>= 2` survives;
  - the KEY-READ control kills (2 failures).

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter518/run-scratch/outside-s2.sh`: 517's runner re-pinned to `eafd11fe`, plus `named-s2f1-base` and `named-s2f2` legs; isolated state per leg):
- **Base `eafd11fe`** (pristine `base-1`): named-s2f1-base 227, connector 323, race-connector 323, toolprobe 5, connector-consumers 7; compile, vet and fmt rc 0.
- **Candidate `541fb41a`:** named-base 83, named-s2f2 268, connector 364, race-connector 364, toolprobe 5, connector-consumers 7, projection 160; compile, vet, vet-linux, fmt and census-scan rc 0.
- **Final tree `6a7feb5c`:** whole `host/verifygate` rc 0 (169 PASS, 1 skip, 189 s). Whole `go test -p 2 ./...` rc 0: **10,063 PASS / 91 skip / 0 fail** in 799 s.

**Gate 3b:** PR #972 CI on head `6a7feb5c` (run 48892824559).
- **Attempt 1 was 3/4.** The race job failed on `host/daemon` `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top`, at `commit_budget_test.go:323` with HeadConflict. That is queue row **265**'s flake in an untouched package. The two DATA RACE blocks in the log are the gate's own `racecontrol` positive control.
- **Negative control:** the `flake-commit` leg was green at base and head (5 PASS each), and `-race -count=10` of the test at head returned `ok`.
- **Attempt 2:** re-ran the failed job only: **4/4** (race 150373509691, real-binary 150373512438, verify 150373513296, host 150373581662; check-runs 4, none not-green).
- Merge: `MERGEABLE CLEAN` with base still `eafd11fe`, merged with `--match-head-commit` → `f58a47d1`; merge tree byte-identical to `6a7feb5c` (empty `git diff --stat`).

**Dev CI on `f58a47d1`:** run 48897746544 confirmed to exist for the merge SHA before polling; **4/4 at attempt 1** (host 150380560240, verify 150380560554, race 150380560600, real-binary 150380560626; check-runs 4, none not-green) → **LANDED**.

**Ruled out:**
- **A controller round 2 for the judge's witness gaps this iteration.** The checkpoint already sits at the 250 hard cap, so any added row breaks it, and production is correct on every survivor input. The rows go to S2g1, which adds the gateway witnesses to the same test anyway (E40).
- **Treating the race-leg red as this PR's.** The PR touches only `host/connector`. The red is row 265's recorded flake, which was green locally at base and head and under `-race -count=10`.
- **Trimming the id (as `stringArg` did) instead of refusing padding.** Trimming would also satisfy E39(a), but it would make the id the one input not "valid as sent". It would also let `" -x"` turn into `-x` after the dash check if the order were ever reversed. The judge agreed with refusing padding.

**Frictions:**
1. **The checkpoint landed exactly on its 250 cap.** That left no room to close a judge's witness gaps in place, so they carry forward again (E39 → E40). Two checkpoints running, the judge's gap rows have moved to the next checkpoint. That is fine while production stays correct, but the S2g1 allocation needs the extra ~20 lines (now in E40(e)).
2. **The directive's own limit table missed boundary rows** (1, 50 and the string trim). I gave expectations for the E27 vectors but no boundary values on each side of each bound. This is the same lesson as 517's "one mutant per arm per bound value", applied to *rows* rather than mutants. Rule for the next directive: for every bound in a conversion, give a row at the bound and one on each side.

**Process fix:** none in the shared skill. Both frictions are World-local directive-writing rules, recorded here for the S2g1 directive.

**Bar-moving check (Gate 5 2c):** the last three landings (516 S2e2, 517 S2f1, 518 S2f2) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (20 rows, 20 tagged).

**Next:** row 273 Phase 3 **S2g1 executor run** (codex).
- Shared named-call authorization and decisions verified directly, with the original public refusal and projection witnesses still passing.
- E40(a)–(d) rows.
- Allocation 201 + about 20. Checkpoint cap 250. Sprint cap 2,470.
- If S2g1 lands above 235, a judged cap amendment comes before S2g2.
- S2h and any live named-read grant wait on **D-WORLD-148**.
- After that: the row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. Row 300 needs a measurement first.
- Rows 265/266 (the two race flakes this loop keeps re-running) and 297–299, 301 and 302 are hygiene under rule (d).
- S1 and S2 go live only with an attended daemon restart.

## 519 — 2026-12-12 — row 273 `w-agent-messages-read-and-draft` S2g1 LANDED (PR #974): one shared named-call authorization serves drafts and named reads and is verified directly with the public refusal still in place; E40 witness rows; judge sonnet PASS 93, 0 blocking; E41 binds two witness gaps to S2g2 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) finished S2g1, the first half of S2g.
- **Shared authorization.** `authorizeMessagesDraft` became `authorizeMessagesCall`: one locked section, one `MessagesRefusal` switch, one debit, for drafts and for named content reads.
- **One implementation of the read checks.** The key, inbox and id checks moved out of `messagesArgv` into `validateMessagesReadKeys`, `messagesReadInbox` and `messagesReadID`. Both the argv builder and the authorization call them. `messagesArgv` keeps its order and its exact error text.
- **Read facts under the law.** Keys and id are class 2, the inbox is class 3, and reads have no size fact.
- **Not live yet.** `Gateway.Call` still routes only drafts to the shared method. The S1 content refusal and projection are unchanged. S2g2 lifts the refusal; nothing is live until S2g2 and an attended daemon restart.

**Pick:** row 273 Phase 3 S2g1. That was 518's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged. `mission_decisions.sh --check`: 134 rows valid.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN, and the kill switch (`mission-world.disabled`) was absent.
  - Directives: #845 had 0 allowlisted comments out of 37, and #752 0 of 46. Neither watermark file exists, so both issues were read whole.
  - Step 6a: 0 crash and 0 transcript notices on #845/#752 (control 107:4 ok).
  - Inbox: 0 unread `mission-world` messages.
  - No rotation was due: #845 was created 2026-12-07T07:13Z, after Monday 07:00 local, and has 37 comments.
- **Gate 1:**
  - Local dev = origin/dev = `dd933d01`. No open PRs.
  - All 14 skill files at the resolved symlink match origin.
  - **Dev CI was red on arrival:** `dd933d01` (518's record merge, six `design_docs/` files) failed `go race gate` on row **266**'s `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`, "1 decisions (1 named …)", run 48903236602 job 150399388493). Its two DATA RACE blocks were the gate's own `racecontrol` positive control. The parent `f58a47d1` was 4/4 at attempt 1. Row 266 is routable only under rule (d) with a scope grant, so the disposition was `rerun --failed`: **4/4 at attempt 2** (race job 150448103337).
- **Already-landed check:** no S2g1 commit on origin/dev.
- **Orphan traces:** none. The slots held only 518's landed branches.
- **Premise check (controller, before the directive):** I read `messages_scope.go`, the `Gateway.Call` named-draft path, `messagesArgv` and its helpers, `messages_law.go`, `messages_scope_test.go`, and the planner's archived S2g1 trial (`~/.ailang/state/world-iter513/e33/trials/splits/S2g1`).
  - The trial confirmed the shape: one shared method with a read branch, the gateway still gating on drafts, and read projection on legacy scopes until activation.
  - Two decisions shaped the directive. First, the trial's projection hunk was behaviour-neutral, so the directive left `toolProjectedLocked` untouched and spent the lines on witnesses. Second, the read facts had to come from the same code `messagesArgv` runs, so the directive required extraction rather than a second copy of the checks.
  - Base gate list measured before sending (rule 4(a)), at base `dd933d01`: named-s2f2-base 268, connector 364, race 364, toolprobe 5, consumers 7, projection 160; compile, vet and fmt rc 0.

**Routing evidence:** base=`dd933d015acb9f512664b0fecf9c07f64b817a59`@2026-12-12T02:09:43Z (Gate 1; the Gate 3 snap at 02:12:50Z matched); Gate 3b target `bf4140d6c43a9f4e11c4bd8474280527ddabc3f3`@2026-12-12T02:58:16Z (this iteration's own merge; `drift gate1` reported exactly its 3 commits); Gate 4 base=`bf4140d6c43a9f4e11c4bd8474280527ddabc3f3`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. There was no designer or planner, because the doc and the plan already exist.
- **Executor:** `codex:gpt-6.2-sol` in slot `exec-1` on branch `sprint/world-iter519-row273-s2g1` at `dd933d01`.
  - The probe ran from the slot and returned rc 0 and `ok`.
  - Directive `/tmp/codex_directive_iter519.txt`, with delivery asserted and stdin closed.
  - rc 0 in about 8 minutes (02:14:33Z → 02:22:56Z), **100,262 tok**, `STATUS: DONE`.
  - I committed it unchanged as `8de205ab`.
- **Evaluator r1:** Agent `sonnet`, foreground, slot `judge-1` at `8de205ab`: 69,687 tok, 10 tool calls, 219 s, **PASS 93**, 0 blocking. It returned the compliance table, a 42-mutant ledger anchored to the diff, and the migration audit, and it left the tree clean.
- Generator ≠ judge holds: the executor was codex and the judge Anthropic. There was no round 2, because no controller code commit followed the judge. The follow-up plan commit `f1da445c` is documentation only.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (100,262 tok) · evaluator Agent `sonnet` (69,687 tok).
- **Metered:** $0.
- **Operator's standing request met:** the executor ran on its routing-table lane. It is a `provider:model` role, so it used the codex recipe rather than the Agent tool. The evaluator was spawned with the Agent tool. No role failed to spawn.

**What landed (PR #974; merge `bf4140d6`):**
- **`8de205ab` (executor) — S2g1.**
  - `host/connector/messages_scope.go` (+14/−5): `authorizeMessagesCall` with draft and read branches over one locked `MessagesRefusal` switch and one debit.
  - `host/connector/ailang_messages.go` (+38/−15): `validateMessagesReadKeys`, `messagesReadInbox` and `messagesReadID` extracted; `messagesArgv` calls them.
  - `host/connector/gateway.go` (+1/−1): the draft call site's method name.
  - `host/connector/messages_scope_test.go` (+134/−0): `TestMessagesNamedReadAuthorization` for both content tools — exact, NBSP, colon and per-inbox positives; seven scope refusals; exhaustion naming the scope; args and inbox facts; five law-order rows; a draft regression row; a public-boundary sub-test (`Gateway.Call` still returns `MessagesContentReadRefused`, no record, no runner call, budget map unchanged). Every row compares the whole budget map against a gateway that also holds broad, draft and second-inbox grants. `checkMessagesNamedCall` takes an injected call for S2g2.
  - `host/connector/ailang_messages_test.go` (+13/−0) and `messages_read_test.go` (+1/−0): E40(a)–(d).
  - **Size:** **222** own changed lines against the 250 cap (`git diff --numstat dd933d01 8de205ab`), under the 235 trigger and 1 over the ~221 allocation. The sprint total is **2,210 of 2,470**.
- **`f1da445c` (controller, plan):** the S2g1 result and **E41**.

**E41 (binding, S2g2):** (a) a `read_message` row with `inbox: ""` and `id: ""` through `messagesArgv`, expecting the inbox diagnostic (judge NB1: the argv builder's own order is unpinned; production matches base); (b) hoist the S2g1 row table, or parametrise its closure, so the same rows run through `Gateway.Call` with one runner call and one debit where a read now dispatches (judge NB3); (c) sizing — S2g2 at 247 brings the sprint to 2,457, and S2h's 185 projects 2,642 (172 over 2,470). S2g1 stayed under 235, so **the judged cap amendment is due before S2h**, not before S2g2.

**Judge (sonnet) r1 PASS 93 on `8de205ab`:** 42 of its own mutants anchored to the diff — 40 killed by tests, 2 by the compiler, 1 survivor. Rubric: scope 20/20, correctness 24/25, witnesses 22/25, mutation evidence 14/15, migration/size/gates 13/15.
- **Killed** (reproduced, not taken from the executor): every read-fact drop and order swap, no-debit, wrong-debit, double-debit, debit on each refusal class, exhaustion, scope skip, draft-as-read, the preflight lift, every argv extraction mutant, and all E40 mutants.
- **Survivor NB1:** checking the id before the inbox inside `messagesArgv`. Production is correct (it matches base), and the authorization's own order is pinned. → E41(a).
- **NB2:** the exhaustion message's scope name is pinned only by the new test, which is expected since that text is new to read rows.
- **NB3:** the fixture takes an injected call, but the row table hardcodes the direct closure. → E41(b).
- **Migration audit:** the test files have zero deletions, so no assertion was removed or weakened.
- **Executor's own mutation report:** 19 mutants, all killed, every restore SHA matched.
- **Controller reproduction** (judge slot, whole `./host/connector`, restore SHAs `4c83e327…` and `17571226…` matched): the NB1 mutant survives (rc 0), and the AUTH-ORDER control kills (`TestMessagesNamedReadAuthorization`).

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter519/run-scratch/outside-s2.sh`: 518's runner re-pinned to `dd933d01`, plus `named-s2f2-base` and `named-s2g1` legs; isolated state per leg):
- **Base `dd933d01`** (pristine `base-1`): named-s2f2-base 268, connector 364, race-connector 364, toolprobe 5, connector-consumers 7, projection 160; compile, vet and fmt rc 0.
- **Candidate `8de205ab`:** named-base 282, named-s2g1 345, connector 441, race-connector 441, toolprobe 5, connector-consumers 7, projection 160; compile, vet, vet-linux, fmt and census-scan rc 0.
- **Final tree `f1da445c`:** whole `host/verifygate` rc 0 (169 PASS, 1 skip, 334 s). Whole `go test -p 2 ./...` rc 0: **10,140 PASS / 91 skip / 0 fail** in 1,354 s.

**Gate 3b:** PR #974 CI on head `f1da445c`: **4/4 at attempt 1** (check-runs 4, none not-green). Merge: `MERGEABLE CLEAN` with base still `dd933d01`, merged with `--match-head-commit` → `bf4140d6`; merge tree byte-identical to `f1da445c` (empty `git diff --stat`). Closing-keyword scan of the PR title, body and commits: 0 hits (known-bad control fired).

**Dev CI on `bf4140d6`:** run 48922324192 confirmed to exist for the merge SHA before polling. **Attempt 1 was 3/4:** the race job (150464294803) failed `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/six-shots` at its fixed 120 s deadline (`rc=-1` after both 6/6 passes), the row 247/258 flake in an untouched package. **Negative control:** the same test under `-race -count=1` at head passed locally in 33 s (`six-shots` 5.9 s). **Attempt 2** (failed job only): **4/4** (race 150471196691, host 150471198014, real-binary 150471229613, verify 150471247542) → **LANDED**.

**Ruled out:**
- **A controller round 2 for NB1.** It is a witness gap on unchanged behaviour (the argv builder's order matches base), the authorization's own order is pinned, and S2g2 rewrites the same test anyway. One row in S2g2 (E41(a)) closes it without a second judge round now.
- **Touching projection in S2g1.** The planner's trial changed `toolProjectedLocked` without changing behaviour. S2g2 changes projection and the preflight together, so S2g1 left both alone and the original witnesses (projection 0 and 3, `MessagesContentReadRefused`) passed unchanged.
- **Treating the dev red on arrival as this iteration's.** It was row 266's recorded flake on a docs-only record merge, green on re-run.
- **Treating the merge's race-leg red as this PR's.** The diff touches only `host/connector`; the red was `scripts/marketingcheck` hitting its fixed 120 s deadline after both 6/6 passes. Locally under `-race` at head the test passed in 33 s (`six-shots` 5.9 s), and the re-run went green.

**Frictions:**
1. **Two known race-leg flakes cost two re-runs this fire, both in packages the diff does not touch.** Dev arrived red on row 266's flake (docs-only merge, at least its twentieth recorded instance), and this iteration's own merge went red on row 247/258's `TestMarketingCaptureFakeChromeSixShots` 120 s deadline. Each re-run is a ~25-minute CI wait. Both rows stay routable only under rule (d), so no new action here; they are on the hygiene list for Mark's scope grant.
2. **The directive's "shared fixture" clause was looser than the judge's reading** (NB3). I asked for an injected call, which the executor delivered, but not for the row table to be hoisted. For S2g2's directive: when a fixture is meant for reuse by a later checkpoint, name the reuse call site, not only the seam.

**Process fix:** none in the shared skill. Friction 2 is a World-local directive-writing rule, recorded here for the S2g2 directive.

**Bar-moving check (Gate 5 2c):** the last three landings (517 S2f1, 518 S2f2, 519 S2g1) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (20 rows, 20 tagged).

**Next:** row 273 Phase 3 **S2g2 executor run** (codex).
- Lift the S1 content refusal, switch projection and route named reads through `authorizeMessagesCall` in `Gateway.Call`, together, with the legacy/named grant matrix, full argv, pin order, per-inbox budgets, response migrations and post-dispatch overflow witnesses (plan S2g and ledger rows G).
- E41(a)/(b) rows. Allocation 247. Checkpoint cap 250. Sprint cap 2,470 (stop and report if crossed).
- A judged cap amendment comes before S2h. S2h and any live named-read grant wait on **D-WORLD-148**.
- After that: the row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. Row 300 needs a measurement first.
- Rows 265/266 (the two race flakes this loop keeps re-running) and 297–299, 301 and 302 are hygiene under rule (d).
- S1 and S2 go live only with an attended daemon restart.

## 520 — 2026-12-12 — row 273 `w-agent-messages-read-and-draft` S2g2 LANDED (PR #976): named messages content reads are activated in code — the S1 refusal is lifted, every named call goes through the shared authorization with one debit, and the gateway witnesses land in the same merge (S2g2a + S2g2b under amendment E42); judge sonnet PASS 89 → round 2 PASS 93, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 273 Phase 3 (goal D-WORLD-94: all of Mark's agent work through World) finished S2g, the activation checkpoint of S2.
- **Refusal lifted.** The S1 content arm of `messagesCallRefusal` and the `MessagesContentReadRefused` sentinel are gone. The `ModeAdmitted` write refusal is unchanged.
- **One path for named calls.** `Gateway.Call` routes every named-messages call (draft `send_message`, read-mode `list_messages`/`read_message`) through `authorizeMessagesCall`: pin check first, then scope, then one atomic debit. Only drafts get the `from` stamp, and only non-named calls take the legacy debit.
- **Legacy grants.** A legacy read grant now admits only `list_inboxes`.
- **Projection and descriptions.** A named tool is projected when any budget key with its prefix has a valid inbox. Both content tools carry a canonical description naming the granted inboxes, sorted and quoted, with "never guess" and an untrusted-data warning (E23 option 1).
- **Witnesses land with the lift.** Per-inbox budgets, admitted argv, content transport, post-dispatch refusals with one debit, and the overflow arm all run through `Gateway.Call` in the same merge.
- **Not live yet.** Nothing reads live until S2h (which waits on D-WORLD-148) and an attended daemon restart.

**Pick:** row 273 Phase 3 S2g2. That was 519's **Next**.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged. `mission_decisions.sh --check`: 134 rows valid.
- **Gate 0:** stamped first. `gh` was `sunholo-voight-kampff`, billing CLEAN, and the kill switch (`mission-world.disabled`) was absent. Local `dev` fast-forwarded `dd933d01` → `575d2e6b`.
  - Directives: #845 had 0 allowlisted comments out of 38. The watermark file is absent, so the issue was read whole.
  - Step 6a: 0 crash and 0 transcript notices (#845 38 comments, #752 46; control 107:4 ok).
  - Inbox: 0 unread `mission-world` messages.
  - No rotation was due: #845 was created 2026-12-07T07:13Z and has 38 comments.
- **Gate 1:**
  - Local dev = origin/dev = `575d2e6b`. No open PRs. No attended merges since the last record.
  - All 14 skill files at the resolved symlink match origin.
  - **Dev CI was red on arrival:** `575d2e6b` (519's record merge, six `design_docs/` files) failed `go host build + test gate` (run 48929566024) with 10-minute timeouts across `cmd/ailang-worldd`, `host/broker`, `host/coordinator`, `host/daemon`, `host/evidence` and `host/pkgproj` (for example `TestCLIRealSubprocessEpisode`'s daemon announcement and `TestExecProbeArm8FailsUnsandboxed`'s handler). The parent `bf4140d6` was green, and a docs-only merge cannot change Go behaviour, so I read it as runner slowness. Disposition `rerun --failed`: **4/4 at attempt 2** (host job 150522854179).
- **Already-landed check:** no S2g2 commit on origin/dev.
- **Orphan traces:** none. The planner's archived trials directory (`~/.ailang/state/world-iter513/`) no longer exists, so this directive was written from the plan and the code alone.
- **Base gate list** measured before sending (rule 4(a)), at base `575d2e6b` in pristine `base-1`: named-s2g2-base 345, connector 441, race-connector 441, toolprobe 5, connector-consumers 7, projection 160; compile, vet, vet-linux, fmt and census-scan rc 0.

**Routing evidence:** base=`575d2e6b45401d4dd6ef853f5bdb8818794db1d9`@2026-12-12T06:10:12Z (Gate 1); Gate 3b target `05eeceba08327b95a817640ab02ed3ee3f567bbd`@2026-12-12T07:21:25Z (this iteration's own merge); Gate 4 base=`05eeceba08327b95a817640ab02ed3ee3f567bbd`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. There was no designer or planner, because the doc and the plan already exist.
- **Executor run 1 (S2g2a):** `codex:gpt-6.2-sol` in slot `exec-1` on branch `sprint/world-iter520-row273-s2g2` at `575d2e6b`.
  - The probe ran from the slot and returned rc 0.
  - Directive `/tmp/codex_directive_iter520.txt`, with delivery asserted and stdin closed.
  - rc 0 in about 12 minutes (06:15:51Z → 06:27:39Z by the output file's birth and modification times; the plan's S2g2a section says "about 19 minutes", which is wrong), **137,048 tok**, `STATUS: CAP-EXCEEDED` at exactly 250 own lines.
  - I committed it unchanged as `626e424b`.
- **Evaluator r1:** Agent `sonnet`, foreground, slot `judge-1` at `97897010` (S2g2a + E42): 114,049 tok, 27 tool calls, 343 s, **PASS 89**, 0 blocking.
- **Executor run 2 (S2g2b):** same lane and slot, directive `/tmp/codex_directive_iter520b.txt`: rc 0 in about 6 minutes (06:37:28Z → 06:43:45Z), **93,478 tok**, `STATUS: DONE`, tests only. I committed it unchanged as `b6fe77d2`.
- **Evaluator r2:** Agent `sonnet`, foreground, slot `judge-2` at `b6fe77d2`: 71,442 tok, 15 tool calls, 203 s, **PASS 93**, 0 blocking.
- Generator ≠ judge holds: the executor was codex and the judge Anthropic, in both rounds. Round 2 judged a new executor commit; the controller wrote no product code.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (137,048 + 93,478 tok) · evaluator Agent `sonnet` (114,049 + 71,442 tok).
- **Metered:** $0.
- **Operator's standing request met:** the executor ran on its routing-table lane. It is a `provider:model` role, so it used the codex recipe rather than the Agent tool. The evaluator was spawned with the Agent tool, twice. No role failed to spawn.

**What landed (PR #976; merge `05eeceba`; one PR, five commits):**
- **`626e424b` (executor) — S2g2a, 250 own lines.**
  - `host/connector/ailang_messages.go` (+7/−12): the content arm and the sentinel removed.
  - `host/connector/gateway.go` (+11/−8): `named` replaces `namedDraft`; named calls skip `matchingScopeLocked`, run `ResolveArgs` first, then `authorizeMessagesCall`.
  - `host/connector/messages_scope.go` (+28/−7): `toolProjectedLocked` returns the valid read inboxes; `messagesToolDescription` builds the canonical descriptions.
  - `host/connector/ailang_messages_test.go` (+77/−8) and `messages_scope_test.go` (+76/−16): `TestMessagesLegacyReadScopeAdmitsOnlyListInboxes` (the four retired S1 cases as typed scope refusals, discovery beside each, the temporal inversion, projection name lists, the description), `TestMessagesReadRefusesUngrantedInbox`, every S2g1 authorization row also through `Gateway.Call`, the named pinned list call and pin mismatch, and migrated projection counts.
- **`97897010`, `e11c8e50` (controller, plan):** the S2g2a result and amendment **E42**, then E42(e) replaced by the round-1 judge's AMEND text and (f)(1) reworded per its NB3.
- **`b6fe77d2` (executor) — S2g2b, 104 own lines, tests only.** `ailang_messages_test.go` +31/−2, `messages_read_test.go` +40/−15, `messages_scope_test.go` +16/−0: `TestMessagesBudgetsArePerInbox` (E3); two admitted `Gateway.Call` argv rows and the E41(a) both-empty `read_message` row (E4); `checkMessagesOutput`, `checkMessagesFailure` and `checkReadProcessRefusal` through `Gateway.Call` via `callMessagesContent`, asserting one invocation, one named debit with the rest of the map unchanged, a nil record on refusal and the same error identity (E5); a `list_messages` overflow arm (E6); NB1 (draft and `list_inboxes` descriptions keep their configured text beside a named read grant) and NB2 (an exhausted legacy grant beside a valid named grant still admits both content tools with one named debit); the E37(c) comment cites E42(f).
- **`2b95df55` (controller, plan):** the S2g2b result.
- **Size:** S2g2 is **354** own lines in two halves (250 + 104; `git diff --numstat 575d2e6b 626e424b` and `e11c8e50 b6fe77d2`). The sprint total is **2,564 of 2,760**.

**E42 (binding; plan § "S2g2a result and controller amendment E42"):** (a) the crossing: S2g2a used the whole checkpoint cap with ~95 witness lines unwritten and 10 lines left under 2,470; (b) split into S2g2a/S2g2b landing in **one PR and one merge**, so `dev` never carries the lift without its witnesses (E20), and S2g2a is never pushed for merge alone; (c) sprint cap **2,470 → 2,760** (S2g2b 110, S2h 185, 5 slack), the 250 checkpoint cap unchanged; (d) the overshoot history and two rejected alternatives (landing S2g2a alone; raising the checkpoint cap to ~350); (e) S2g2b's scope and kill list (the judge's text); (f) the E37(c) absent/foreign oracle under an overflowing stderr is accepted for S2, with a binding operator check at the first live named grant (stderr preamble for an absent read must be ≤3 KiB, recorded beside the D-WORLD-148 backend record in S2h's QUICKSTART); (g) E23 settled by option 1; (h) judge round 1 recorded.

**Judge r1 (sonnet) PASS 89 on `97897010`:** scope 19/20, correctness 24/25, witnesses 19/25, mutation evidence 14/15, migration/size/gates 13/15. About 43 of its own mutants anchored to the S2g2a diff.
- It reproduced **G-REFUND** (refunding the named debit after a post-dispatch error) and **E41(a)** surviving; both had their witnesses deferred by the cap.
- **NB1:** `S-DESC-EMPTY-GUARD` survives (removing the empty-inbox guard in the description builder). **NB2:** `G-SCOPE-ALWAYS-LEGACY` / `G-NAMED-PRECHECK-BUDGET-LEGACY` survive. The controller reproduced both outside the sandbox (rc 0, zero failures), with a kill control (dropping the inbox sort) that failed `TestMessagesLegacyReadScopeAdmitsOnlyListInboxes`; restores matched.
- **E42:** (a)–(d), (f) and (g) PASS, (e) AMEND (its replacement text adds NB1/NB2 rows, the kill list and a 110-line stop). NB3 reworded (f)(1). NB6 (`apps/world-assistant/README.md:26` still names `MessagesContentReadRefused` and an exact `send_message` grant) goes to S2h. NB4, NB5 and NB7 are recorded and routed nowhere.
- **Executor's own report (run 1):** 15 mutants, 13 killed, every restore SHA matched; the two survivors were G-REFUND and E41(a). It also found that the G migration ledger omitted `TestMessagesDraftUsesNamedScope`'s two projection counts (wrong kind 0 → 2, broad read 3 → 1); E42 added them.

**Judge r2 (sonnet) PASS 93 on `b6fe77d2`:** scope 20/20, correctness 24/25, completeness 25/25, mutation evidence 14/15, migration/size/gates 10/15.
- It reproduced the whole E42(e) kill list (G-REFUND, E41(a), S-DESC-EMPTY-GUARD, G-NAMED-PRECHECK-BUDGET-LEGACY) plus M15 and E6-M18, all killed, and ran 8 of its own mutants against the new helper assertions (non-nil record with error, wrapped error, new error identity with the same text, double dispatch, double debit, `from` on reads, limit +1), all killed.
- A test-side control that dropped the helper's budget-map comparison let G-REFUND survive, so that comparison is the load-bearing killer.
- It ruled S2g2 (a+b) ready to land in one PR. NB1 (`callMessagesContent` type-asserts the inbox without a guard) goes nowhere; NB2 (the discovery arm's `t.Fatalf` → `t.Errorf`) is legitimate, since it lets the content arm run after a discovery failure; NB3 is round 1's NB6.
- **Controller reproduction** (outside the sandbox, whole `./host/connector`, restore matched): G-REFUND now fails seven tests (`TestDefaultMessagesRunnerBoundsOverflow`, `TestReadMessageRefusesForeignInbox`, `TestMessagesRejectsOutputShape`, `TestMessagesOutputAllowlist`, `TestReadMessageRefusalIndistinguishable`, `TestMessagesReadStoreFailure`, `TestMessagesReadPayloadCap`).

**Controller legs outside the sandbox** (runner `~/.ailang/state/world-iter520/run-scratch/outside-s2.sh`: 519's runner re-pinned to `575d2e6b`, plus `named-s2g2-base`, `named-s2g2a` and `named-s2g2` legs; isolated state per leg):
- **Base `575d2e6b`:** listed under Gate 1 above.
- **S2g2a `626e424b`:** named-s2g2a 417, connector 513, race-connector 513, toolprobe 5, connector-consumers 7, projection 160; compile, vet, fmt and census-scan rc 0.
- **S2g2b `b6fe77d2`:** named-s2g2 428, connector 524, race-connector 524, toolprobe 5, connector-consumers 7, projection 160; compile, vet, vet-linux, fmt and census-scan rc 0.
- **Final tree `2b95df55`:** broker guard `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential` rc 0; whole `host/verifygate` rc 0 (169 PASS, 1 skip, 274 s); whole `go test ./...` rc 0: **10,223 PASS / 91 skip / 0 fail** in 1,048 s.

**Gate 3b:** PR #976 CI on head `2b95df55`, **attempt 1 was 3/4**: the race job failed `cmd/ailang-worldd` `TestOperatorFilesReconcile/publish_mint_drift`, where `git rev-parse --git-common-dir` hit its 30 s deadline (run 48943658361). Its two DATA RACE blocks were the gate's own `racecontrol` positive control. The diff touches only `host/connector` and `design_docs/`. **Negative control:** the same test under `-race -count=1` at head passed locally (`publish_mint_drift` 3.1 s, whole test 63.7 s, while the whole-repo sweep loaded the machine). **Attempt 2** (failed job only): **4/4** (race 150539182628, host 150539184290, real-binary 150539184660, verify 150539213842). Merge: `MERGEABLE CLEAN` with base still `575d2e6b`, merged with `--match-head-commit` → `05eeceba`; merge tree byte-identical to `2b95df55` (empty `git diff --stat`). Closing-keyword scan of the PR title, body and commits: 0 hits.

**Dev CI on `05eeceba`:** run 48946460096 confirmed to exist for the merge SHA before polling. **Attempt 1 was 3/4:** the race job (150543332753) failed `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`, "1 decisions (1 named …)"), row **266**'s recorded flake in an untouched package; its DATA RACE blocks were again the `racecontrol` positive control. **Negative control:** the same test under `-race -count=3` at `05eeceba` passed locally (4.5 s). **Attempt 2** (failed job): **4/4** (race 150548765070, host 150548766817, real-binary 150548794958, verify 150548767298) → **LANDED**.

**Ruled out:**
- **Landing S2g2a alone and witnessing next iteration.** `dev` would carry an activated read path whose post-dispatch debit (G-REFUND) is unwitnessed, which E20 forbids. E42(b) keeps both halves in one merge.
- **Raising S2g2's checkpoint cap to ~350.** The 250 per-half cap has held through every amendment, and two commits in one PR give the same landing property with two reviewable diffs.
- **A third judge round after the controller's plan commits.** `e11c8e50` and `2b95df55` are documentation only. `e11c8e50` uses the round-1 judge's own AMEND text verbatim, and round 2 judged the tree that contained it.
- **Treating either red as this PR's.** Dev arrived red on a docs-only merge, from runner timeouts in six packages this diff does not touch. The PR's race-leg red was a 30 s `git` deadline in `cmd/ailang-worldd`, which passes locally under `-race` at head.

**Frictions:**
1. **The S2g2 directive was too big for one checkpoint, and that was predictable.** The plan allocated 247 lines to a checkpoint carrying production, migrations and six witness groups. S2a–S2g1 overshot their allocations by +1 to +173 (eight of nine over). The executor stopped at exactly 250 with ~95 witness lines unwritten, which cost a cap amendment, a second judge round and a second executor run. For the next directive (World-local rule): when a checkpoint's allocation is within 10% of the 250 cap and it carries both production and a witness list, split it before sending, not after the cap stops it.
2. **Three flake re-runs this fire, all in packages the diff does not touch.** Dev arrived red on host-gate timeouts, the PR's race leg went red on a 30 s `git` deadline in `TestOperatorFilesReconcile`, and the merge's race leg went red on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`. Each re-run is a ~25-minute CI wait. `TestOperatorFilesReconcile/publish_mint_drift` is a new flake name here; it joins rows 265/266/247/258 on the hygiene list under rule (d).
3. **A duration in the plan was wrong.** The S2g2a section says "about 19 minutes"; the output file's times say 12. The plan is merged and this log corrects it. Read durations from artifact times, not from memory.

**Process fix:** none in the shared skill. Friction 1 is a World-local directive-sizing rule, recorded here for S2h's directive.

**Bar-moving check (Gate 5 2c):** the last three landings (518 S2f2, 519 S2g1, 520 S2g2) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (20 rows, 20 tagged `[PRODUCT]`, 501–520).

**Next:** row 273 Phase 3 **S2h** (allocation 185; 196 lines left under 2,760).
- It waits on **D-WORLD-148** (E16: the live named-read backend).
- It carries the E42(f) stderr-preamble operator check in the QUICKSTART activation steps, the E23 heartbeat pin in `TestWorldAssistantScheduleTemplatesValidate`, and the stale `apps/world-assistant/README.md` text.
- While 148 is open: the row 269 Phase 2 split (D-WORLD-141 = C). Row 151 waits on D-WORLD-146. Row 300 needs a measurement first.
- Rows 265/266 and the other race flakes, plus 297–299, 301 and 302, are hygiene under rule (d).
- S1 and S2 go live only with an attended daemon restart.

## 521 — 2026-12-12 — row 269 `w-ui-profile-preset-onboarding` Phase 2 split under D-WORLD-141 = C (PR #978): new Phase 2a design `w-ui-profile-propose-and-presets` r0→r2 carries the parent's reviewer-clean proposal and preset sections and cuts activation to a future Phase 2b design; pick-time quorum r0 and r1 BLOCKED at N−3, r2 under the narrow-refinement carve-out; judge sonnet PASS 87, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2 (onboarding rig repos from the World UI) has a plannable design again after twelve days parked; the next step is the Phase 2a S1 plan.

**Pick:** row 269 Phase 2 split (D-WORLD-141 = C, answered attended 2026-12-08). 520's **Next** named row 273 S2h first, but S2h waits on D-WORLD-148 (OPEN), and the 2026-12-08 refill tranche orders the 269 split before rows 296/297/295/294/277.
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged. `mission_decisions.sh --check`: 134 rows valid.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`, billing CLEAN, kill switch (`mission-world.disabled`) absent. Directives: #845 had 0 allowlisted comments of 39 (issue-scoped watermark absent, read whole; mission-scoped watermark 2026-10-27). Step 6a: 0 crash and 0 transcript notices (#845 39 comments, #752 46; control 107:4 ok). `mission-world` inbox: 0 unread. No rotation due (#845 created 2026-12-07).
- **Gate 1:** local dev = origin/dev = `fb4d1fde`. No open PRs. All 14 skill files match origin in both the resolved symlink copy and the pin copy. Dev CI on `fb4d1fde`: success, 4 checks, none failing.
- **Already-landed check:** no Phase 2 split on origin/dev; the parent doc's last commit was iteration 478's record.
- **Reality check (controller, at `fb4d1fde`):** `runProfileActivate` `profile_init.go:848`, rename `:926`; the episode refusals moved to `episode.go:589/:599` (the parent cited 538–545); `operator_schema.sql:5` still `kind IN ('start', 'finish')`; the boot-snapshot re-probe moved to `workspace.go:326/:384`. Twenty commits touched the surface since the parent's base (#877 launch endpoint, #862 configurator, #868/#854/#870 Repos), so the designer directive required every premise re-measured.

**Routing evidence:** base=`fb4d1fdefc46948b8fb4c85ba62fccc98dc38b23`@2026-12-12T10:10:10Z (Gate 1 = Gate 3 snap, no drift); Gate 3b target `f466a9c6b4d8bba6ca819c7bebf4f00157785598` (this iteration's own merge); Gate 4 base=`f466a9c6b4d8bba6ca819c7bebf4f00157785598`@2026-12-12T10:56:12Z.
- **Resolver (driver env):** designer `recipe claude:claude-opus-5-5 declared:provider-pin` (the seed); planner `agent-tool opus fail-closed:env-pin`; executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, `MISSION_ROUTING_NOTE`); evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`.
- **Designer rotation:** pointer `claude:claude-opus-5-5` → next `codex:gpt-6.2-sol` is over ration (`MISSION_OVER_RATION=codex google`) → `pi:ollama/glm-5.4:cloud` probe rc 0 with `errorMessage 429 … weekly usage limit` → `pi:ollama/kimi-k3.1-pro:cloud` same 429. Both recorded dead (`mission-lane-dead.sh designer`). → `claude:claude-opus-5-5`, probe through `claude-role`/`claude-sub` returned `ok`. Pointer stays `claude:claude-opus-5-5`. Classification: quota (capacity), not capability.
- **Designer r0:** `claude-sub -p --model claude-opus-5-5` in slot `exec-1` on `design/world-iter521-row269-split`, 311 s, 33 turns, 58 in + 106,520 cache-create + 2,412,752 cache-read, 33,255 out; CLI list-price equivalent $2.00 (subscription, $0 metered). Committed unchanged as `c2d37bf0`.
- **Designer r1** (the one protocol revision the diet allows; `--resume` of the r0 session): 191 s, 23 turns, 44 in + 35,097 cache-create + 2,910,386 cache-read, 19,281 out. Committed unchanged as `8e661471`.
- **r2:** the controller applied the r1 re-quorum reviewer's `proposed_fix` under the narrow-refinement carve-out (`f882f0b6`); no designer run.
- **Quorum:** `ailang design-quorum --author claude:claude-opus-5-5` (Claude benched). Seats `oc-glm-5-4`, `oc-kimi-k3-1-pro` (unreachable, Ollama Cloud weekly limit) and `codex:gpt-6.3-astra` (quota) ABSENT both rounds; reserve `gemini-4-neon` present. So both rounds ran at N−3 with one external reviewer. No absence was `budget`, so no solo re-run applies.
  - r0 (`…10-20-27Z`): BLOCKED, gemini reject, $0.0546. Objection: §2.2 justified a new sibling ceremony only against V4 and never inspected #854's existing Repos passkey ceremony; P6/V11 claimed credentials schema 10. The controller measured both before routing the revision (credentials `credentialsSchemaVersion = 13`, `credentials.go:61`; #854's grant judges a synthetic `MintRequestRow` via `authority.JudgeAssertion`, parks its challenge in memory and writes the DB row from the daemon) and handed the designer the measurements.
  - r1 (`…10-27-57Z`): BLOCKED, gemini reject, $0.0647. New surfaces, not r0's: the Repos→V4 start-card handoff was unverified and §2.6's receipt fields had no data source. Concrete `proposed_fix`, no dispute of direction → carve-out.
  - Controller verdict pass both rounds.
- **Evaluator:** Agent `sonnet`, foreground, own slot `judge-1` at `f882f0b6`: 65,000 tok, 11 tool calls, 50 s. **PASS 87**, 0 blocking. The resolver's `generator-equals-judge` reroute to `pi:openrouter/minimax/minimax-m3` was computed against the executor pin `claude:claude-sonnet-5-5`; no executor ran this iteration and the generators were Opus (designer and controller), so Sonnet is independent of every generator. The Agent spawn was accepted by the spawn-pin hook. Both answers recorded here.
- **Planner and executor:** not spawned. The deliverable of this pick is the split design; S1 has no plan yet, and the 503→504 precedent lands the design, then plans next fire.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · designer `claude:claude-opus-5-5` 33,255 + 19,281 out (cache-read 5.32M) · evaluator Agent `sonnet` 65,000.
- **Metered:** $0.12 (two gemini quorum seats). Budget $5.
- **Operator's standing request met:** the designer ran on its routing-table lane (a `provider:model` recipe, so the claude CLI, not the Agent tool, after the rotation's quota fall-through); the evaluator was spawned with the Agent tool and ran. No role failed to spawn.

**What landed (PR #978; merge `f466a9c6`; four commits, docs only):**
- **`design_docs/planned/w-ui-profile-propose-and-presets.md` (new, r2, 545 lines).**
  - Carries §2.1 (paths, toolchain facts), §2.2 (the V4-sibling `OnboardingAction`, now two kinds: `profile-propose`, `preset-create`), §2.3 (proposal), §2.5 (presets) with threats, laws, gates, sprint split and files.
  - **§3 boundary:** what ships without activation; the interim attended terminal path (`profile activate --dry-run` digest check, `profile activate`, `service stop` + `service start`; there is no `service restart` verb, V20); the interface Phase 2b consumes (a succeeded `profile-propose` receipt, §3.3). No activation kind, restart, fence or reload; no A-vs-B choice.
  - **§2.4:** a preset may name a profile only when health lists the project with a digest equal to the on-disk raw SHA and no exclusion. New finding: the Repos `loaded` badge compares project only (V17, `surface_onboarding.go:97–99`).
  - **§2.5:** start goes through V4 only, via a `/surface?start-preset=<name>` bar prefill that never submits; the #877 `POST /surface/episode-launch` standing-allowance route is refused for this flow (a new preset has no allowance → `AllowanceRequired`).
  - **§2.2.1:** #854 analysed as the nearest precedent; sibling kept (file effect by the runner after a durable claim vs a daemon-side DB row; durable state machine vs an in-memory challenge; own `world-onboarding-action/v1` prefix and counter advance vs a mint-shaped assertion). O03 gains cross-kind arms. **§2.2.2:** the migration is 13 → 14 at this base, number assigned at S2.
  - Walkthrough option (i): the test daemon boots with an active fixture profile; three passkey gestures remain (proposal, preset, V4 start). S6 (agy) deferred; S7 (other detectors) kept last.
- **Parent `w-ui-profile-preset-onboarding.md`:** Status SUPERSEDED with pointers; body unchanged.
- Commits: `c2d37bf0` (r0), `8e661471` (r1), `f882f0b6` (r2).

**Judge (sonnet) PASS 87 on `f882f0b6`:** fidelity 19/20, premises 23/25, carve-out 17/20, soundness 17/20, plannability 11/15. Re-ran 11 V-rows (V05, V13, V16, V17, V22, V25, V28, V30, V31, V33, V34): all MATCH. Carve-out VALID: the objection did not dispute direction; every element of the fix applied; additions beyond its text follow from it, the most inventive being the receipt left-join key.
- **NB1:** the two r2 surfaces (the prefill and the receipt left-join with its terminal-proposal marker) have no gate or mutation in §5 → binding input to the S3/S5 plans (recorded on row 269).
- NB2 `onboarding.ail` absent (an S1 deliverable); NB3 CLAUDE.md pin stale (v0.64.1 vs rc.5); NB4 V33/V34 controller-measured; NB5 no V-row for the prefill's `--launch --headless` (V18 covers it).

**Controller measurements (first-party, at `fb4d1fde`):**

| # | Claim | Command → observed |
|---|---|---|
| M1 | credentials schema | `credentials.go:61 const credentialsSchemaVersion = 13`; comment `:52–60` (10 operator actions, 11 allowances, 12 package reservations, 13 narrow_children); `operator_runner.go:12 operatorSchemaVersion = 10` |
| M2 | #854 grant path | `git show --stat e85b6482`: 5 files; `surface_allowances.go:444–453` synthetic `MintRequestRow{RequestID:"mr-0000000000000000"}` → `authority.JudgeAssertion`; `:52–96` in-memory `allowanceChallengeStore`; `:471–490` daemon-side `GrantAllowance`; routes `daemon.go:1313–1314` |
| M3 | passkey counter | `usePasskey(` in `mint_requests.go:371`, `operator_cas.go:100`, `key_decisions.go:124`, `verb_requests.go:287`; 0 on the allowance path → row 303 |
| M4 | V4 start entry (V33) | `app.js:2726–2733` `/surface` query grammar = {} or brane+at; `:3398–3399` task 1–8192 UTF-8 bytes, no NUL; `:3434/:3443` POST `/surface/operator-actions`; `:3492` `GET /surface/verb.json?q=`; `repos.js` no prefill, `:173` copy box |
| M5 | Repos profile rows (V34) | `surfaceProfileEntry` `:27–36` has no receipt fields; credentials references in `surface_onboarding.go` 0, control 3 in `surface_allowances.go` |

**Gate 3b:** PR #978 CI on head `f882f0b6`: **4/4 at attempt 1** (run 48963884871). Merge: `MERGEABLE CLEAN` with base `fb4d1fde`, merged with `--match-head-commit` → `f466a9c6`; merge tree byte-identical to the head (empty diff). Closing-keyword scan of the title, body and commits: 0 hits (control fired). Secret scan of the PR body and both docs: clean, hits 0, control ok.

**Dev CI on `f466a9c6`:** run 48965790490 confirmed to exist for the merge SHA before polling; **4/4 at attempt 1** (verify, host build + test, race, real-binary) → **LANDED**.

**Ruled out:**
- **Choosing activation option A or B in this doc.** D-WORLD-141 = C puts activation in its own design that measures A first; the split doc only names the interface.
- **Reusing #854's allowance ceremony for onboarding.** Its effect is a daemon-side DB row from an in-memory challenge judged as a mint request; onboarding needs a runner-side file write after a durable claim, and a distinct proof domain (§2.2.1).
- **Folding the #854 counter/domain findings into the doc.** They are pre-existing properties of HEAD, so they became row 303, not a revision (Gate 2 decomposition rule (c)).
- **A third quorum round or a second designer revision.** The protocol allows one revision and one re-quorum; the r1 objection met the carve-out, and the diet's ceiling is one doc plus one revision.

**Frictions:**
1. **Quorum at N−3 two rounds running.** Ollama Cloud's weekly limit took both open-weight seats and the codex bucket took astra, so one external reviewer decided both rounds. The r1 block landed on surfaces r0 never mentioned, which is what a single reviewer reading a growing doc does. Not a routing change (one instance at this severity), recorded so a recurrence is recognisable. **FLAG (routing-models check rc 1 on this entry):** the fleet `ailang design-quorum` default pool seats `codex:gpt-6.3-astra`, which is outside the D-FLEET-12 OpenAI allowlist (`gpt-6.2-sol`, `gpt-6-luna`, `gpt-6.1-sol`); it was ABSENT on quota both rounds, so it never reviewed. The pool is fleet-owned (harness), so this is reported, not worked.
2. **The parent's line numbers had drifted in nine days** (four of four controller spot checks moved). The directive's "re-measure every claim at HEAD" rule paid for itself: the designer found #877's second start path and the project-only `loaded` badge, both of which changed the design.
3. **The resolver's evaluator reroute assumes an executor ran.** On a design-only iteration the `generator-equals-judge` collision it computes (executor pin vs evaluator pin) does not exist. Recorded both answers; one instance, no skill proposal.

**Process fix:** none.

**Bar-moving check (Gate 5 2c):** the last three landings (519 S2g1, 520 S2g2, 521 row 269 split) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (20 rows, 20 tagged `[PRODUCT]`, 502–521).

**Next:** row 273 S2h waits on **D-WORLD-148**. Meanwhile row 269 **Phase 2a S1 plan** (exact-byte Go preview, terminal-only: `profile preview`, `onboarding.ail` `goPreviewRefusal`, O01/O12), with NB1's gates bound to the S3/S5 plans; then the **Phase 2b activation design** (measure A first). Row 303 and rows 265/266, 297–299, 301, 302 are hygiene under rule (d). Row 151 waits on D-WORLD-146; row 300 needs a measurement first.

## 522 — 2026-12-12 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1 sprint plan LANDED (PR #980): exact-byte Go `profile preview` in four checkpoints S1a–S1d (≈932 of a 1,000 cap, against the design's 350–500); judges sonnet PASS 80 (r1, 0 blocking, nine survivors → E1–E10) and PASS 90 (r2 on the amendments, 0 blocking) [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a (onboarding rig repos from the World UI) now has an executable S1 plan: a terminal-only preview that prints the exact profile bytes `profile init` would write, without running anything or writing a file. S3 will reuse its generator for the browser proposal card.

**Pick:** row 269 Phase 2a S1 plan, which was 521's **Next** (row 273 S2h still waits on D-WORLD-148).
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 134 rows valid, 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`, billing CLEAN, kill switch (`mission-world.disabled`) absent. Directives: #845 had 0 allowlisted comments of 40 (issue-scoped watermark absent, whole issue read). Step 6a: 0 crash and 0 transcript notices (#845 40 comments, #752 46; control 107:4 ok). `mission-world` inbox: 0 unread. No rotation due (#845 created 2026-12-07, 40 comments).
- **Gate 1:** local dev was 6 behind origin (521's own merges); fast-forwarded to `87f507f5` (untracked files only). No open PRs. All 14 skill files match origin in both the resolved symlink copy and the pin copy. Dev CI on `87f507f5`: success, 4 checks, none failing.
- **Already-landed check:** no `*-s1-sprint-plan.md` for this design on origin/dev. **Orphan traces:** none (every slot held 521's landed work).
- **Reality check (controller, at `87f507f5`):** `grep -rn 'runProfilePreview\|"preview"' cmd/ailang-worldd/` → 0 hits, control `runProfileInit` → 2 files; `design_docs/sketches/onboarding.ail` absent (17 sketches); `profile_init.go` 0 commits since `90c7b40a`; `runProfile` :216, `runProfileInit` :238, `runProfileActivate` :848.

**Routing evidence:** base=`87f507f59a58da7ee4e835359c458fc801d068ec`@2026-12-12T14:09:48Z (Gate 1 = Gate 3 snap, no drift); Gate 3b target ``5b8996fef33c70e484af4e974a40befafb1093a4`@2026-12-12T15:32:59Z (this iteration's own merge)`; Gate 4 base=``5b8996fef33c70e484af4e974a40befafb1093a4`@2026-12-12T15:33:13Z`.
- **Resolver (driver env):** `derive-planner-lane.sh` → `opus fail-closed:env-pin`; planner `agent-tool opus fail-closed:env-pin` (codex over ration, `MISSION_ROUTING_NOTE`); executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (not spawned); evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`.
- **Evaluator reroute, both answers:** the resolver computed the collision against the executor pin `claude:claude-sonnet-5-5`, and no executor ran. The only generator was the Opus planner (plus the controller's Opus amendments), so Agent `sonnet` is independent of every generator, as at 521. The spawn-pin hook accepted both Agent spawns.
- **Planner:** Agent `opus`, foreground, slot `plan-1` on `plan/world-iter522-row269-s1` at `87f507f5`: 246,035 tok, 71 tool calls, 1,749 s, `PLAN_STATUS: FINAL`. It also ran one census-measurement sub-agent of its own (it reports 60 tool calls, ~147k tok; that count is the planner's word). Only the two plan files changed; JSON well-formed (`jq -e`).
- **Judge r1:** Agent `sonnet`, foreground, own slot `judge-1` at `0c946951`: 94,434 tok, 17 tool calls, 467 s. **PASS 80**, 0 blocking.
- **Judge r2:** a fresh Agent `sonnet`, own slot `judge-2` at `32d2ce69`, on the controller's amendments only: 52,530 tok, 9 tool calls, 115 s. **PASS 90**, 0 blocking. Its speed was checked against its artifacts (below) before relying on it.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner Agent `opus` 246,035 · evaluator Agent `sonnet` 94,434 + 52,530.
- **Metered:** $0. Budget $5.
- **Operator's standing request met:** the planner ran on its routing-table lane (the resolver's `agent-tool opus`) through the Agent tool. Both evaluator rounds were spawned with the Agent tool, in their own slots. No role failed to spawn. No designer (the design is r2, quorum-reviewed at 521) and no executor this fire.

**What landed (PR #980; commits `0c946951`, `32d2ce69`, `ada26429`; merge `5b8996fe`; docs only):**
- `design_docs/planned/w-ui-profile-propose-and-presets-s1-sprint-plan.md` and `sprint_w-ui-profile-propose-and-presets-s1.json`.
- **Checkpoints** (own changed lines): S1a law floor (sketch `onboarding.ail` with `goPreviewRefusal` + `previewSizeOk`, `verify_ail.sh` Leg 2j with 25 exact names, the five verifygate module pins, semantic-laws binding, Go mirror, `TestProfilePreviewLaws`) 237; S1b shared seam + generator core 232 (246 without the output-cap move); S1c CLI, argument rows, inventory non-mutation, QUICKSTART line + verbatim test ≈229; S1d toolchain/marker/version/output-cap rows ≈220. Per-checkpoint cap 250; sprint cap 1,000 (E6, was 950). Over-cap = stop and report; never trim a witness.
- **Shared seam, extracted not copied** (`profile_init.go`): `proposalBytes` (replaces init's inline marshal+parse :300–307), `assembleProposal` (the toolchain loop out of `proposeProfile` :381–451), `goResolved` (the result half of `resolveInitGo` :582–614).
- **O01:** expected bytes come from a real `profile init` run with a counting fake `go` (counter = 1 proves the instrument is live); preview must match byte-for-byte including the LF; 36 refusal rows each assert class, invocation counter 0 and unchanged inventories.
- **Planner trial (witness-complete, scratch):** 780 + 33 = 813 changed lines; named family 57 PASS / 0 FAIL; `verify_ail.sh` rc 0 (44 modules, Leg 2j 25/25); verifygate rc 0 (169 PASS, 271.5 s); AILANG rc.5 (`109f119`) check clean, verify 2/2, test 27/27, ai-check pass; 38 mutants observed killed. Census moves: `LEG1_MODULES` 17/43 → 18/44; verifygate :96 45/43 → 46/44, :221 43 → 44, :231 45 → 46, :335 43 → 44; semantic-laws 27/21 → 28/22.
- **Premises the planner found false:** design §6's 350–500 target (813 measured); design §7's S1 file table omits `design_docs/semantic-laws.json` and `profile_init_test.go`; Z3 alone does not kill O12's "proof predicate → true" mutant (the plan adds a contract-text check); and the directive's `bounded.py` was not in the scratch dir (the controller's `cp … 2>/dev/null` had failed silently).

**Judges (sonnet).**
- **r1 PASS 80** (fidelity 18/20, premises 14/15, mutation 14/20, sizing 12/15, census/CI 12/15, contract/runner 10/15). Re-measured 12 premises: all MATCH. Applied the trial: 57 PASS / 0 FAIL. 7 named mutants re-run (M15 reader-only removal is an equivalent mutant), 19 own. Survivors: X1 (executable-bit check), X2 (module cache accepts a file), X3/X4 (cap `>` → `>=` at marker read and output), X5 (`--help` exit), X6 (`VERSION` trim), X7 (`go` line equal to the pin), X12 (other-marker loop before the `go.mod` read), X16 (help synopsis), S1 (a weakened sketch conjunct).
- **Controller reproduction** (own scratch copy of the trial, `~/.ailang/state/world-iter522/ctl-scratch/`): control 57 PASS / 0 FAIL; X1 57/0 and X3 57/0, i.e. both survive; file restored byte-identical (`cmp`). → amendments **E1–E10** (witness rows for X1–X7, X12, X16; S1b size; cap 950 → 1,000; M15 equivalence; PATH-`ailang` observation in S1a since CI's `ailang-verify` job does not pin `AILANG_BIN`; O12 claim scoped to whole-predicate replacement; runner ceilings are not measurements).
- **r2 PASS 90** (survivors real 25/25, rows kill 35/35, consistency 18/25, parity 12/15). It wrote the E1–E3 rows into a scratch `TestAmendRows` (7 subtests): control 65 PASS / 0 FAIL; X1, X2, X3, X4 each 63/2 and X12 62/3, with only the claiming E-row failing. **Controller check of r2:** its six logs exist under `~/.ailang/state/world-iter522/judge2-scratch/` and the counts match (`grep -c -- '--- PASS'`/`'--- FAIL'`), mutated file restored (`cmp`). Its non-blocking findings (stale 950 at three plan sites and the JSON `over_cap_rule`; E3's success rows need their own exit-0 loop; X2 must be a relaxation, a deletion does not compile; E5's 232 was deliberate) → refinements E1a/E2a/E3a/E5a/E6a/E8a in `ada26429`.

**Controller legs outside the sandbox** (base `87f507f5`, slot `base-1`, isolated state): whole `cmd/ailang-worldd` rc 0, `ok … 552.181s` (runner `outside-s1.sh` sha256 `9be318ef…`, load 3.9–7.1). The planner's other base readings (`^TestProfileInit` 10 top-level / 18 PASS, broker guard 41 PASS, `verify_ail.sh` rc 0 in ≈47 s with 43 modules) are as it reported.

**Gate 3b:** PR #980 CI on head `ada26429`: **3/4 at attempt 1** — the race leg (run 48988263784) failed on a slow runner: `cmd/ailang-worldd` `panic: test timed out after 15m0s` at 900.139 s (`TestOperatorFilesReconcile/observe_error`, `TestOperatorMintRecovery/abort_rollback`: `context deadline exceeded`), `host/coordinator` `TestPackageScopedConcurrentBudgetReplay/multi-effect-plan`, `host/daemon` 825.6 s. The PR changes no code (`git diff --stat 87f507f5 ada26429 -- . ':!design_docs'` empty, control 2 doc files), and `87f507f5` was 4/4 on dev. `gh run rerun --failed` → attempt 2 → **4/4** (SHA-pinned poll, fresh log path per attempt). `MERGEABLE CLEAN` with base `87f507f5` (dev unmoved), merged with `--match-head-commit` → `5b8996fe`; merge tree byte-identical to the head (empty diff). Closing-keyword scan of the body and commits: 0 hits (control fired). Secret scan of the PR body and both plan files: clean, hits 0, control ok.

**Dev CI on `5b8996fe`:** run 48992080056 confirmed to exist for the merge SHA before polling; **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Running S1a in the same fire.** The 508 precedent lands the plan, then executes next fire. The executor lane today is `claude:claude-sonnet-5-5` (codex over ration), which is also this fire's judge model, so an executor run now would have needed a different judge.
- **Folding the r1 survivors into a planner re-run.** Each has a concrete witness row and a named mutant; the r2 judge confirmed every row kills its mutant, so a second planner run would have bought nothing.
- **Treating the race red as caused by the PR.** Docs-only diff, the same code was green on dev, and the failure is the slow-runner timeout class (rows 247/258/267).

**Frictions:**
1. **The controller's scratch setup failed silently.** `cp …/bounded.py $S/ 2>/dev/null; ls $S` printed an empty listing and the controller still wrote "holds `bounded.py`" into the directive. The planner caught it and copied the file from `world-iter519`. Rule 3a aimed at the controller's own prep: the empty `ls` was the reading. One instance; no rule change.
2. **The design's slice estimate was low again** (350–500 → 813 trial, ≈932 planned): the third design in a row whose slices measured 2–6× their estimate. The cause is the same: witness rows. Recorded so the Phase 2b design sizes from a trial.
3. **Race leg slow-runner red on a docs-only PR** (`cmd/ailang-worldd` at the 15-minute race bound). Same class as rows 247/258/267.

**Process fix:** none. E1–E10 and the r2 refinements bind the S1 plan.

**Bar-moving check (Gate 5 2c):** the last three landings (520 S2g2, 521 row 269 split, 522 S1 plan) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** 0/20 (20 rows, 20 tagged `[PRODUCT]`, 503–522).

**Next:** row 269 Phase 2a **S1a executor run** (law floor: `onboarding.ail`, Leg 2j, the five verifygate pins, semantic binding, Go mirror, `TestProfilePreviewLaws`, E8's PATH-`ailang` observation), then S1b, S1c, S1d. Row 273 S2h waits on **D-WORLD-148**. Then the Phase 2b activation design (measure A first), sized from a trial. Row 151 waits on D-WORLD-146. Hygiene rows 303, 265/266, 297–299, 301, 302 under rule (d); row 300 needs a measurement first.

## 523 — 2026-12-12 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1a LANDED (PR #982): the onboarding refusal law (`onboarding.ail` `previewSizeOk` + `goPreviewRefusal`, Leg 2j, five verifygate pins, semantic binding, Go mirror, `TestProfilePreviewLaws`) in 236 of 250 lines; judge `pi:openrouter/minimax/minimax-m3` PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 is 1 of 4 checkpoints done (236 of the sprint's 1,000-line cap). The refusal law that `profile preview` will obey is now proved in Z3, replayed against its Go mirror, and gated in CI. The command itself arrives in S1b–S1d.

**Pick:** row 269 Phase 2a S1a, which was 522's **Next** (row 273 S2h still waits on D-WORLD-148).
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 134 rows valid, 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`, billing CLEAN, kill switch (`mission-world.disabled`) absent. Directives: #845 had 0 allowlisted comments of 41 (issue-scoped watermark absent, whole issue read). Step 6a: 0 crash and 0 transcript notices (#845 41 comments, #752 46; control 107:4 ok). No rotation due (#845 created Monday 2026-12-07, 41 comments).
- **Gate 1:** local dev = origin/dev = `2c0291d7` (522's record merge). No open PRs. All 14 skill files in the resolved symlink copy match origin. Dev CI on `2c0291d7`: success, 4 checks, none failing.
- **Already-landed check:** no S1a commit on origin/dev (`git log --grep=S1a` shows only row 273's 505 S1a and this plan's own commits). **Orphan traces:** none; every mission slot held 522's landed work and had a clean `git status`.
- **Reality check (controller, at `2c0291d7`):** `design_docs/sketches/onboarding.ail` absent (17 sketches); `runProfilePreview` 0 hits in `cmd/`, control `runProfileInit` 2 files. Code at `2c0291d7` is byte-identical to the plan's base `87f507f5` (`git diff 87f507f5 2c0291d7 -- . ':!design_docs'` = 0 lines).

**Routing evidence:** base=`2c0291d78ccaceeac8577cfd80587ea995100425`@2026-12-12T18:09:58Z (Gate 1; Gate 3 snap identical, no drift); Gate 3b target `bceda2602618358bacae946d8fefca6d180bc262`@2026-12-12T19:00:51Z (this iteration's own merge); Gate 4 base=`bceda2602618358bacae946d8fefca6d180bc262`@2026-12-12T19:02:18Z.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, `MISSION_ROUTING_NOTE`); evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. No designer (design r2 quorum-reviewed at 521) and no planner (plan landed at 522).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`), slot `exec-1` on `sprint/world-iter523-row269-s1a` at `2c0291d7`, bounded 1,800 s: rc 0, 298 s, 17 turns. 32 in + 61,965 cache-create + 915,349 cache-read, 12,797 out (1,425 thinking). Subscription, so $0 metered; the CLI reported a $0.47 list-price equivalent. `STATUS: DONE`, no git writes, `.snap/S1a/` byte-identical to the tree (`cmp` ×6).
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3` (probe rc 0), own slot `judge-1` at `b0808e8b`, `--max-seconds 3600 --tool-stall-seconds 900` (2× would be 440 s from the 220 s base verifygate run; 3× for a load of 10–19 during the concurrent controller legs, with a 900 s floor). Verdict `ok`, fenced, 1,109 s, 215 tool executions, 217 turns, 534,425 in + 15,523,072 cache-read + 49,032 out. **$1.15 metered** (OpenRouter, from the NDJSON `usage.cost`). The PI handshake preamble was delivered verbatim. Its tree was restored (`git diff --quiet`; only `.judge/` untracked).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 990,143 · evaluator `pi:openrouter/minimax/minimax-m3` 16,106,529.
- **Metered:** $1.15 (evaluator) + $0.0002 (evaluator probe). Budget $5.
- **Operator's standing request met:** both spawned roles ran on the routing table's resolved lanes, as the resolver output said, and each used its lane's own recipe (the resolver answered `recipe`/`reroute <provider:model>`, so the Agent tool was not a valid path for either). The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No role failed to spawn.

**What landed (PR #982; commits `b0808e8b` S1a, `e0cc04bf` plan E11; merge `bceda260`):**
- `design_docs/sketches/onboarding.ail` (new, the trial file verbatim, sha256 `80e812e1…`): `previewSizeOk` (5 rows) and `goPreviewRefusal` (20 rows, codes 0–9 in precedence order). Each has a Z3 `ensures`.
- `scripts/verify_ail.sh`: `LEG1_MODULES` 43 → 44, a `REQUIRED_VERIFIED` entry, and Leg 2j (25 exact names).
- `host/verifygate/module_manifest_gate_test.go`: the five pins (46/44, 44 modules, 46, 44, the verbatim line) in the same commit.
- `design_docs/semantic-laws.json`: bindings 27 → 28, sources 21 → 22.
- `cmd/ailang-worldd/profile_preview.go` (new, the Go mirror only). Its header says the command arrives in S1b–S1d. `previewOverCap` is left out because nothing uses it yet.
- `cmd/ailang-worldd/profile_preview_test.go` (new): `TestProfilePreviewLaws` replays 25 rows, covers all 10 classes, pins `previewReadCap == 65536`, and checks that the `ensures` text names all ten facts.
- The plan gained a section on the S1a findings and **amendment E11**.
- Numstat: 62 + 61 + 4 + 59 + 15 + 35 = **236** own changed lines (cap 250). Sprint running total 236 of 1,000.

**Gates (executor, then controller outside any sandbox).**
- The executor ran its fast gate on the pin: check clean, verify 2/2, test 27/27, ai-check pass. semantic-share rc 0. `onboarding_gate` printed `true`. `verify_ail.sh` rc 0 (44 modules, Leg 2j 25/25). `TestModuleManifest*` 5/5. fmt, vet, linux vet and the compile fence were clean. **E8:** the PATH `ailang` `v1.0.0-116-g830bd20897` agrees with the pin (check clean, verify 2/2).
- **Controller legs** (runner `~/.ailang/state/world-iter523/run-scratch/outside-s1.sh`, sha256 `7a485c33…`, re-pinned to base `2c0291d7`; see friction 1), on `b0808e8b` at load 10–19, all rc 0:
  - named-s1a (1 PASS, "25 sketch rows replayed") and profileinit (18 PASS)
  - verify_ail (44 modules, Leg 2j 25/25, "16 required identities verified, 42 named tests pass")
  - semantic-share, lawratchet, fmt, vet, vet-linux, compile, no-exec-site
  - broker-guard (41 PASS) and context-roots
  - whole `host/verifygate` (228.3 s) and whole `cmd/ailang-worldd`
- **Base legs** on `2c0291d7`, run first to baseline the directive's gate list: verify_ail, semantic-share, compile, profileinit (18), lawratchet and whole verifygate (220.3 s) were all rc 0. `go vet` and the linux vet were rc 0 when run directly (see friction 1).

**Mutants.**
- **Executor**, on a scratch copy: it killed all seven plan mutants (M29, M30, M31, M32b, M32c, M33 and the Leg-2j sentinel) and proved each restore with `cmp`.
- **Judge**, in its own slot: it ran 15 mutants, the plan's seven plus eight of its own. 12 were killed and 3 survived:
  - **MY-3** (a `previewClass` string changed) survives, because the laws test counts the classes and never checks their spelling.
  - **MY-5** (one `ensures` conjunct dropped) survives, which E9 accepts.
  - **MY-7** (the onboarding `REQUIRED_VERIFIED` entry dropped) survives.
- **Two plan claims were wrong.** Executor and judge each found both independently:
  - M32c raises no parse error on rc.5, because `--` comment lines are legal. It still dies, through the Go test and through `verify_ail.sh` Leg 1, because `ailang verify` reports the literal-true `ensures` as `skipped`.
  - M31 has one killer only, the Go test, because `ailang verify` still reports an un-exported law as verified.

**Judge (`pi:openrouter/minimax/minimax-m3`): PASS 92, 0 blocking.** Fidelity 25/25, gates 12/15, mutation 26/30, census/CI 15/15, report honesty 14/15. It re-measured every census value: LEG1 44, 9 `Leg 2[a-z]` headers, bindings/sources 28/22, five pins.

**Controller check of the judge.** The judge's findings were reproduced before acting on any of them:
- **The judge's `verify_ail.sh` rc 1 was a sandbox artifact.** The judge called it "pre-existing", but it is not: outside the sandbox `verify_ail.sh` is rc 0 on `b0808e8b` (controller leg, plus a scratch-copy control run) and rc 0 on base `2c0291d7`. Inside the pi sandbox the world-package `pkg quality --json` step fails to parse ("Extra data: line 1 column 5"). Its three `TestModuleManifestRejects*` failures (`diff: /dev/fd/63: Operation not permitted`) are likewise sandbox-only. It labelled those correctly; the whole-verifygate controller leg is green.
- **MY-3 reproduced.** On a scratch copy the control was rc 0, and the mutant `"toolchain-unpinned"` → `"toolchain-pinned"` was also rc 0, i.e. it survives. The file was restored (`cmp`). The trial's S1c/S1d refusal rows assert `refused ("+r.class+": `, so those rows kill it. **E11** binds S1c and S1d to observe one class-string mutant per class.
- **MY-7 confirmed by reading the code.** `verify_ail.sh:480` is `required = REQUIRED_VERIFIED.get(mod, set())`, so a missing entry imposes no requirement, for every sketch. It predates S1. → **row 304** (hygiene).

**Gate 3b:** PR #982 CI on head `e0cc04bf` (run 49011575007, `pull_request`, existence confirmed for the full head SHA before polling): **4/4 at attempt 1** (`ailang-code verify gate`, which runs the newest released ailang, `go host build + test gate`, `go race gate`, `go real AILANG binary gate`). `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `2c0291d7`; merged with `--match-head-commit` → `bceda260`; merge tree byte-identical to the head (0-line diff). Closing-keyword scan of the commit messages and PR body: 0 hits (known-bad control fired). Secret scan of the PR body and the 7 committed files: clean, hits 0, control ok. **Dev CI on `bceda260`:** run 49013467105 confirmed to exist (4 jobs) before polling; **4/4 at attempt 1** → **LANDED**. A GitHub connectivity drop (`i/o timeout` on `api.github.com`) during the dev poll cleared on its own; the bounded poller kept polling straight through it.

**Ruled out:**
- **Folding MY-3 into S1a with an extra assertion.** The plan's S1c/S1d rows already assert class strings in the CLI's stderr, which is the place the strings are consumed. A laws-test spelling check would duplicate them, so E11 binds the observation instead.
- **Treating the judge's `verify_ail.sh` rc 1 as pre-existing.** It is rc 0 outside the sandbox on both base and head.
- **Running S1b in the same fire.** One backlog item per iteration, and S1b is a separate 232-line executor run.

**Frictions:**
1. **The planner's runner treats a clean `go vet` as an instrument failure.** A clean vet prints nothing, and `finish()` writes rc 4 for an empty log, so the `vet` and `vet-linux` legs read rc 4 on a clean base. The controller ran both directly (rc 0) and patched its iteration copy so each leg echoes a marker. Separately, **the controller edited that runner while bash was still executing it**, so bash read shifted bytes and printed a syntax error after the last leg. No reading was affected, but scripts must be edited only when no run is using them.
2. **The controller hand-typed a SHA for the judge-slot `acquire`** (`failed:unknown_sha`). The retry used `rev-parse`. This is rule 3b(v)(b) aimed at the controller's own input, and it was caught because the helper refuses.
3. **The pi judge's sandbox cannot run `verify_ail.sh`'s world-package step or bash `<(…)` under `exec.Command`.** Two of its gates are therefore uninformative inside the sandbox. The controller's out-of-sandbox legs cover both. Instance 1 for this lane on World; recorded so a second instance is recognisable.

**Process fix:** none. E11 binds the S1c/S1d plans.

**Bar-moving check (Gate 5 2c):** the last three landings (521 row 269 split, 522 S1 plan, 523 S1a) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (20 rows, all tagged, window 504–523; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1b executor run** (shared seam `proposalBytes`/`assembleProposal`/`goResolved` + exact-byte O01 core, 232 of 250; E5 says to move the parser row to S1d if it measures over), then S1c, S1d (E1–E4, E11). Row 273 S2h waits on **D-WORLD-148**. Then the Phase 2b activation design (measure A first), sized from a trial. Row 151 waits on D-WORLD-146. Hygiene rows 304, 303, 265/266, 297–299, 301, 302 under rule (d); row 300 needs a measurement first.

## 524 — 2026-12-12 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1b LANDED (PR #984): the shared seam (`proposalBytes`, `assembleProposal`, `goResolved`) and the generator core (`previewGoProposal`, `TestProfilePreview` O01 core through a direct call) in 215 of 250 lines; judge Agent `opus` PASS 93, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 is 2 of 4 checkpoints done (451 of the sprint's 1,000-line cap). Preview's bytes now come from the same builder `profile init` uses, and a test proves they equal real init's file byte for byte. The command arrives in S1c, and its checks in S1d.

**Pick:** row 269 Phase 2a S1b, which was 523's **Next** (row 273 S2h still waits on D-WORLD-148).
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 134 rows valid, 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`, billing CLEAN, kill switch (`mission-world.disabled`) absent. Directives: #845 had 0 allowlisted comments of 43 (issue-scoped watermark absent, whole issue read). Step 6a: 0 crash notices; **1 transcript-scan notice** on #845 (in window, fire `world-1797098934-59409`, i.e. iteration 523; key names only in the private controlplane notice). `mission-world` inbox: 0 unread. No rotation due (#845 created Monday 2026-12-07, 43 comments).
- **Gate 1:** local dev `2c0291d7` was 5 commits behind origin/dev `cbb825cc` (523's two merges), so mission state was read from origin. No open PRs. Dev CI on `cbb825cc`: 4 checks, all success. The running skill is the resolved symlink target in the ailang checkout, read directly.
- **Already-landed check:** `git log origin/dev --grep=S1b` showed only row 273's 507 S1b and this plan's own commits. **Orphan traces:** none. Every mission slot held 523's landed work, with no tracked changes.
- **Reality check (controller, at `cbb825cc`):** `previewGoProposal|assembleProposal|proposalBytes|goResolved|pinnedGo` had 0 hits in `cmd/ailang-worldd/`; the control `goPreviewRefusal` had 13. The base's non-docs code is byte-identical to S1a's commit `b0808e8b` (`git diff b0808e8b cbb825cc -- . ':!design_docs'` = 0 lines), on which 523's whole-package legs were green.

**Routing evidence:** base=`cbb825cc705ceb48cd692739a03c73099a5dc868`@2026-12-12T22:09:57Z (Gate 1; the Gate 3 snap was identical, so no drift); Gate 3b target `fa2ba187fae5ea1a9ecf9de23f2e3b92e97356bd`@2026-12-12T22:48:56Z (this iteration's own merge); Gate 4 base=`fa2ba187fae5ea1a9ecf9de23f2e3b92e97356bd`@2026-12-12T22:49:04Z.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`, **but `openrouter` is in `MISSION_OVER_RATION` this fire** (`codex openrouter google`; it was `codex google` at 523). The next `MISSION_EVALUATOR_FALLBACK` entry, `claude:claude-sonnet-5-5`, is the executor's own model, so the judge went to the next one: **Agent `opus`**. There was no designer (design r2 quorum-reviewed at 521) and no planner (plan landed at 522).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`), slot `exec-1` on `sprint/world-iter524-row269-s1b` at `cbb825cc`, bounded at 1,800 s. Result: rc 0, 231 s, 20 turns. Tokens: 32 in + 70,869 cache-create + 955,956 cache-read + 17,427 out (2,191 thinking). Subscription, so $0 metered. `STATUS: DONE`, no git writes, and `.snap/S1b/` was byte-identical to the tree (`cmp` ×4).
- **Evaluator:** Agent `opus` (`general-purpose`, foreground), own slot `judge-1` at `3f2d1ca1`: 577 s, 35 tool uses, 110,323 tokens. It restored its tree (`git diff --quiet` rc 0, porcelain empty). The harness blocked it from writing `.judge/REPORT.md`, so the controller saved its report to `~/.ailang/state/world-iter524/judge-REPORT.md`. Its mutant driver and per-mutant logs are in `/tmp/claude/`, and the controller read `mut-batch1.txt`/`mut-batch2.txt` (41 lines) against its summary before trusting it.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,044,284 · evaluator Agent `opus` 110,323.
- **Metered:** $0. Budget $5.
- **Operator's standing request met:** every role ran on the lane the routing table resolved. The executor used its `recipe` lane, so the Agent tool was not a valid path for it; the judge used the Agent tool (opus) after the resolver's reroute target was found over ration. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model (same vendor, because the only other-vendor entry was over ration). No role failed to spawn.

**What landed (PR #984; commits `3f2d1ca1` S1b, `7d71b916` plan E12; merge `fa2ba187`):**
- `cmd/ailang-worldd/profile_init.go` (+42/−21): `proposalBytes` (marshal + `ParseExecProfile`), `assembleProposal` (the toolchain loop, with the resolver passed as a closure) and `goResolved` (the Go `initResolved` literal plus a `source` string for the note). Init's call sites use them. Init's parse-failure wording is re-ordered to the trial's form.
- `cmd/ailang-worldd/profile_init_test.go` (+2/−1): `TestProfileInitGoRepo` pins `"go: go env in the root gave GOROOT "` (M38 witness).
- `cmd/ailang-worldd/profile_preview.go` (+49/−4): `pinnedGo`, `previewRefusal`, `previewCheck`/`newPreviewCheck`/`refuse`, and `previewGoProposal`, which assembles and parses through init's builder. A failure is refused `unrepresentable` through `goPreviewRefusal`. The header says what S1b ships and that the command and its checks arrive in S1c–S1d.
- `cmd/ailang-worldd/profile_preview_test.go` (+95/−1): `previewFix`/`newPreviewFix`/`invocations` and `TestProfilePreview`. It asserts:
  - the expected bytes come from real init, and the counter reads 1, then 0;
  - preview equals init's file and ends in `}\n`;
  - the shared builder's bytes are equal too;
  - init's file is still equal when `go env` prints unclean paths;
  - a go-root containing `:` gives `unrepresentable`.

  The executor also removed a dangling trailing comment that S1a had left, which named the S1c quickstart test.
- Plan: section "S1b execution findings and amendment E12".
- Numstat: 63 + 3 + 53 + 96 = **215** own changed lines (cap 250, estimate 232). Sprint running total 451 of 1,000.

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:** both `onboarding_gate` runs printed `true`. `^TestProfileInit` showed 10 top-level PASS, 18 PASS in all, 0 FAIL. fmt, vet, linux vet and the compile fence were clean. No-exec-site found 0 hits (control 2). Broker guard 41 PASS; context roots PASS.
- **Base legs** on a pristine `base` slot at `cbb825cc` (rule 3e), all rc 0: profileinit 18, broker-guard 41, context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
- **Controller legs** (runner `~/.ailang/state/world-iter524/run-scratch/outside-s1.sh`, re-pinned to base `cbb825cc`, with `profile_init_test.go` added to its fmt list) on `3f2d1ca1` at load 4–6, all rc 0:
  - named-s1b (2 PASS) and profileinit (18 PASS)
  - broker-guard (41 PASS) and context-roots
  - no-exec-site, boundary, fmt, vet, vet-linux, compile
  - whole `cmd/ailang-worldd`: `ok … 438.055s`, 0 FAIL

**Mutants.**
- **Executor** (on a scratch copy; control 20/0): M34 (4 killers), M35, M36, M37, M38, M19 and M17 were all killed, and each sole killer was as the plan said. The null mutant M28 survived. Its diff-anchored extras D2–D5 and D7–D10 were killed. D1 survived (the preview note's source string, which is discarded) and so did D6 (init's parse-failure suffix, which nothing pins).
- **Judge**, in its own slot: 41 instruments (control 20/0). All seven plan mutants died with the executor's counts, M01 died on the counter, and the null mutant survived. The guards are load-bearing: the byte compare is M19's only killer, and the `}\n` check is the only killer of a trimmed LF.
- **Judge survivors:**
  - **J16:** `refuse` hard-codes `unrepresentable` and survives, because S1b has one refusal path.
  - **J26:** `previewGoProposal` ignores its `project` argument and survives, because every success path uses `go-fixture`.
  - **J07–J09:** changing `GOPROXY`, or dropping `GOFLAGS`/`GOTELEMETRY`, survives.
  - Equivalent in S1b: J13, J15, J20 (D6), J21 (D1).

**Judge (Agent `opus`): PASS 93, 0 blocking.** Fidelity 23/25, gates 15/15, mutation 26/30, size/census 15/15, honesty 14/15. It built base and head `profile init` binaries and ran them on five fixtures. Bytes, stdout and exit codes were identical, except for the parse-failure stderr wording. Claims audit: the executor placed the quickstart test in S1d (the plan says S1c) and did not mention J16 or J26. Every other number matched.

**Controller check of the judge.** The findings were reproduced on scratch copies before acting on any of them (`~/.ailang/state/world-iter524/ctl-scratch/repro.sh`; head control 20/0; restores proved with `cmp`):
- **J26 reproduced** (`assembleProposal(project,` → `assembleProposal("go-fixture",`): 20/0, survives → **E12(a)** binds S1c to a second-project success comparison against real init.
- **J16 reproduced** (`goPreviewRefusal(c.f)` → `previewUnrepresentable` in `refuse`): 20/0, survives → **E12(b)** binds S1c to observe it killed by the argument rows (E11's class-string assertions).
- **J07 reproduced at head AND base** (`"GOPROXY": "off"` → `"direct"`): 20/0 at head, 19/0 at base. It predates S1 → **row 305** `w-profile-init-go-env-pins` (hygiene).
- **M37's killer nuance** (init's non-zero exit, not the final compare) was not re-measured. It does not change the verdict, since M37 is killed either way.

**Gate 3b:** PR #984 CI on head `7d71b916`: run 49034605943 (`pull_request`, existence confirmed for the full head SHA before polling): **4/4 at attempt 1** (`ailang-code verify gate`, `go host build + test gate`, `go race gate`, `go real AILANG binary gate`). `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `cbb825cc`; merged with `--match-head-commit` → `fa2ba187`; merge tree byte-identical to the head (0-line diff); no issue closed. Closing-keyword scan of the commit messages and PR body: 0 hits (known-bad control fired). Secret scan of the PR body, both commit messages and the 5 committed files: clean, hits 0, control ok. **Dev CI on `fa2ba187`:** run 49036479719 (`push`) confirmed to exist before polling; **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Routing the judge to `pi:openrouter/minimax/minimax-m3` as the resolver printed.** Its bucket is in `MISSION_OVER_RATION`, and gate-3-route says to skip an over-ration lane. The next fallback, `claude:claude-sonnet-5-5`, is the generator.
- **Adding J26/J16 witnesses to S1b.** S1b's cap had room (35 lines), but the plan assigns argument shape and the CLI success path to S1c, where both kills fall out naturally. Adding them here would rewrite S1c's lines.
- **Pinning init's re-ordered parse-failure wording (D6) in S1b.** No test reaches that branch with a parser-refused proposal. A witness would need a new init fixture outside S1b's allocation, and the judge rated the change non-blocking.
- **Running S1c in the same fire.** One backlog item per iteration.

**Frictions:**
1. **The resolver's evaluator reroute names a lane the driver has already marked over ration.** `resolve-role-spawn.sh evaluator` printed `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge` while `MISSION_OVER_RATION` held `openrouter`. The `recipe … over-ration-reroute:<bucket>` path exists for table lanes, but this reroute did not consult the ration. The controller applied gate-3-route's skip-over-ration rule by hand. The code is `head=${FALLBACK%%,*}` with no `_rs_over` or family check. **Escalated, not fixed:** fleet ticket `resolver:evaluator-reroute-ignores-over-ration` (`--blocking none`), recorded as queue row 306 `[HARNESS]`.
2. **The Agent-tool judge could not write its report file** ("the harness blocks subagents from creating report files"). Its logs under `/tmp/claude/` were written, so the block seems to apply to the report path or to the Write tool, not to Bash. The controller saved the report from the judge's final message. Instance 1.
3. **The executor finished in 231 s,** well inside its 30-minute cap, and the controller checked for the fast-run false-green shape before trusting it: a non-empty diff, a report with real counts, and snapshots byte-identical. No false green.

**Process fix:** none. E12 binds the S1c plan.

**Bar-moving check (Gate 5 2c):** the last three landings (522 S1 plan, 523 S1a, 524 S1b) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (20 rows, all tagged, window 505–524; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1c executor run** (CLI dispatch and help, `runProfilePreview`, argument facts, inventory non-mutation, 13 argument rows + P1, the QUICKSTART block and its verbatim test; E4 X5/X16, E11, E12; ≈237 of 250). Then S1d (E1–E4, E11). Row 273 S2h waits on **D-WORLD-148**. Then the Phase 2b activation design (measure A first), sized from a trial. Row 151 waits on D-WORLD-146. Hygiene rows 305, 304, 303, 265/266, 297–299, 301, 302 under rule (d); row 300 needs a measurement first.

## 525 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1c LANDED (PR #986): the `profile preview` command and its argument shape (dispatch/help, `runProfilePreview`, argument checks, CLI success + second-project row + 14 argument rows + P1) in 210 of 250 lines after an E13 re-split; judge `pi:openrouter/minimax/minimax-m3` PASS 86, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 now has 3 of 5 checkpoints done; E13 added S1e. The sprint stands at 661 of 1,000 lines. `ailang-worldd profile preview` now exists. It refuses a missing or malformed argument with a one-line class-prefixed reason, and on success it prints the bytes `profile init` would write. S1d adds the toolchain, marker, version and output-cap checks. S1e adds the QUICKSTART line and the test that runs it verbatim.

**Pick:** row 269 Phase 2a S1c, which was 524's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 134 rows valid, 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 44. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices and 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, i.e. iteration 523; already reported at 524).
  - `mission-world` inbox: 0 unread. No rotation due (#845 opened Monday 2026-12-07).
- **Gate 1:** local dev `2c0291d7` was 9 commits behind origin/dev `591f3f4a` (523's and 524's merges), so mission state was read from origin.
  - No open PRs.
  - Dev CI on `591f3f4a`: 4 checks, all success.
  - Skill drift: no copy of the 14 files differed from origin. Both the resolved symlink target and the pin copy were checked.
- **Already-landed check:** `git log origin/dev --grep=S1c` showed only plan commits.
- **Orphan traces:** none. `exec-1` held 524's landed S1b branch.
- **Reality check (controller, at `591f3f4a`):** `runProfilePreview` had 0 hits in `cmd/ailang-worldd/`; the control `previewGoProposal` had 5. The base's non-docs code is byte-identical to 524's merge `fa2ba187` (0-line diff).

**Routing evidence:** base=`591f3f4a8ff9502abf5c2f38ff4df432cdc12a1c`@2026-12-13T02:10:04Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target `ebec8f6e5afe747e36928dee6660bc66d1d717ca` (this iteration's own merge). Gate 4 base=`ebec8f6e5afe747e36928dee6660bc66d1d717ca`.
- **Resolver (driver env):**
  - Executor: `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`).
  - Evaluator: `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex google` this fire, so `openrouter` was in ration and the reroute target was used as printed.
  - No designer (design r2 was quorum-reviewed at 521) and no planner (the plan landed at 522; E13 is a controller re-split, which the plan's over-cap rule assigns to the controller).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`), in slot `exec-1` on `sprint/world-iter525-row269-s1c` at `591f3f4a`, bounded at 1,800 s per run.
  - **Run 1:** rc 0, 84 s, 13 turns, 619,499 tokens. It returned `STATUS: CAP-EXCEEDED` at 266 lines with no gates run, which is correct under the over-cap rule; the controller re-measured the numstat. It also reported that the help and QUICKSTART text claim S1d's reads.
  - **Run 2 (E13 directive):** rc 0, 829 s, 14 turns, 720,159 tokens. `STATUS: DONE`, no git writes, and `.snap/S1c/` was byte-identical to the tree (`cmp` ×3).
  - Both runs were on the subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, run in its own slot `judge-1` at `6ea598b1` with `--max-seconds 3600 --tool-stall-seconds 900`.
  - Probe rc 0. The bare `pi` probe was used: `mission_scoped_run.sh pi-role -- pi …` refused with rc 64, "unsupported role lane".
  - Verdict `ok`, fenced, 1,494 s, 190 tool executions, 191 turns. Tokens: 209,319 in + 13,519,360 cache-read + 37,563 out. **$0.92 metered** (NDJSON `usage.cost`).
  - The PI handshake preamble was delivered verbatim. The judge's tree was restored (`git diff --quiet` rc 0; only `.judge/` untracked).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,339,658 (2 runs) · evaluator `pi:openrouter/minimax/minimax-m3` 13,766,242.
- **Metered:** $0.92 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the routing table resolved, each through its own lane's recipe. The resolver answered `recipe` / `reroute <provider:model>`, so the Agent tool was not a valid path for either. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No role failed to spawn.

**What landed (PR #986; commits `81af995f` S1c, `6ea598b1` plan E13, `555856c0` plan E14; merge `ebec8f6e`):**
- `cmd/ailang-worldd/profile_init.go` (+9/−1): the usage line `<init|preview|list|activate>`, the preview synopsis, a four-line help paragraph that states only what S1c does, and `case "preview"`.
- `cmd/ailang-worldd/profile_preview.go` (+68/−5):
  - `runProfilePreview`: a flag set with output to `io.Discard`; `--help` prints `profileHelp` and exits 0; a flag-parse failure gives `argsValid=false`; then the missing-argument loop, then the positional check; a refusal prints one line and exits `exitUsage`; success writes the bytes.
  - The argument checks in `previewGoProposal`: project grammar, clean absolute `--repo`/`--go-root`/`--go-mod-cache`, `go/version` full release, and an `Lstat`-directory `--repo`.
  - The header comment is updated and true.
- `cmd/ailang-worldd/profile_preview_test.go` (+125/−2):
  - `inventory`, `runPreviewCLI` and the needed helpers.
  - The CLI success path: exit 0, empty stderr, init's bytes, counter 0, and the repo, module cache (including GOROOT) and HOME inventories unchanged.
  - The second-project row (E12a), the `--help` and synopsis assertions (E4 X5/X16), and 14 argument rows + P1, each asserting exit `exitUsage`, empty stdout, the class-prefixed stderr, counter 0 and unchanged inventories.
  - S1b's assertion lines are unchanged (E12c).
- Plan: sections "S1c re-split: amendment E13" and "S1c execution findings and amendment E14".
- Numstat: 10 + 73 + 127 = **210** own changed lines (cap 250, estimate ≈237 before E13). The sprint running total is 661 of 1,000, and the new estimate is ≈945.

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:**
  - `onboarding_gate` printed `true` for both `TestProfilePreview` and `TestProfilePreviewLaws`.
  - `^TestProfileInit`: 10 top-level PASS, 18 in all, 0 FAIL. `TestProfilePreview`: 16 PASS (the test, 14 rows and P1).
  - fmt, vet, linux vet and the compile fence were clean. No-exec-site found 0 (control 2).
  - Broker guard: 41 PASS. Context roots: PASS. QUICKSTART is unchanged (rc 0).
- **Base legs** on a pristine `base` slot at `591f3f4a` (rule 3e), all rc 0: named-s1b (2), profileinit (18), broker-guard (41), context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
- **Controller legs** ran on `6ea598b1`. The runner is `~/.ailang/state/world-iter525/run-scratch/outside-s1.sh`, re-pinned to base `591f3f4a`. The load was about 26–32, because the judge was running at the same time.
  - All rc 0: named-s1b (17 PASS), profileinit (18), broker-guard (41), context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
  - **Whole `cmd/ailang-worldd`, attempt 1:** rc 1, `panic: test timed out after 10m0s`. The running test was `TestEpisodeResumeDeclineAndRefusals/decline`, 1 s in, which S1c does not touch.
  - **Attempt 2:** the identical command at load ≈5 gave `ok … 491.475s` (rc 0). The same package took 438 s at load 4–6 at 524.

**Mutants.**
- **Executor** (run 2, on a scratch copy; control 35/0): killed M01–M12 (each M03–M12 by its own row; M02 by `no --go-version` and P1), M18, J26, J16 (16 fails), X5, X16, and the E11 spellings for `missing-argument`, `invalid-argument` and `unrepresentable`. The null mutant M28 survived.
  - Six classes have no S1c row yet: `toolchain-unpinned`, `toolchain-changed` and four `marker-*` classes. Their rows belong to S1d.
  - Diff-anchored: D1, D2, D4–D6, D8, D9 and D11–D13 were killed. D3, D7 and D10 survived.
- **Judge**, in its own slot: 48 mutants (control 35/0). It reproduced every plan mutant with the executor's counts, plus D3, D7 and D10.
  - It added 12 of its own. Equivalents in S1c: OWN-SWAP (positional check after the generator; both are `invalid-argument`) and D5 (reordered version checks).
  - It also hand-ran a built binary: one success, with bytes matching init on the same repo apart from the pinned facts, and two refusals.

**Judge (`pi:openrouter/minimax/minimax-m3`): PASS 86, 0 blocking.**
- Scores: fidelity 22/25, gates 12/15 (the broker guard is `UNINFORMATIVE UNDER SANDBOX`, a bind denial), mutation 25/30, size/census 14/15, honesty 13/15.
- Claims audit: every executor count matched. Its honesty deductions were that the executor did not name a sub-row for M01, and did not probe witness redundancy.

**Controller check of the judge.** Its findings were reproduced on a scratch copy of `6ea598b1` before acting (`~/.ailang/state/world-iter525/ctl-scratch/repro.sh`; control 35/0; restores proved with `cmp`):
- **D3 reproduced** (`info, err := os.Lstat(repo); err != nil || !info.IsDir()` → `info, _ := …; !info.IsDir()`): 35/0, survives. The committed code is safe. A built binary refused `--repo /nonexistent/x` with `invalid-argument`, exit 1, and no panic. → **E14(a)** binds S1d to add a nonexistent `--repo` row.
- **D7 reproduced** (usage line without `preview`): 35/0, survives. → **E14(b)** binds S1d to assert the usage line.
- **D10** (`fs.SetOutput(io.Discard)` removed) is accepted. The flag package would write to the process's real stderr, and the CLI's own writers cannot observe that.

**Gate 3b:**
- PR #986 CI on head `555856c0`: run 49059722646 (`pull_request`; existence confirmed for the full head SHA before polling): **4/4 at attempt 1**.
- `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `591f3f4a`; merged with `--match-head-commit` → `ebec8f6e`; merge tree byte-identical to the head (0-line diff); no issue closed.
- Closing-keyword scan of the three commit messages and the PR body: 0 hits (the known-bad control fired). Secret scan of the PR body, the three commit messages and the four committed files: clean, hits 0, control ok.
- **Dev CI on `ebec8f6e`:** run 49061372733 (`push`, existence confirmed before polling): **3/4 at attempt 1**. `go host build + test gate` failed on `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (`daemon teardown = {PGID:75147 Status:abandoned}, <nil>, active=0`, `workspace_exec_long_test.go:68`), which is row 299's known flake: the diff has 0 lines under `host/`, the race gate passed in the same run, and the PR head was 4/4. `rerun --failed` → **4/4 at attempt 2** → **LANDED**. The instance is recorded on row 299 (the first in the go host job).

**Ruled out:**
- **Landing S1c at 266 lines with a recorded overrun.** The plan's checkpoint cap is hard, and it hands the re-split to the controller.
- **Moving the quickstart parts into S1d.** S1d would then reach about 275 lines, over its own cap. A small S1e after S1d also lands the quickstart's read sentence when it becomes true.
- **Adding the D3/D7 witnesses to S1c after it was judged.** That would change judged code. Both are about 3 lines in S1d's allocation.
- **The judge's OWN-INV2, OWN-COUNTER, OWN-CLI and OWN-NOCHECK as witness gaps.** Each deletes a test assertion, and that passes on correct code by construction. The real point is narrower: in S1c the counter and inventory checks have no production mutant only they kill, because every refusal happens before any read. S1d's reads give them that work.
- **Attributing the first whole-package red to S1c.** It was Go's package timeout at load ≈30, with an untouched test running for 1 s, and the identical command passed at load ≈5.
- **Running S1d in the same fire.** One backlog item per iteration.

**Frictions:**
1. **The plan's S1c estimate (≈237) missed by 29 lines (266).** The trial's quickstart parts were about 52 lines against the plan's 11 + ≈38, and the helpers about 40 lines. The over-cap rule worked as designed: the executor stopped after 84 s, and the re-split cost one extra 14-minute run. Instance 1.
2. **The runner's `cmdworldd` bound (1,500 s through `bounded.py`) could never be reached.** `go test`'s own 600 s default fires first, so the real bound was 600 s, and it reddened at load ≈30. **Process fix:** the iteration-525 runner copy, which later iterations copy forward, now passes `-timeout 1450s` (cmdworldd) and `-timeout 740s` (verifygate).
3. **`mission_scoped_run.sh pi-role -- pi …` refused the bare pi probe** (rc 64, "unsupported role lane"). The driver's own `_mc_probe_pi` form, bare `pi --no-tools --no-extensions`, worked. The skill's pi probe line names no wrapper, so this is a recipe gap rather than a defect. Instance 1, recorded only.

**Process fix:** the runner `-timeout` (friction 2). E13 and E14 bind the rest of the sprint.

**Bar-moving check (Gate 5 2c):** the last three landings (523 S1a, 524 S1b, 525 S1c) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (20 rows, all tagged, window 506–525; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1d executor run**. It covers the toolchain, marker, version and output-cap checks, `previewRead`, and 23 refusal rows plus P2–P6, under E1–E4 (X6/X7), E11 (every remaining class gets a killing row), E13(c) (the help read/cap sentences) and E14 (the nonexistent-`--repo` row and the usage-line assertion); about 226 of 250 lines. Then **S1e**: the QUICKSTART block and `TestProfilePreviewQuickstartLineRunsVerbatim`, from `world-iter525/exec-scratch/deferred-S1e/`, plus the refusal-class sentence; about 58 lines.
- Row 273 S2h waits on **D-WORLD-148**.
- Then the Phase 2b activation design (measure A first), sized from a trial.
- Row 151 waits on D-WORLD-146.
- Hygiene rows 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 526 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1d LANDED (PR #988): the pinned toolchain, marker, version and output-cap checks (`previewRead`, 23 plan rows + P2–P6, E1–E4 X6/X7, E14) in 221 of 250 lines; judge Agent `opus` PASS 88, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 now has 4 of 5 checkpoints done, and the sprint stands at 882 of 1,000 lines. `ailang-worldd profile preview` now refuses an unpinned or changed Go toolchain and a missing, linked, non-regular, oversize or unsupported root marker, and it caps its output. Every refusal class comes from the law. S1e adds the QUICKSTART block and its verbatim test (E13), plus E15's fixes for two false acceptances the judge found.

**Pick:** row 269 Phase 2a S1d, which was 525's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 46. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices and 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524 and 525).
  - `mission-world` inbox: 1 unread, the fleet's `harness-resolved` reply for `resolver:evaluator-reroute-ignores-over-ration` (fleet iteration 196, #2726, `dd8affece`). Row 306 is marked RESOLVED and the message acknowledged. This fire's resolver printed `reroute opus generator-equals-judge`, which is the fix working on a live env (`MISSION_OVER_RATION` = `codex openrouter google`).
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev `2c0291d7` was 17 commits behind origin/dev `5a5c0886` and was fast-forwarded (untracked files only in the main checkout).
  - No open PRs.
  - Dev CI on `5a5c0886`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 72 commits behind its origin) differed from origin on `resources/gate-3-route.md` only: the running copy lacks fleet #2726's reroute sentence ("the target is the first entry of `$MISSION_EVALUATOR_FALLBACK` that is in ration and not the executor's model family"). The pin copy matched origin on all 14 files. This iteration followed the origin/pin version.
- **Already-landed check:** `git log origin/dev --grep=S1d` showed only plan commits; `previewRead` had 0 hits in `cmd/ailang-worldd/` (control `runProfilePreview` 2).
- **Orphan traces:** none. `exec-1` held 525's landed S1c branch; `judge-1` had only its own untracked `.judge/`.

**Routing evidence:** base=`5a5c0886c850dc6f548cd8e4210beb34ed849732`@2026-12-13T06:10:06Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target `54f1e00ac8ade92cbb3eadecd1ab69b2800cb2e5` (this iteration's own merge). Gate 4 base=`54f1e00ac8ade92cbb3eadecd1ab69b2800cb2e5`.
- **Resolver (driver env):**
  - Executor: `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`).
  - Evaluator: `reroute opus generator-equals-judge` (the fleet #2726 resolver; `openrouter` is over ration this fire, so the minimax lane was skipped by the resolver itself, not by hand).
  - No designer (design r2 was quorum-reviewed at 521) and no planner (the plan landed at 522; E15 is a controller amendment).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`, rc 0), in slot `exec-1` on `sprint/world-iter526-row269-s1d` at `5a5c0886`, bounded at 1,800 s.
  - rc 0, 1,731 s, 28 turns. Tokens: 48 in + 100,242 cache-write + 1,941,288 cache-read + 32,748 out = 2,074,326. `STATUS: DONE`, no git writes, `.snap/S1d/` byte-identical to the tree (`cmp` ×3). Subscription, so $0 metered (the JSON's `total_cost_usd` 0.92 is list-price equivalent).
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, in its own slot `judge-1` at `b1a89130`. 745 s, 35 tool uses, 139,736 tokens. It could not write `.judge/REPORT.md` (the harness blocks subagent report-file writes), so the controller saved its final message to `~/.ailang/state/world-iter526/ctl-scratch/judge/REPORT.md`. Its worktree was left clean (`git diff --quiet` rc 0, porcelain empty).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 2,074,326 · evaluator Agent `opus` 139,736.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named. The executor ran through its provider-pin recipe (the Agent tool is not a valid path for a `recipe` answer); the evaluator through the Agent tool as the `reroute opus` answer directs. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model (same vendor; the resolver's fallback list offered no in-ration other-vendor lane this fire). No role failed to spawn.

**What landed (PR #988; commits `b1a89130` S1d, `4fb16727` plan E15; merge `54f1e00ac8ade92cbb3eadecd1ab69b2800cb2e5`):**
- `cmd/ailang-worldd/profile_preview.go` (+64/−2):
  - After the argument checks, `previewGoProposal` checks `bin/go` and `bin/gofmt` (regular executables under `Lstat`), the module cache (a directory under `Lstat`), `GOROOT/VERSION` through `previewRead` with a fresh check, the root `go.mod` through `previewRead`, the four other markers, the VERSION first line / `toolchain` / `go` line comparisons, and the output cap. Each refusal clears its own fact, and `goPreviewRefusal` chooses the class.
  - `previewRead`: `O_RDONLY|O_NOFOLLOW|O_NONBLOCK`, `fstat` regular, `io.LimitReader(cap+1)`; not-exist clears `markerPresent`, other open errors and a non-regular file clear `markerRegular`, and an over-cap read sets `markerBytes`.
  - The header comment is updated and true.
- `cmd/ailang-worldd/profile_init.go` (+4/−3): the help paragraph now names what preview reads and refuses (E13(c)). The judge found two phrases broader than the code; E15(c) corrects them in S1e.
- `cmd/ailang-worldd/profile_preview_test.go` (+148/−0): the plan's 23 S1d rows (the parser row now also in the table), P2–P6, E1's two toolchain rows, E3's exact-cap boundaries (a success loop plus "output cap is inclusive"), E4 X6/X7, E14(a) "nonexistent --repo" and E14(b) the usage-line assertion. No earlier assertion line changed (E12(c)). `TestProfilePreview` went from 16 to 47 PASS.
- Plan: section "S1d execution findings and amendment E15".
- Numstat: 7 + 66 + 148 = **221** own changed lines (cap 250, estimate ≈226). The sprint running total is 882 of 1,000, and the new estimate is ≈960.

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:** both `onboarding_gate`s printed `true`; `^TestProfileInit` 10 top-level / 18 PASS, 0 FAIL; `TestProfilePreview` 47 PASS; fmt, vet ×2, compile fence clean; no-exec-site 0 (control 2); broker guard 41 PASS; context roots PASS; QUICKSTART unchanged (rc 0).
- **Base legs** on a pristine `base-1` slot at `5a5c0886` (rule 3e), all rc 0, load ≈2.5: named-s1d (17), profileinit (18), broker-guard (41), context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
- **Controller legs** on `b1a89130` (runner `~/.ailang/state/world-iter526/run-scratch/outside-s1.sh`, re-pinned to base `5a5c0886`), load 3.7–5.6 with the judge running, all rc 0: named-s1d (48 PASS), profileinit (18), broker-guard (41), no-exec-site, context-roots, fmt, vet, vet-linux, compile, `verify_ail.sh` (16 identities, 42 named tests, 1,195 se-tools tests), semantic-share (14 arms), whole `host/verifygate` (`ok 185.490s`) and whole `cmd/ailang-worldd` (`ok 400.003s`, under the 525 runner's `-timeout 1450s`).

**Mutants.**
- **Executor** (on a scratch copy; control 66/0): M13, M14b, M15 (E7 form), M16, M17, M20–M27, M28b, X1–X4, X6, X7, X12, D3 and D7 killed; M28 and reader-only M15 survived as intended. All nine class strings killed. A counter-only mutant (an `exec.Command` on the path) and an inventory-only mutant (`os.Chmod` in `previewRead`) were each killed by those assertions alone, which answers 525's point that S1c's counter and inventory checks had no work. Diff-anchored: 10 more killed; dropping `O_NONBLOCK` killed only by a hang; 3 non-equivalent survivors reported (`len(f) == 2` → `>= 2`; toolchain `!=` → `>`; module-cache `Lstat` → `Stat`) and 1 equivalent.
- **Judge**, in its own slot (four `git archive` copies; control 66/0 each): reproduced every plan/amendment mutant with the executor's splits and the executor's three survivors, and ran 26 of its own: 13 killed, 6 equivalent, 1 accepted (help prose), and 7 non-equivalent survivors (J24b, J4, J1, J3, J10, J11, J12). It hand-ran a built binary: one success (929 bytes, `cmp`-identical to `profile init` on the same repo, counter 0 against init's 1) and ten refusals across the S1d classes, the FIFO `go.mod` returning in 0 s.

**Judge (Agent `opus`): PASS 88, 0 blocking.**
- Scores: fidelity 21/25, gates 15/15, mutation 23/30, size/census 15/15, honesty 14/15.
- Claims audit: every executor count matched. It corrected two executor phrasings: D3's nil dereference aborts the test binary rather than being recovered, and the survivor list missed J24b, J4 and J1.

**Controller check of the judge.** Reproduced on a binary built from `b1a89130` with a fake GOROOT at `go1.26.6` (`~/.ailang/state/world-iter526/ctl-scratch/`): control `go 1.26` rc 0; negative control `go 1.27` refuses `toolchain-changed`; **`go 1.27 // newer` rc 0 (false acceptance, reproduced)**; **`go banana` rc 0 (reproduced)**; `uv.lock` + `go 1.27` refuses `marker-unsupported` (correct today; J24b says nothing pins it). → **E15** binds S1e: (a) comment-tolerant `go`/`toolchain` parsing + row, (b) an invalid version refuses `toolchain-changed` + row, (c) a true help paragraph, (d) J24b, J4 and J1 witness rows, (e) no `(<nil>)` in the oversize message. The safe-direction refusals (an older `toolchain` line, a symlinked module cache), the nested class names in messages, the permission-denied class and J3/J10/J11/J12 go to one hygiene row, 307.

**Gate 3b:** 
- PR #988 CI on head `4fb16727`: run 49079268067 (`pull_request`; existence confirmed for the full head SHA before polling): **4/4 at attempt 1**.
- `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `5a5c0886`; merged with `--match-head-commit` → `54f1e00a`; merge tree byte-identical to the head (0-line diff); no issue closed.
- Closing-keyword scan of the two commit messages and the PR body: 0 hits (the known-bad control fired). Secret scan of the PR body, the commit messages and the four committed files: clean, hits 0, control ok.
- **Dev CI on `54f1e00a`:** run 49080905344 (`push`, existence confirmed before polling): **4/4 at attempt 1** → **LANDED**.
- **Record PR #989** (docs only) went 3/4 at attempt 1: `go host build + test gate` failed on `host/daemon` `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top` (`commit_budget_test.go:323` HeadConflict), row 265's known flake, here in the non-race job. Recorded on row 265 as instance (9); the failed job was re-run.

**Ruled out:**
- **Fixing the two false acceptances inside S1d after it was judged.** That would land code no judge saw. S1e is the next checkpoint and has room (≈78 of 250).
- **Calling the help overstatement BLOCKING.** "a repo whose root holds only go.mod" and "without following links" are broader than the code (four named markers; the last path component), not contrary to it; the judge rated it non-blocking, and E15(c) makes it exact in the next checkpoint.
- **Making the older-`toolchain`-line refusal a defect to fix in S1e.** It refuses in the safe direction, and plan decision 3's premise is the thing to revisit; that is a design note for row 307, not a witness gap.
- **Running S1e in the same fire.** One backlog item per iteration.

**Frictions:**
1. **The Agent-tool judge could not write its report file** (the harness blocks subagent report-file writes), so the deliverable arrived only as the final message. The controller saved it. Instance 1 for an Agent-tool judge in this mission; recorded only.
2. **The running skill copy (the ailang main checkout) was 72 commits behind its origin**, and `gate-3-route.md` differed. Gate 1's directory-wide check caught it, and the pin copy matched origin. Already a known shape (the Repo Profile's diverged-checkout rule); recorded, not re-filed.
3. **The executor used 1,731 of its 1,800 s**, mostly on the mutation list (≈45 mutants plus a 9-minute hang mutant). S1e is smaller, but the directive should keep hang-prone mutants under an explicit `-timeout`.

**Process fix:** none beyond E15.

**Bar-moving check (Gate 5 2c):** the last three landings (524 S1b, 525 S1c, 526 S1d) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (window 507–526; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1e executor run**: the QUICKSTART block and `TestProfilePreviewQuickstartLineRunsVerbatim` from `world-iter525/exec-scratch/deferred-S1e/`, the refusal-class sentence (E13(b)), and E15 (a)–(e); about 78 of 250 lines, sprint ≈960 of 1,000. That closes S1.
- Row 273 S2h waits on **D-WORLD-148**.
- Then the Phase 2b activation design (measure A first), sized from a trial.
- Row 151 waits on D-WORLD-146.
- Hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 527 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1e LANDED (PR #990): the QUICKSTART preview block run verbatim, E15's go.mod line fixes and a true help paragraph in 114 of 118 lines; S1 complete at 996 of 1,000; judge Agent `opus` PASS 91, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a **S1 is complete**: all 5 checkpoints landed, and the sprint ends at 996 of 1,000 lines. `ailang-worldd profile preview` now has a QUICKSTART block whose one command line a test runs verbatim through `/bin/sh`. It now refuses a `go`/`toolchain` line with a trailing comment or an invalid version. Its help paragraph and QUICKSTART text say exactly what it reads and refuses.

**Pick:** row 269 Phase 2a S1e, which was 526's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid, 134 rows.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 47. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–526).
  - `mission-world` inbox: 0 unread (positive control: the read list shows 152, newest the fleet's #2726 reply).
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev = origin/dev = `46b9cf71` (no fast-forward needed; untracked files only in the main checkout).
  - No open PRs.
  - Dev CI on `46b9cf71`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 80 commits behind its origin) differed from origin on `resources/gate-2-pick.md`, `gate-3-route.md` and `gate-4-record.md` (the GPT-6.3 Astra model names and fleet #2726's reroute sentence). The pin copy matched origin on all four files checked. This iteration followed the origin/pin version.
- **Already-landed check:** `git log origin/dev --grep=S1e` showed only plan and record commits; `TestProfilePreviewQuickstartLineRunsVerbatim` had 0 hits in `cmd/ailang-worldd/`.
- **Orphan traces:** none. All eight slots were clean (`status --porcelain` 0 each); `exec-1` held 526's landed S1d branch.

**Routing evidence:** base=`46b9cf71bfe4e2bdd5bf89e81b55be5a9bb38a97`@2026-12-13T10:10:03Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target `5f9500a5c842392a2d9ea057309b9762ce3ca3c4` (this iteration's own merge).
- **Resolver (driver env):**
  - Executor: `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`).
  - Evaluator: `reroute opus generator-equals-judge` (`openrouter` over ration this fire, so the resolver skipped the minimax lane itself).
  - No designer (design r2 was quorum-reviewed at 521) and no planner (the plan landed at 522; E16 is a controller amendment).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`, rc 0), in slot `exec-1` on `sprint/world-iter527-row269-s1e` at `46b9cf71`, bounded at 1,800 s.
  - rc 0, 283 s, 14 turns. Tokens: 26 in + 55,586 cache-write + 687,293 cache-read + 13,824 out = 756,729. `STATUS: DONE`, no git writes, `.snap/S1e/` byte-identical to the tree (`cmp` ×4). Subscription, so $0 metered (the JSON's `total_cost_usd` 0.43 is list-price equivalent).
  - The run was fast enough to distrust, so the controller re-measured everything it claimed (below) before banking it. Every count held.
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, in its own slot `judge-1` at `36cedb0e`. 816 s, 29 tool uses, 97,824 tokens. It could not write its report file (the harness blocks subagent report-file writes, the second instance after 526), so the controller saved its final message to `~/.ailang/state/world-iter527/ctl-scratch/judge/REPORT.md`. Its worktree was left clean (porcelain empty, HEAD `36cedb0e`).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 756,729 · evaluator Agent `opus` 97,824.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named. The executor ran through its provider-pin recipe (the Agent tool is not a valid path for a `recipe` answer). The evaluator ran through the Agent tool, as the `reroute opus` answer directs. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`. These are different models from the same vendor; the resolver's fallback list offered no in-ration lane from another vendor this fire. No role failed to spawn.

**What landed (PR #990; commits `36cedb0e` S1e, `9c17f543` plan E16; merge `5f9500a5c842392a2d9ea057309b9762ce3ca3c4`):**
- `cmd/ailang-worldd/profile_preview.go` (+12/−3):
  - Each `go.mod` line is cut at `//` before `strings.Fields` (E15a).
  - A `toolchain` line refuses `toolchain-changed` on `!version.IsValid(f[1]) || f[1] != pin`, and a `go` line on `!version.IsValid("go"+f[1]) || newer` (E15b).
  - The oversize message appends `(err)` only when the read failed (E15e).
- `cmd/ailang-worldd/profile_init.go` (+5/−5): the help paragraph names the four refused root markers and says only the last component of `go.mod` and `GOROOT/VERSION` is not followed (E15c). It is still 5 lines, and `TestProfileInitHelp` is untouched.
- `docs/QUICKSTART.md` (+18/−0): the preview block after the `profile init --help` sentence, its one command line, and the refusal-class sentence (E13b). It is worded to match the code (E16b).
- `cmd/ailang-worldd/profile_preview_test.go` (+71/−0):
  - `TestProfilePreviewQuickstartLineRunsVerbatim` (from 525's deferred copy, which compiled unchanged apart from an `os/exec` import).
  - Five refusal rows: a commented `go` line, `go banana`, J24b, J4 (E16a, an absolute non-directory `--repo`) and J1.
  - An "oversize message names no error" subtest.
  - `TestProfilePreview` went from 47 to 53 PASS.
- Plan: section "S1e execution findings and amendment E16".
- **E16** (controller, in the directive): (a) E15(d)'s J4 row said "a relative `--repo`", which cannot kill J4 because the earlier clean-absolute loop refuses it first. The row uses an absolute regular file instead. (b) E15(c)'s wording correction applies to the deferred QUICKSTART block too.
- Numstat: 10 + 15 + 71 + 18 = **114** own changed lines. The S1e cap was 118 (1,000 − 882). **Sprint S1 total: 996 of 1,000.**

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:** all 12 gates rc 0. The three `onboarding_gate`s printed `true`. `^TestProfileInit` had 10 top-level / 18 PASS. `TestProfilePreview` had 53. fmt, vet ×2 and the compile fence were clean. No-exec-site 0 (control 2). Broker guard 41 (the test's new `/bin/sh` is not flagged). Context roots PASS. `Quickstart|QUICKSTART|OperatorFiles|Demo` ok in 133 s.
- **Base legs** on a pristine `base-1` slot at `46b9cf71` (rule 3e), all rc 0, load 3.7–6.5: named-s1d (48), profileinit (18), broker-guard (41), context-roots, no-exec-site, fmt, vet, vet-linux, compile.
- **Controller legs** on `36cedb0e` (runner `~/.ailang/state/world-iter527/run-scratch/outside-s1.sh`, re-pinned to base `46b9cf71`), load 4.8–8.2 with the judge running, all rc 0: named-s1e (55 PASS, including the verbatim test), profileinit (18), broker-guard (41), no-exec-site, context-roots, fmt, vet, vet-linux, compile, whole `host/verifygate` (`ok 201.297s`) and whole `cmd/ailang-worldd` (`ok 478.579s`).

**Mutants.**
- **Executor** (scratch copy; control 73/0): S1 (old comment-skipping parse), S2 (`IsValid` off the `go` line), J24b, J4, J1, Q1 (QUICKSTART `--go-version go1.26`), Q2 (a second preview line) and E15e were each killed by their own row. M01 and M18 were each killed by both `TestProfilePreview` and the verbatim test (E13(d) discharged). S2t (`IsValid` off the `toolchain` line) is equivalent, because `--go-version` is validated, so an invalid name always differs from it. The J4 relative form was not run.
- **Judge**, in its own copies (control 73/0): reproduced every executor mutant with the same splits. It measured the J4 relative form on a built binary: the output is identical under the mutant, so that form cannot kill J4 (E16(a) confirmed). It also ran 17 diff-anchored mutants of its own (H1–H17). 11 were killed. H7/H9 survive on wording only, and H12–H15 survive because the help prose and the QUICKSTART class list are not asserted. **H1** (cut on `"// "`) and **H2** (`len(f) < 2`) survive and are not equivalent.

**Judge (Agent `opus`): PASS 91, 0 blocking.**
- Scores: fidelity 23/25, gates 15/15, mutation 25/30, size/census 15/15, honesty 13/15.
- **Rule 3k, the real artifact:** it ran QUICKSTART's line verbatim against a real `go mod init` repo, with pins from `go env` in that repo's root (go1.26.6). Exit 0, 1,095 bytes, `cmp`-identical to `profile init --out` for the same repo.
- **`go.mod` line shapes on a built binary**, compared with init and the real `go` tool: `go 1.27 // newer`, `go 1.27//newer` and CRLF are now refused correctly. Several malformed shapes are accepted with bytes identical to init's, because `go env` still works there. A few are over-refused in the safe direction. One is still a false acceptance (N1).
- **Claims audit:** every executor count matched. One claim was refuted: the executor said `strings.TrimSpace` was the only uncovered production piece, but H1, H2 and H9 also survive.

**Controller check of the judge.** On a binary built from `36cedb0e` with a fake GOROOT at `go1.26.6` (`~/.ailang/state/world-iter527/ctl-scratch/repro.sh`):
- Control `go 1.26` gave rc 0. The negative control `toolchain go1.27.0` refuses `toolchain-changed`.
- **`go 1.26` plus `toolchain go1.27.0 extra` gave rc 0. This reproduces N1, a false acceptance on a malformed `go.mod` where init fails.**
- `go 1.27 //newer` refuses `toolchain-changed`. So H1 is only a missing witness, not a product defect.
- **Disposition:** N1, H1, N3 (class list and help prose unasserted), N4 (QUICKSTART does not say to take the pins in the repo's root), N5 (E15(b) over-refuses `go banana`, which init accepts) and N6 (the help omits the marker refusals) go to hygiene row 307. S1 has 4 lines left, and every one of these is non-blocking.

**Gate 3b:**
- **PR #990** CI on head `9c17f543` was run 49098955239 (`pull_request`; existence confirmed for the full head SHA before polling).
  - **Attempt 1 was 2/4.** Both reds are known flakes in code this diff does not touch:
    - `go real AILANG binary gate` (job 151032418165): `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656` "the old staging dir survived the restart: <nil>". This is row 259; the diff has 0 `host/` lines.
    - `go race gate` (job 151032417993): `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision (0.48s)`, with the same message shape as row 266. Its two DATA RACE blocks were the gate's own `racecontrol` control, and the test passed in the controller's local whole-package run on `36cedb0e`.
  - `rerun --failed` gave **4/4 at attempt 2**.
- **Merge:** `MERGEABLE`/`CLEAN` on the polled head, with dev unmoved at `46b9cf71`. Merged with `--match-head-commit` → `5f9500a5`. The merge tree is byte-identical to the head (0-line diff). No issue was closed.
- **Scans:** the closing-keyword scan of the two commit messages and the PR body found 0 hits (the known-bad control fired). The secret scan of the five committed files, the commit messages and the PR body was clean: hits 0, control ok.
- **Dev CI on `5f9500a5`:** run 49101992785 (`push`; existence confirmed before polling): **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Fixing N1 or N4 inside S1e after it was judged.** That would land code and doc text no judge saw, and S1 has 4 lines left. Both are hygiene-row work.
- **Calling N1 BLOCKING.** It needs a malformed `go.mod` (a three-field `toolchain` line) on which init itself fails. The judge rated it non-blocking, and E15's two named false acceptances are fixed.
- **Running E15(d)'s J4 row as worded.** Its relative `--repo` is refused by the earlier absolute-path loop, so it cannot witness J4. The judge measured this on a built binary.
- **Trusting the 283-second executor run on its own report.** Every gate count and mutant result was re-measured by the controller's legs and by the judge, and all of them held.

**Frictions:**
1. **The Agent-tool judge could not write its report file again** (instance 2, after 526). The controller saved the final message. A judge directive that says "your final message IS the report" avoids the loss; this one said so.
2. **The running skill copy (the ailang main checkout) was 80 commits behind its origin**, and three resource files differed (72 behind and one file at 526). The pin copy matched origin. This is the known diverged-checkout shape; recorded, not re-filed.
3. **Two known flakes reddened PR attempt 1 together** (rows 259 and 266). That cost one re-run, about 17 minutes. Recorded on both rows.

**Process fix:** none beyond E16.

**Bar-moving check (Gate 5 2c):** the last three landings (525 S1c, 526 S1d, 527 S1e) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (window 508–527; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2 sprint plan** (sprint-planner; the S1 plan's "S2 outline" sizes it at 2,000–2,600 lines and expects a cut into S2a codec+proof, S2b store+claim and S2c routes, re-measuring `credentialsSchemaVersion` on its own base). Row 273 S2h still waits on D-WORLD-148.

## 528 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2 sprint plan LANDED (PR #992): S2a (codec, proof and law) planned and trialled in 8 checkpoints (≈1,426 after amendments, cap 1,500); S2b–S2e outlined, all of S2 ≈5,300 against the S1 plan's 2,000–2,600; judge Agent `sonnet` PASS 78, B1 blocking (a weakenable `ensures`) reproduced and amended (E1–E6) [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a now has an executable S2a plan: the signed onboarding-action envelope, its own proof judge, and the `onboardingActionRefusal` law in `onboarding.ail`. This is the step that lets the browser propose a profile under a passkey without reusing the mint or allowance judges. The store, migration and routes (S2b–S2e) are sized but not yet planned.

**Pick:** row 269 Phase 2a S2 plan, which was 527's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid, 134 rows.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 49. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–527).
  - `mission-world` inbox: 0 unread.
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev was 5 behind origin (527's merges); fast-forwarded to `c23225ea` (untracked files only in the main checkout).
  - No open PRs.
  - Dev CI on `c23225ea`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 87 commits behind its origin) differed from origin on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md` (model names and fleet D-FLEET-54's re-screen sentence). The pin copy matched origin on every file. This iteration followed the origin/pin version.
- **Already-landed check:** no `*-s2-sprint-plan.md` for this design on origin/dev; `git log origin/dev --grep=S2` showed only row 273 and record commits.
- **Orphan traces:** none. Every mission slot held 527's landed work.

**Routing evidence:** base=`c23225ea23abe41b773727b18054292c92cb3cf5`@2026-12-13T14:10:21Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target: this iteration's own merge (below).
- **Resolver (driver env):** `derive-planner-lane.sh` → `opus fail-closed:env-pin` (planner `agent-tool opus`; codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `agent-tool sonnet`. The generator was the Opus planner, so a Sonnet judge is independent of it. No designer (the design is r2, quorum-reviewed at 521) and no executor this fire.
- **Planner:** Agent `opus` (`general-purpose`), foreground, slot `plan-1` on `plan/world-iter528-row269-s2` at `c23225ea`. 3,125 s, 175 tool uses, 184,191 tokens. `PLAN_STATUS: FINAL`, commit `1a203e28`, only the two plan files changed, JSON well-formed (`jq -e`).
- **Evaluator:** Agent `sonnet` (`general-purpose`), foreground, its own slot `judge-1` at `1a203e28`. 635 s, 42 tool uses, 154,576 tokens. It returned its whole report in its final message (the harness blocks subagent report files). It left its worktree clean at `1a203e28`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner Agent `opus` 184,191 · evaluator Agent `sonnet` 154,576.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the planner ran on the lane the resolver named (`agent-tool opus`) through the Agent tool. The evaluator ran through the Agent tool on its resolved lane (`sonnet`), in its own slot. Generator `claude-opus-5-5`, judge `claude-sonnet-5-5`: different models from the same vendor. No role failed to spawn.

**What landed (PR #992; commits `1a203e28` plan, `99b05c65` judge r1 amendments; docs only):**
- `design_docs/planned/w-ui-profile-propose-and-presets-s2-sprint-plan.md` and `sprint_w-ui-profile-propose-and-presets-s2.json`.
- **The cut.** The design's own rule decides it: "cut after codec+proof if S2 exceeds one V4 sprint budget".
  - S2a covers codec, proof and law: S2a1 211 · S2a2 150 · S2a3 166 · S2a4 218 · S2a5 162 · S2a6 206 · S2a7 180 · S2a8 90. The per-checkpoint cap is 250 and the sprint cap is 1,500.
  - S2b covers the store and the migration to version 14 (~1,230), S2c confirmation, claim and judge (~1,030), S2d the draft and read routes (~860), and S2e the confirm route (~820). These figures are extrapolated from the S2a trial, and each sub-sprint gets its own planner run.
- **Planner trial** (scratch, `~/.ailang/state/world-iter528/plan-scratch/`):
  - 1,350 lines (+1,346/−4), patch sha256 `0bebf7d4…8541`.
  - Pinned rc.5 on the sketch: `check` clean, `verify` 3/3, `test` 56/56, `ai-check` rc 0. The Leg 2j sentinel goes red when the last row is deleted (52/53), and the control is green.
  - Mutants: 78 run, 75 killed. The survivors are N0 and N1 (null controls) and D5 (equivalent; D5+D6 together are killed).
  - Runner legs on the trial: all green, including `verify_ail` (53 onboarding names), the whole `host/verifygate` package (255 s) and V4 parity (20 and 34 PASS).
  - Whole `go test ./...`: rc 1, from two packages S2a does not touch (`host/surfacepage TestDecidePageScript`, `scripts/marketingcheck …/shell-hup`). Both pass when re-run alone on the trial and on base, so they are load flakes.
  - Runner `outside-s2.sh`, sha256 `738a7ded…d8e5`.
- **Premises the planner found false:**
  - the S1 plan's 2,000–2,600 estimate for S2 (codec+proof alone measured 1,350, and all of S2 extrapolates to about 5,300);
  - the design's route site `daemon.go:1313–1314` (the allowance block; the V4 family registers through `operatorRoutes` at `:1334`);
  - `host/lawratchet` counts a function as covered when its name appears in a drift-test comment (demonstrated; the plan uses written exemptions instead; recorded for row 307);
  - CLAUDE.md's v0.64.1 pin (the gate binary is rc.5).

**Judge r1 (Agent `sonnet`): PASS 78.** The breakdown was fidelity 17/20, premises 14/15, mutation and witnesses 11/20, sizing 13/15, census/CI 14/15 and runner/contracts 9/15.
- It re-measured 17 premise rows and all matched, including `credentialsSchemaVersion` 13 (`credentials.go:61`), the cap of 16 (`operator_actions.go:206`), the `usePasskey` callers (none in `allowances.go`), the route table, the verifygate pins and the ten V4 analogue commit sizes.
- It applied the trial and confirmed every gate green: verifygate 198 s, `verify_ail.sh` 53 names, the Leg 2j sentinel. 12 of the 17 plan mutants it re-ran were killed as claimed, and N0 and D5 survived as planned.
- **B1 (blocking):** the law's `ensures` can be weakened unnoticed. With `|| true` appended to any of five conjuncts (T1–T5), `verify` still reports VERIFIED, 56/56 tests pass, and the ensures-names probe passes.
- **Non-blocking findings:**
  - N0: ten adjacent precedence orders are unwitnessed. The plan said 8 multi-fault rows; there are 7.
  - N1: three witness gaps — destination `/`, an untagged toolchain that sorts above its predecessor, and a decode at exactly 131,072 bytes.
  - N2: two prose errors (the control-character claim, "both rand packages").
  - N3: the runner's named legs assert only the top-level `TestOnboardingProof`.
  - N4: duplicated Git/agent regexes with no drift test.
  - N5: the stale CLAUDE.md pin.
- **Controller reproduction of B1** (own scratch copy, `~/.ailang/state/world-iter528/ctl-scratch/T`, run from `design_docs/` with pinned rc.5): the control read `3 exported functions: 3 verified`. With the schema conjunct rewritten to `(schemaOk || result == "schema" || true)`, the reading was unchanged, and `TestOnboardingDerivationLaws` was `ok`. The file was restored (`cmp`).
- **Amendments E1–E6** (commit `99b05c65`, using the judge's proposed text):
  - **E1:** S2a1 splits into S2a1a (211) and S2a1b (~30), landing as two commits in one PR and one merge. S2a1b adds an ensures golden (sha256, no standalone `true` token, exactly 6 conjuncts) and the ten adjacent-pair precedence rows. `minRows` and Leg 2j rows go to 38, and the exact names to 63.
  - **E2:** S2a4 is cut up front into S2a4a and S2a4b, with the three N1 rows. The judge confirmed in its `T3` tree that each row kills its mutant.
  - **E3:** the runner's named legs also assert the family subtests due at each checkpoint.
  - **E4:** a control-character refusal (preferred) or narrowed prose; `pure-approval` also greps `math/rand/v2` and `context.`.
  - **E5:** the estimate goes to ≈1,426 and the cap stays 1,500.
  - **E6:** N4 goes to row 307 and N5 to the fleet.
- **No r2 round.** The amendments transcribe the judge's own proposed rows and probe, and it measured the N1 rows killing their mutants. The controller's only original content is the S2a1b ≤60-line stop rule and the E5 arithmetic.

**Gate 3b:** PR #992 CI on head `99b05c65`: attempts 1 and 2 were 3/4, red only in the race job on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (instances 20 and 21; same message shape; the two DATA RACE blocks were the gate's own `racecontrol`). The PR changes no code (`git diff --stat c23225ea 99b05c65 -- . ':!design_docs'` empty), and `c23225ea` was 4/4 on dev. Controller negative control: `go test -race -count=8` of that test at `1a203e28` passed 8 of 8. Attempt 3 (run 49126815268) was **4/4**, using a run-level poller with a fresh verdict path per attempt. Then: `MERGEABLE CLEAN` on that head with base `c23225ea` (dev unmoved); merged with `--match-head-commit` → `23cf82e2acea5279fa8af729f20e7d09c0458a37`; merge tree byte-identical to the head (empty diff). Closing-keyword scan of the body and commits: 0 hits. Secret scan of the PR body: `verdict=clean hits=0 control=ok`.

**Dev CI on `23cf82e2`:** run 49133034008 confirmed to exist for the merge SHA before polling; **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Asking the planner to trial all of S2.** At ≈5,300 lines that is four planner fires of trial work. The design's cut rule already says to stop at codec+proof, and S2b–S2e get their own plans from measured S2a velocity.
- **A second judge round on the amendments.** They are the judge's own rows. For B1, the controller's reproduction plus a golden-hash probe kills any `ensures` edit by construction.
- **Fixing the `host/lawratchet` comment-satisfiable coverage here.** It is a gate-hygiene defect outside S2's scope, so it goes to row 307.

**Frictions:**
1. **The S2 size estimate was off by about 2×** (2,000–2,600 → ≈5,300). This is the fourth plan in a row whose slices measured well above their estimate, and the cause is the same: witness rows. Measuring the first sub-sprint's trial before outlining the rest is what caught it this time.
2. **The planner's own `pure-approval` control was false at first** (neither control file imports `"os"`). It caught this with a sentinel. Rule 3a aimed at a new leg.
3. **A Z3-verified `ensures` can be weakened with `|| true` and still verify** — by construction, since a weaker contract is still a true contract. A names-present probe does not pin the contract. Any future law in this repo needs a golden, not just a names check. One instance; no rule change.

**Process fix:** none. E1–E6 bind the S2a plan.

**Bar-moving check (Gate 5 2c):** the last three landings (526 S1d, 527 S1e, 528 S2 plan) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** 0/20 (window 509–528; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a1a + S2a1b executor run**: the law floor plus E1's ensures golden and ten precedence rows, as two commits in one PR (≈241 lines). Re-pin `outside-s2.sh` with E3's family assertions first.
- Row 273 S2h waits on **D-WORLD-148**.
- Then S2a2–S2a8, then plan S2b.
- Row 151 waits on D-WORLD-146.
- Hygiene rows 307 (+ lawratchet comment coverage, N4), 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 529 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a1a + S2a1b LANDED (PR #994): the `onboardingActionRefusal` law floor (211 lines, trial-verbatim) and its contract pins (58 lines: a sha256 golden over the whole contract window, eleven adjacent-pair rows, a duplicate-row check); judge Agent `opus` r1 PASS 86 with 2 blocking (reproduced, fixed), r2 PASS 94, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now has its law floor on `dev`: the refusal order for the signed onboarding action (shape, then passkey proof, then identity, then conflict) as a Z3-verified AILANG law with a pure Go mirror bound to it by row replay. S2a is at 269 of its 1,500-line cap; S2a2 (envelope types and canonical bytes) is next.

**Pick:** row 269 Phase 2a S2a1a + S2a1b, which was 528's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 51; #752 (prev) 0 of 46. Both watermarks absent, so both issues were read whole.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–528).
  - `mission-world` inbox: 0 unread. Two controlplane notices on the shared list (World and stapledon: the mission Go cache `~/.cache/ailang-mission-go` is 40 GB) — informational, no action from this loop.
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev = origin/dev = `7123c5c1` (untracked files only in the main checkout). No open PRs.
  - Dev CI on `7123c5c1`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 87 commits behind its origin) differed from origin on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md` — the same four files as 528. The pin copy matched origin on every file; this iteration followed the pin/origin version.
- **Already-landed check:** `onboardingActionRefusal` absent from the tree; `git log origin/dev --grep=S2a1` showed only 528's plan commit.
- **Orphan traces:** none. Every mission slot was clean and held landed work.

**Routing evidence:** base=`16c09a95112a435ef860df0ae09f0329ded89642`@2026-12-13T19:12:36Z (Gate 4). Gate 1 base `7123c5c1073bb7f8c979ae53d475e5bdf02c0cea`@2026-12-13T18:10:13Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `769b3ff0`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`); evaluator `reroute opus generator-equals-judge` (the fallback chain's `pi:openrouter/minimax` is over ration, sonnet is the executor's model) → Agent `opus`. No designer or planner this fire.
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`, rc 0), slot `exec-1` on `sprint/world-iter529-row269-s2a1` at `7123c5c1`, bounded at 1,800 s per run.
  - Run 1 (S2a1a + S2a1b): rc 0, 329 s, 27 turns; 54 in + 68,859 cache-create + 1,517,061 cache-read + 22,093 out. `STATUS: DONE`, no git writes, `.snap/S2a1a/` and `.snap/S2a1b/`.
  - Run 2 (judge r1 fixes): rc 0, 288 s, 23 turns; 46 in + 47,410 cache-create + 1,040,563 cache-read + 14,830 out. `STATUS: DONE`, `.snap/S2a1b-r2/` byte-identical to the tree (`cmp` ×3).
  - Subscription, so $0 metered (CLI list-price equivalents $0.65 and about $0.45).
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, two rounds, each in its own judge slot.
  - r1: slot `judge-1` at `672b3183`; 722 s, 47 tool uses, 124,836 tokens; PASS 86, 2 blocking.
  - r2: slot `judge-2` at `769b3ff0`; 679 s, 41 tool uses, 116,153 tokens; PASS 94, 0 blocking.
  - Both returned the whole report in the final message (the harness blocks subagent report files); saved to `~/.ailang/state/world-iter529/ctl-scratch/judge/REPORT-r1.md` and `REPORT-r2.md`. Both left their worktrees clean.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,608,067 (r1) + 1,102,849 (r2) · evaluator Agent `opus` 124,836 (r1) + 116,153 (r2).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the executor ran on the lane the resolver named — `recipe claude:claude-sonnet-5-5`, for which the routing table says the Agent tool is NOT the valid path, so it ran through the claude-sub recipe. The evaluator ran through the Agent tool on the resolver's reroute (`opus`), twice, each in its own slot. Generator `claude-sonnet-5-5`, judge `claude-opus-5-5`. No role failed to spawn.

**What landed (PR #994; commits `04072662` S2a1a, `769b3ff0` S2a1b):**
- **S2a1a (211 lines, the planner trial's S2a1 unchanged):** `onboarding.ail` gains `onboardingShapeClass`, `onboardingProofClass` and the exported `onboardingActionRefusal` (19 facts, Z3 `ensures` of 6 conjuncts, 28 rows; file sha256 `e51426f5…` = trial); `host/approval/onboarding_law.go` (pure mirror, `{ok, class}` table, `3072335e…`); `TestOnboardingDerivationLaws` (`2463a24a…`); `verify_ail.sh` REQUIRED_VERIFIED + Leg 2j (25 → 53 names); one `semantic-laws.json` binding (28 → 29).
- **S2a1b (58 lines over S2a1a):** `contractGolden` `b224ba3a…` = sha256 of the comment-stripped, whitespace-collapsed text from `func onboardingShapeClass(` through the law's `ensures` (helpers, signature, any `requires`, `ensures`); on the `ensures`-only text, no standalone `true` token and exactly 6 top-level conjuncts; the names probe kept; eleven adjacent-pair rows (E1's ten + approver/assertion); a duplicate-row check; `minRows`/Leg 2j 39 (64 names).
- The controller rebuilt both commits from the executor's snapshots; the final tree was `shasum -c`-identical to the executor's (5/5), S2a1a alone was green (named 28 rows, `verify_ail` all 53, ratchet, semantic-share, fmt).
- Runner re-pinned with E3 at `~/.ailang/state/world-iter529/run-scratch/outside-s2.sh` (sha256 `d704941f…`; base `7123c5c1`): `named-s2a2..8` now also require every family subtest due (`named-s2a4` split into `-s2a4a`/`-s2a4b`), and `pure-approval` greps `"math/rand/v2"` and `context.` (E4(b)). E3 readings: trial `named-s2a8` rc 0 with all 8 families; base rc 3. E4(b) sentinels: `context.` rc 1, `math/rand/v2` rc 1, clean control rc 0.

**Judge r1 (Agent `opus`, `672b3183`): PASS 86** — fidelity 24, gates 15, mutation 20, size 15, honesty 12.
- **B1 (blocking):** the E1 golden hashed only the `ensures`. **Controller reproduction** (`ctl-scratch/repro`, pinned rc.5): `requires { false }` added before `ensures` → `3 exported functions: 3 verified`, test 0 failed, `TestOnboardingDerivationLaws` `ok`. The judge also showed `requires { schemaOk }` and a widened shape class pass the real `verify_ail.sh`.
- **B2 (blocking):** approver/assertion had no row. **Controller reproduction:** that swap in the Go table → `ok`; positive control, the lifetime/approver swap → FAIL at sketch line 137.
- N1 (pre-existing kind-dependent Go mutants), N2 (duplicate rows not caught), N3 (Plan decision 6 order vs the law, for S2a6).
- Also: every plan and E1(d) mutant killed; L6b's second killer (REQUIRED_VERIFIED refusing a skipped identity) measured for the first time.

**Round 2.** The executor applied the judge's B1/B2 text plus N2 (S2a1b 43 → 58). **Judge r2 (Agent `opus`, `769b3ff0`): PASS 94, 0 blocking** — fidelity 24, gates 15, mutation 26, size 15, honesty 14.
- B1, B2, N2 CLOSED by measurement at both commits; N1 still open; N3 carried to S2a6.
- New attacks failed: `requires` after `tests [` or after `ensures` (parse error), a second helper definition (MOD007), `--` lines that hide code (the pinned parser treats every variant as comment), helper rename and CRLF (fail closed). All 342 pairwise precedence swaps killed (171 Go, 171 sketch).
- **NB-1 (non-blocking, from S2a1a):** the kind check has one invalid-kind witness. Controller reproduction: `kindOK := f.Kind != "profile-activate"` → `ok`. **NB-2 (latent):** whitespace inside string literals is invisible to the golden (no such literal today).
- **Amendments E7–E8** (record PR, appended to the S2 plan): E7 binds S2a2 — two invalid-kind rows (`""`, a valid-prefix kind; 39 → 41) and a no-whitespace-in-window-literals assertion. E8 files N1 (row 307 / S2a7), N3 (S2a6 directive) and the finding that pinned `verify` sees no adjacent-pair body swap.

**Controller legs outside the sandbox** on `769b3ff0` (load 5–8): named-s2a1, verify_ail, semantic-share, lawratchet, fmt, vet, vet-linux, compile, pure-approval, no-exec-site, no-mint-judge, context-roots, broker-guard (41), v4-parity (20 + 34), whole `host/verifygate` (≈190 s), whole `host/store`, whole `host/approval` — all rc 0. The same set on `672b3183` was all rc 0. Base legs on `7123c5c1`: all rc 0 except `named-s2a1` rc 3 (the test does not exist at base — the expected reading).

**Gate 3b:** keyword scan 0 hits on the title, body and commits (control 1); secret scans clean on the body, title, diff and commits. PR #994 CI run 49149759434 on head `769b3ff0`: 4/4 green at attempt 1 (no row 266 flake this time). `mergeable` MERGEABLE / CLEAN; merged with `--match-head-commit 769b3ff0…` → merge `16c09a95112a435ef860df0ae09f0329ded89642`.

**Dev CI on the merge:** run 49151687478 (push, `16c09a95`): 4/4 green at attempt 1.

**Ruled out:**
- **Landing NB-1's one-row fix in this PR.** The judge measured it, but it would land code no judge had seen at that head; S2a2 takes it as E7 with its own review.
- **A third judge round.** Round 2 had 0 blocking findings and closed both round-1 blockers by measurement at both commits.
- **Running `go test ./...` before push.** S2a1 is not the sprint's last checkpoint; the changed packages and every census leg ran whole, and PR CI runs the full suite.

**Frictions:**
1. **E1's golden pinned the wrong window.** The iteration 528 judge proposed hashing the `ensures`; this iteration's judge showed a `requires` or a helper body changes the contract's meaning from outside it. A contract is its whole signature-to-ensures span plus the helpers it calls. One instance; captured as plan text (E7/E8), no rule change.
2. **The amendment's own pair list had a hole** (approver/assertion). Hand-enumerated "every adjacent pair" lists are claims; the judge's 171-swap simulation is the instrument that settles them, and S2's later laws should be checked the same way.
3. **zsh again:** an unquoted `$FILES` did not word-split in the commit-reconstruction step (no damage — `cp` failed on a joined path before touching the tree). Ran the rest under `/bin/bash`.

**Process fix:** none. E7–E8 bind S2a2 and later checkpoints.

**Bar-moving check (Gate 5 2c):** the last three landings (527 S1e, 528 S2 plan, 529 S2a1) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** 0/20 (window 510–529; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a2 executor run** (envelope types and canonical bytes, ≈150 + E7's ≈4 lines; runner leg `named-s2a2` with the envelope family).
- Then S2a3–S2a8 (S2a4 already cut into S2a4a/S2a4b), then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Hygiene rows 307 (+ E8 N1), 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 530 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a2 LANDED (PR #997): the `world/onboarding-action/v1` envelope types and `CanonicalOnboardingAction`, with full-byte goldens for both kinds, plus amendment E7 (two invalid-kind rows; a literal-whitespace check on the contract window); 173 lines; judge Agent `opus` r1 PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now has its envelope on `dev`: the five types a passkey-confirmed onboarding action is built from, and the canonical encoding that will be digested, stored and signed. S2a is at 442 of its 1,500-line cap. S2a3 (Validate machinery and common checks, plus E9(a) and E9(c)) is next.

**Pick:** row 269 Phase 2a S2a2 + E7, which was 529's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 53. Both watermarks are absent, so the step-6a read covered #845 and #752 whole.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–529).
  - `mission-world` inbox: 0 unread. One controlplane notice on the shared list: the mission Go cache `~/.cache/ailang-mission-go` is now 46 GB (40 GB at 529). This is informational; the loop takes no action.
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev fast-forwarded `7123c5c1` → `792eb3dc` (529's record merge; untracked files only in the main checkout). No open PRs.
  - Dev CI on `792eb3dc`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target is the ailang main checkout, 92 commits behind its origin. It differed from origin on `SKILL.md` and on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`. That is 529's four resource files plus `SKILL.md`, whose origin copy now says the copy equal to `origin/dev` wins. The delta is model names, the evaluator-reroute target rule, and a pi probe note. This iteration followed the origin version.
- **Already-landed check:** `host/approval/onboarding_action*.go` absent; `git log origin/dev --grep` for S2a2 / `CanonicalOnboardingAction` returned nothing.
- **Orphan traces:** none. All eight mission slots were clean and held landed work.

**Routing evidence:** base=`a8198d38c05ea33f2ab48b6cf6c894d18901d33d`@2026-12-13T22:44:57Z (Gate 4). Gate 1 base `792eb3dca63ab0309579e38036e3a21ed0fe24b0`@2026-12-13T22:10:24Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `c670561d`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge`: the fallback chain's `pi:openrouter/minimax` is over ration and sonnet is the executor's model, so it went to Agent `opus`. No designer or planner ran this fire.
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). It ran in slot `exec-1` on `sprint/world-iter530-row269-s2a2` at `792eb3dc`, bounded at 1,800 s.
  - Run 1: rc 0, 193 s, 25 turns; 48 in + 69,771 cache-create + 1,402,937 cache-read + 18,458 out. `STATUS: DONE`, no git writes, `.snap/S2a2/`.
  - Subscription, so $0 metered (CLI list-price equivalent $0.60).
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, one round, slot `judge-1` at `c670561d`. 611 s, 37 tool uses, 124,248 tokens; PASS 92, 0 blocking. It returned the whole report in its final message (the harness blocked the report file), saved to `~/.ailang/state/world-iter530/judge-scratch/REPORT-r1.md`. Worktree left clean.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,491,214 · evaluator Agent `opus` 124,248.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the executor ran on the lane the resolver named, `recipe claude:claude-sonnet-5-5`. The routing table says the Agent tool is NOT the valid path for that lane, so it ran through the claude-sub recipe. The evaluator ran through the Agent tool on the resolver's reroute (`opus`), in its own slot. Generator `claude-sonnet-5-5`, judge `claude-opus-5-5`. No role failed to spawn.

**What landed (PR #997; commit `c670561d`, 170 added, 3 removed, 6 files):**
- **S2a2 (plan §S2a2):** `host/approval/onboarding_action.go` (new, 89 lines, pure; imports `bytes` and `encoding/json` only). It adds:
  - the constants `OnboardingActionSchema` and `MaxOnboardingActionBytes`;
  - the `OnboardingService`, `OnboardingFileID`, `OnboardingAction`, `OnboardingProfileIntent` and `OnboardingPresetIntent` types, with JSON tags in design order;
  - `CanonicalOnboardingAction`, which turns HTML escaping off and trims the trailing LF.
- `host/approval/onboarding_action_test.go` (new, 67 lines): `TestOnboardingProof/envelope` with full-byte goldens for **both** kinds and the HTML-escape row. One `semantic-laws.json` exemption. Regex vars are deferred to S2a4, as the plan allows.
- **Controller addition beyond the plan:** the preset-create golden. The plan's single profile golden left every preset-intent tag and the `profile`/`preset` omitempty pair without a killer (rule 3n: anchor mutants to the diff).
- **E7(a):** two rows in `onboardingActionRefusal`, `""` (the judge's measured row) and `"preset"`, both expecting `"kind"`. `minRows` and Leg 2j go 39 → 41 (66 names). `contractGolden` `b224ba3a…` is unchanged.
- **E7(b):** `TestOnboardingDerivationLaws` fails on any whitespace-bearing string literal in the contract window. It counts 31 literals; the judge counted 31 by hand (10 shape helper, 7 proof helper, 14 `ensures`).
- The controller checked `.snap/S2a2/` against the tree with `cmp` (6 of 6 files) and committed from the tree. The committed files are `shasum -c`-identical to the executor's reported digests (6 of 6).
- Runner re-pinned at `~/.ailang/state/world-iter530/run-scratch/outside-s2.sh` (sha256 `63514904…`): only `BASE_SHA` (`792eb3dc`) and `S` changed from 529's `d704941f…`.

**Executor mutants, all killed:**
- E1–E4 and P1–P3;
- NA5, NA6 and a prefix form, in the Go mirror and in the sketch body;
- the E7(b) sentinel, which fails with its own message (`literal-whitespace check failed: … "str ings"`).

**Judge r1 (Agent `opus`, `c670561d`): PASS 92, 0 blocking.** Fidelity 24, gates 15, mutation 24, size 15, honesty 14.
- **What it re-ran:** every gate, including the whole of `host/approval`, `host/store` and `host/lawratchet`, and `verify_ail.sh` (`all 66 onboarding sketch named tests pass`). Pinned `test` 69/69, `verify` 3/3.
- **Mutants:** every plan, directive and E7 mutant killed. 40 of 40 tag renames killed. 34 of 35 adjacent field swaps killed; the survivor is Profile↔Preset, which is equivalent because only one intent is ever set. W1g/W2g/W3g show the whitespace check fires even with the golden updated.
- **Non-blocking findings:**
  - **NB-1:** `omitempty` on any of the five legitimately-zero preset fields survives, because the fixture sets all five. **Controller reproduction** (`ctl-scratch/repro`): `se_tools,omitempty` → `TestOnboardingProof` ok; positive control `model,omitempty` → FAIL `canonical bytes (preset-create):`.
  - **NB-2:** four Go-only kind variants survive the rows (suffix-extended, `EqualFold`, a `profile` prefix, `TrimSpace`). The sketch's Z3 contract still pins the kind set exactly.
  - **NB-3:** the literal regex mis-pairs on `\"`, and the whitespace set misses VT, FF, NBSP and U+0085. Exploiting either needs a same-diff golden edit.
  - **NB-4:** the executor's sketch "prefix" mutant was mislabelled (it enumerates the tested values). The judge's true `startsWith` mutant is killed too.
  - All four go to the S2 plan as **amendment E9**: NB-1 and NB-3 bind S2a3, NB-2 binds S2a4b or row 307.

**Controller legs outside the sandbox** on `c670561d` (load 3.4–9.4), all rc 0:
- named-s2a2 + envelope family + `-laws`, verify_ail, semantic-share, lawratchet;
- fmt, vet, vet-linux, compile;
- pure-approval, no-exec-site, no-mint-judge, context-roots, broker-guard (41);
- v4-parity (20 + 34);
- the whole of `host/approval`, `host/store` and `host/verifygate` (191 s).

Base legs on `792eb3dc`: all rc 0, except `named-s2a2` rc 3, the expected reading because the test does not exist at base.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #997 CI run 49172746014 on head `c670561d`: 4/4 green at attempt 1. `mergeable` MERGEABLE / CLEAN. Merged with `--match-head-commit c670561d…` → merge `a8198d38c05ea33f2ab48b6cf6c894d18901d33d`.

**Dev CI on the merge:** run 49174334737 (push, `a8198d38`). Attempt 1 was 3/4: `go host build + test gate` failed in its apt step, before any Go ran (`packages.microsoft.com … noble InRelease 403 Forbidden`, "no longer signed", exit 100), while the same job had passed on the PR head 30 minutes earlier. Re-running only that job gave attempt 2: 4/4 green → LANDED.

**Ruled out:**
- **A second judge round for NB-1 to NB-3.** None is blocking, NB-1's fix belongs with S2a3's preset rows, and landing it here would add code no judge had seen at this head (529's rule for NB-1 of S2a1).
- **Running `go test ./...` before push.** S2a2 is not the sprint's last checkpoint. The changed packages ran whole, every census leg ran, and PR CI runs the full suite.

**Frictions:**
1. **The plan's single profile golden would have shipped 14 unwitnessed JSON tags.** The directive's preset golden closed it before the run, and the judge's tag sweep confirmed it (40/40). Even so, legitimately-zero fields need their own fixture (NB-1). One instance; captured as E9(a), no rule change.
2. **`timeout` is not on this rig's PATH** (macOS). The lane probe ran under the plan's `bounded.py` instead. No damage.
3. **A runner-side apt red on the dev merge** (Microsoft package repo 403 / unsigned, in the host job's tool-install step). It was attributed from the job log before any re-run, and one `rerun --failed` cleared it. It is a provider-side instance with no row; if it recurs, the install step needs a fallback (a CI change, so a row, not a fix inside a sprint).

**Process fix:** none. E9 binds S2a3 and S2a4b.

**Bar-moving check (Gate 5 2c):** the last three landings (528 S2 plan, 529 S2a1, 530 S2a2) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 511–530; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a3 executor run**: Validate machinery and common checks, ≈166 lines, plus E4(a)'s control-character refusal, E9(a)'s zero-field preset golden and E9(c)'s literal-check hardening. Runner leg `named-s2a3`.
- Then S2a4a/S2a4b (with E9(b)'s kind rows), S2a5–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 531 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a3 LANDED (PR #999): `OnboardingAction.Validate` and its common checks (the bound law picks every class), plus E4(a) control-character refusal with LF allowed in review only, E9(a)'s zero-field preset golden and E9(c)'s escape-aware literal check; 194 lines; judge `pi:openrouter/minimax/minimax-m3` r1 PASS 98, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a can now refuse a malformed onboarding action with the law's class: schema, strings (now including control characters), id, kind, intent presence, review and the 128 KiB cap. S2a is at 636 of its 1,500-line cap. S2a4a (binding, paths and artifact, plus E10(a)) is next.

**Pick:** row 269 Phase 2a S2a3 + E4(a) + E9(a) + E9(c), which was 530's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 55. Both watermarks are absent, so the step-6a read covered #845 and #752 whole.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–530).
  - `mission-world` inbox: 0 unread. One controlplane notice on the shared list: the mission Go cache is now 48 GB (46 GB at 530). Informational; the loop takes no action.
  - No rotation due: it is Monday 03:xx local, before the 07:00 boundary, and #845 has 55 comments.
- **Gate 1:** local dev = origin/dev = `2ec7a69e` (530's record merge; untracked files only in the main checkout). No open PRs.
  - Dev CI on `2ec7a69e`: green at 530's record (4/4).
  - **Skill drift:** the resolved symlink target is the ailang main checkout, now 94 commits behind its origin. It differs from origin on `SKILL.md` and on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md` (the same five files as at 530). The pin worktree matches origin, so this iteration read every gate from the pin, following `SKILL.md`'s origin text: the copy equal to `origin/dev` wins.
- **Already-landed check:** `OnboardingAction.Validate` absent at base; `git log origin/dev -i --grep S2a3` returned nothing.
- **Orphan traces:** none. All eight mission slots were clean and held landed work.

**Routing evidence:** base=`d0c251859ab77172f4eebe57c5d2415743283d12`@2026-12-14T03:02:27Z (Gate 4). Gate 1 base `2ec7a69e016e4b5c0286ea2a8415337fc61485f7`@2026-12-14T02:10:03Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `b0f8a888`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex` only this fire, so `openrouter` was in ration and the reroute target was used as printed (at 529 and 530 it was over ration and the resolver went to Agent `opus`). No designer or planner ran this fire (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). It ran in slot `exec-1` on `sprint/world-iter531-row269-s2a3` at `2ec7a69e`, bounded at 1,800 s.
  - Run 1: rc 0, 269 s, 18 turns; 34 in + 73,410 cache-create + 1,059,731 cache-read + 19,591 out. `STATUS: DONE`, no git writes, `.snap/S2a3/`.
  - Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, in slot `judge-1` at `b0f8a888`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`, `mc_pi_provider_errors` `final_error=false`.
  - The PI handshake preamble was delivered verbatim; the judge reports `session_protocol_ack` `acked=true`.
  - Verdict `ok`, fenced, 558 s, 165 tool executions, 116 turns. Tokens: 146,744 in + 8,729,728 cache-read + 61,332 out. **$0.64 metered** (NDJSON `usage.cost`).
  - Tree restored: `git status --porcelain` shows only `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,152,766 · evaluator `pi:openrouter/minimax/minimax-m3` 8,937,804.
- **Metered:** $0.64 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named, each through its own lane's recipe. The resolver answered `recipe` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane, so neither used the Agent tool. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No designer or planner was due, and no role failed to spawn.

**What landed (PR #999; commit `b0f8a888`, 192 added, 2 removed, 4 files):**
- **S2a3 (plan §S2a3):** `host/approval/onboarding_action.go` (+96, pure; adds `fmt`, `reflect`, `unicode/utf8`):
  - `OnboardingRefusalError{Class, Err}` with `Unwrap`;
  - `onboardingJudgement` with `fail`, `facts(kind)` and `verdict(kind)`. The verdict asks the bound `OnboardingActionRefusal` mirror for the class, so Go never decides precedence;
  - `OnboardingAction.Validate` and `shape`, with independent schema, strings, id, intent-presence, review and canonical-size checks. The kind is judged by the mirror;
  - the string walk over the action and, explicitly, `*Profile` and `*Preset`.
- One `semantic-laws.json` exemption (`OnboardingAction.Validate`; exemptions 94 → 95).
- `host/approval/onboarding_action_test.go` (+92): `obClass`/`obRows` (`errors.As`, class asserted on every row) and 25 rows. They include the 131,072-byte boundary (accepted, with the exact length asserted), one byte over (`size`), and the precedence row "schema before kind and review".
- **E4(a), a controller decision recorded in the directive:** C0 controls and DEL are refused in every leaf as `strings`, and only `review` may hold LF. The evidence: the V4 sibling builds its review text with `\n` (`host/store/operator_finish_review.go:53`), and design §2.2 carries "the exact rendered review text". Rows: ESC, CR and TAB in review; DEL in a service field; 0x01 in the preset intent; LF in the profile intent and in a service field (the exemption's scope); and the accepted control "LF in review is accepted". The judge reviewed the decision and found no conflict.
- **E9(a):** the zero-field preset golden (`se_tools:false`, empty `profile`/`profile_sha`/`health_build`, `health_started_at:0`), which also passes `Validate`.
- **E9(c):** `host/store/onboarding_derive_drift_test.go` (+3/−2): the literal regex is escape-aware (`"(?:[^"\\]|\\.)*"`) and the space test is `unicode.IsSpace`. Still 31 literals; `contractGolden` unchanged.
- The controller checked `.snap/S2a3/` against the tree with `cmp` (4 of 4 files) and committed from the tree.
- Runner re-pinned at `~/.ailang/state/world-iter531/run-scratch/outside-s2.sh` (sha256 `23d2628f…`): only `BASE_SHA` (`2ec7a69e`) and `S` changed from 530's `63514904…`.

**Executor mutants:** E5, E6, E7, E8, E24 and E25; `profile-activate` accepted; intent presence off; the four E4(a) mutants (control check off, LF widened to every leaf, LF exemption removed, CR allowed in review); and the five E9(a) `omitempty` mutants (each killed only by the zero-field golden). All were killed. N0 survived, as the null control must. P18 (early return) and P19 (reversed order) survive alone, and the executor argued both are equivalent at S2a3. P18+P19 with schema moved last is killed by the precedence row.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`, `b0f8a888`): PASS 98, 0 blocking.** Fidelity 25, gates 15, mutation 28, size/census 15, honesty 15.
- **What it re-ran:** 10 gates, including the whole of `host/approval` and `host/store`, and `verify_ail.sh` (`all 66 onboarding sketch named tests pass`).
- **Mutants:** 24 it derived from the diff. All plan, directive and amendment mutants were killed, plus a UTF-8-check-off mutant, a silent schema failure, and an inverted `facts` helper. The survivors are N0 (null), P18, P19, and its own schema-first P18+P19 variant (M15b), all equivalent at S2a3.
- **Non-blocking (informational, no fix):** N0 the M15b/M15c interpretation note; N1 P18/P19 become killable at S2a4; N2 it checked the E9(c) sentinels with a standalone program rather than through the test.
- **Controller follow-up on N2:** `ctl-scratch/sentinel.sh` ran a vertical tab, an NBSP and an escaped quote plus space through the real `TestOnboardingDerivationLaws` in a copy of `b0f8a888`. Each fails with `literal-whitespace check failed` naming the right literal; the control is rc 0. Against the base test the first two give no such message and the third gives 30 on mis-paired fragments. Restored by `cmp`.
- **E10 (S2 plan):** P18 becomes killable at S2a4a and must be killed there (a co-occurring binding/paths/artifact and intent row).

**Controller legs outside the sandbox** on `b0f8a888` (load 5.8–22.5), all rc 0:
- named-s2a3 + envelope family + `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (445 s).

Base legs on `2ec7a69e` were all rc 0, `named-s2a3` included. That leg runs `TestOnboardingProof`, which already exists at base, so it does not discriminate at this checkpoint. The checkpoint's own witnesses are the rows and the mutants above.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #999 CI run 49198977488 on head `b0f8a888`: attempt 1 was 3/4. The `go race gate` failed only on `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410: 1 decisions …`). That is row 266's signature, **instance 22**, in a package this diff does not touch (0 `cmd/` files). Its two `DATA RACE` warnings are the gate's own known-positive control. Re-running only that job gave attempt 2: 4/4 green. `mergeable` MERGEABLE / CLEAN at the head.
- Merged with `--match-head-commit b0f8a888…` → merge `d0c251859ab77172f4eebe57c5d2415743283d12` (tree `21c6ca3e`, identical to the PR head's).

**Dev CI on the merge:** run 49202499382 (push, `d0c25185`). Attempt 1 was 3/4: the race job failed on `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `host/daemon` `TestServeStartsWhenTheProbeSpendsTheStartupClock` and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait` (Friction 2). The merge tree `21c6ca3e` is byte-identical to the PR head's, which passed the same job at PR attempt 2. Re-running only that job gave attempt 2: 4/4 green → LANDED.

**Ruled out:**
- **A second judge round for N0–N2.** None is a defect. N2's gap (sentinels not run through the test) was closed by the controller's own run, recorded above.
- **Running `go test ./...` before push.** S2a3 is not the sprint's last checkpoint. The changed packages ran whole, every census leg ran, and PR CI runs the full suite.
- **Treating the race red as this diff's.** The diff is pure `host/approval` code and one `host/store` test; the red is row 266's exact signature in `cmd/ailang-worldd`.

**Frictions:**
1. **The judge verified E9(c) outside the test.** It reported the narrowing honestly, and the controller closed it in one script. One instance; no rule change. Future directives should say "inject the sentinel into a scratch copy of the sketch's contract window and run the test" (530's E7(b) wording did that, this one did not).
2. **The race job went red twice on one tree, with different tests each time.** PR attempt 1 failed on row 266 (instance 22). Dev attempt 1 on the merge, whose tree is byte-identical to the PR head that had just passed, failed on three other tests that also have prior records: `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` ("the old staging dir survived the restart"), `host/daemon` `TestServeStartsWhenTheProbeSpendsTheStartupClock` (`/usr/local/bin/node --version` … "timed out after 5s") and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait`. All are timing-bound tests in packages this diff does not touch. Rows 266 and 297 own this class under rule (d). If the race job keeps needing a re-run on most landings, that is a reason to raise those rows' order, which is a ruling for Mark.

**Process fix:** none. E10 binds S2a4a.

**Bar-moving check (Gate 5 2c):** the last three landings (529 S2a1, 530 S2a2, 531 S2a3) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 512–531; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a4a executor run**: binding, paths and artifact checks with their envelope rows (≈95 lines), plus the "destination `/` refuses `paths`" row (E2) and E10(a)'s P18 precedence row. Runner leg `named-s2a4a`.
- Then S2a4b (with E9(b)'s kind rows), S2a5–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 532 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a4a LANDED (PR #1001): binding, paths and artifact checks with their envelope rows, plus E2's destination-root row and E10(a)'s law-over-Go precedence rows that kill the early-return mutant; 111 lines; judge `pi:openrouter/minimax/minimax-m3` r1 PASS 97, 0 blocking; weekly issue sweep queued four orphan issues as row 308 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now also refuses an onboarding action whose store, service identity, policy, checkout, chain, destination, target or artifact is malformed, each with the law's class. S2a is at 747 of its 1,500-line cap. S2a4b (intent rules, plus E9(b) and E11) is next.

**Pick:** row 269 Phase 2a S2a4a + E2's `/` row + E10(a), which was 531's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 58, #752 0 of 46. Both watermarks are absent, so the step-6a read covered #845 and #752 whole.
  - Step 6a: rc 0, 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–531).
  - `mission-world` inbox: 0 unread. One controlplane notice on the shared list: the mission Go cache is now 49 GB (48 GB at 531). Informational.
  - **Rotation due:** Monday 07:10 local, after the 07:00 boundary, and #845 was created 2026-12-07. Rotated at Gate 5: #845 closed with a pointer, new thread **#1002**, weekly report posted as its first comment; `mission-world-gh-issue` = 1002, `-prev` = 845.
  - **Weekly external-issue sweep (step 5): 4 orphans of 6 enumerated** (`gh issue list --state open` = 6, and the list length matched). Counts per issue across the charter, log, status archive, dashboard and log archive: `#996` 0/0/0/0/0, `#926` 0/0/0/0/0, `#906` 0/0/0/0/0, `#905` 0/0/0/0/0, `#845` 0/52/14/1/31 (the bookkeeping thread), `#792` 1/0/1/0/2. Known-tracked control `#999` = 2 in the charter; the negative control fired at 0. Triage-lite verdicts went into one queue row, **308**, and a verdict comment on each issue: #996 REAL by code read (a profile left out at load is never retried; only out-of-time probes re-probe, `host/daemon/workspace.go`); #926, #906 and #905 are feature proposals that need a design.
- **Gate 1:** local dev = origin/dev = `a462d3cc` (531's record merge; untracked files only in the main checkout). No open PRs.
  - **Dev CI on `a462d3cc` was RED** (run 49208762608, `go host build + test gate`), so it outranked the queue. Attempt 1 failed before any Go step: the runner's `apt-get update` got `403 Forbidden` from `packages.microsoft.com` (the same signature as 530's merge). Attempt 2 failed on `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait` (`shell trap cleanup exceeded bound: 29.917519231s`), row 254's load flake, folded into hygiene row 258. The commit is docs-only (7 `design_docs/` files). Attempt 3 was 4/4 green. Neither red is this repo's code; both reruns were the whole disposition.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`, the same five files as at 530 and 531. The pin worktree matches origin, so every gate was read from the pin.
- **Already-landed check:** `cleanAbs`, `launchdDomain` and `loopback` absent from `host/approval/onboarding_action.go` at base; `git log origin/dev -i --grep S2a4` returned only the plan commit `99b05c65`.
- **Orphan traces:** none. All slots held landed work.

**Routing evidence:** base=`6fc6fd134da52cdf353f9c358c22f09da4dcb6bc`@2026-12-14T06:51:23Z (Gate 4). Gate 1 base `a462d3ccb472368697b20e97929f017b0f55b197`@2026-12-14T06:10:35Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `d09908e0`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex` only, so `openrouter` was in ration and the reroute target was used as printed. No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter532-row269-s2a4a` at `a462d3cc`, bounded at 1,800 s.
  - Run 1: rc 0, 141 s, 13 turns; 24 in + 49,833 cache-create + 586,508 cache-read + 12,532 out. `STATUS: DONE`, no git writes, `.snap/S2a4a/`.
  - Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `d09908e0`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`, `mc_pi_provider_errors` `final_error=false`.
  - The PI handshake preamble was delivered verbatim; the judge reports `session_protocol_ack` `acked=true`.
  - Verdict `ok`, fenced, 602 s, 154 tool executions, 155 turns. Tokens: 298,267 in + 11,652,480 cache-read + 58,328 out. **$0.86 metered** (NDJSON `usage.cost`).
  - Tree restored: `git status --porcelain` shows only `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 648,897 · evaluator `pi:openrouter/minimax/minimax-m3` 12,009,075.
- **Metered:** $0.86 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named, each through its own lane's recipe. The resolver answered `recipe` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane, so neither used the Agent tool. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No designer or planner was due, and no role failed to spawn.

**What landed (PR #1001; commit `d09908e0`, 110 added, 1 removed, 2 files):**
- **S2a4a (plan §S2a4, the half E2 cut):** `host/approval/onboarding_action.go` (+64/−1, pure; adds `path`, `regexp`, `strconv`, `strings`):
  - the regexes `sha256Tag`, `launchdDomain`, `launchdLabel`, `loopbackAddress` and `onboardingTarget`; `cleanAbs`; `loopback` (127.0.0.1 or `[::1]`, port 1–65535 via `strconv`);
  - binding: a clean absolute store; launchd domain and label; `sha256:` record, plist and build; a loopback address; a tagged policy;
  - paths: a clean absolute checkout and destination, neither `/`; a 1–64 identity chain, each with a nonzero inode; a nonzero destination inode; the target grammar with no `..`, `.proposed.json` for a proposal and a plain `.json` (never `.proposed.json`) for a preset;
  - artifact: tagged.
  - No new exported function, so `semantic-laws.json` is unchanged and the lawratchet stays green.
- **E10(a), a controller decision recorded in the directive:** the new checks run AFTER the intent check in `shape`, while the law puts binding, paths and artifact BEFORE intent. The Go order now differs from the law order on purpose, so the rows "precedence: binding / paths / artifact before intent" kill P18 (`if len(j) > 0 { return }` after each check): `profile-propose precedence: binding before intent: class "intent", want "binding"`.
- **E2:** the row "destination `/`" kills X1 (dropping `|| a.Destination == "/"`).
- `host/approval/onboarding_action_test.go` (+46): class-asserting rows for every binding, path and artifact check, five precedence rows (the three above, "binding before artifact", "intent before size"), and accepted controls (`[::1]`, port 65535, a 64-entry chain with distinct inodes, a `user/<uid>` domain). The executor added three rows beyond the list (doubled-separator store, relative destination, a preset target without `.json`).
- The controller checked `.snap/S2a4a/` against the tree with `cmp` (2 of 2) and committed from the tree.
- Runner re-pinned at `~/.ailang/state/world-iter532/run-scratch/outside-s2.sh` (sha256 `abe38623…`): only `BASE_SHA` (`a462d3cc`) and `S` changed from 531's `23d2628f…`.

**Executor mutants:** E10–E22, E37, plist/build/label unchecked, X1, the empty chain, the separator target, P18 and the two accepted-control breakers (`[::1]` dropped; port `< 65535`): all killed. N0 (`|| false` on the artifact check, and on the store case) survived, as the null control must. P19 (reverse the Go blocks) survives and is equivalent: every check records into its own class and the law picks.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`, `d09908e0`): PASS 97, 0 blocking.** Fidelity 25, gates 15, mutation 27, size/census 15, honesty 15.
- **What it re-ran:** every directive gate, including the whole of `host/approval` and `verify_ail.sh` (`all 66 onboarding sketch named tests pass`). It reported `verify_ail.sh` rc 1 from the contract-quality parser (`Extra data: line 1 column 5`) and the same at base. The controller's `verify_ail` leg was rc 0 at both the head and the base with an isolated `AILANG_STATE_DIR`, so that reading is the judge sandbox's environment, not the tree.
- **Mutants:** its own walk of every changed line plus the plan's set. It re-derived every executor verdict, including P18 killed and P19 equivalent.
- **Non-blocking survivors (4), reproduced by the controller** (`ctl-scratch/repro.sh`, control rc 0, each mutant rc 0, restored by `cmp`): an upper-case label, a `system/<uid>` domain, a target over 255 bytes, and a one-entry chain are each unwitnessed. The shipped code refuses or accepts each correctly; no row pins it.
  - The judge called the target bound "equivalent because the 128 KiB cap dominates". That is wrong: a 300-byte target is far under the cap. Its proposed label row ("upper-case label is accepted") would have pinned the mutant. **Amendment E11** binds four rows with the shipped behaviour to S2a4b.

**Controller legs outside the sandbox** on `d09908e0` (load 2.7–6.6), all rc 0:
- named-s2a4a + envelope family + `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (186 s).

Base legs on `a462d3cc` were all rc 0, `named-s2a4a` included (that leg runs `TestOnboardingProof`, which exists at base, so it does not discriminate; the rows and mutants above do).

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1001 CI run 49227493801 on head `d09908e0`: **4/4 green at attempt 1**. `mergeable` MERGEABLE / CLEAN.
- Merged with `--match-head-commit d09908e0…` → merge `6fc6fd134da52cdf353f9c358c22f09da4dcb6bc` (tree `4c1942fb`, identical to the PR head's).

**Dev CI on the merge:** run 49230341868 (push, `6fc6fd13`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **A second judge round for the four survivors.** None is a wrong refusal or acceptance, and the rows that pin them are small and named (E11 at S2a4b).
- **Treating the judge's `verify_ail` rc 1 as a red.** The controller's isolated-state leg was rc 0 at head and base.
- **Treating `a462d3cc`'s dev reds as this mission's code.** A runner `apt` 403 and row 254's known load flake on a docs-only commit; attempt 3 was green.

**Frictions:**
1. **The judge proposed a fix that pinned its own mutant** ("upper-case label is accepted", class `""`), and called a reachable bound equivalent. Reproducing before acting caught both. One instance; no rule change: the existing "reproduce a judge's finding before acting on it" rule did its job.
2. **Dev CI needed three attempts on a docs-only record merge**, for two different infrastructure/load reasons. With 531 (race job twice) that is the third consecutive landing whose dev CI needed a rerun. Rows 258/266/297 own the class under rule (d); raising their order is a ruling for Mark, reported in the digest's Key find rather than filed as a new decision.

**Process fix:** none. E11 binds S2a4b.

**Bar-moving check (Gate 5 2c):** the last three landings (530 S2a2, 531 S2a3, 532 S2a4a) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 513–532; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a4b executor run**: the intent rules (`gitRef`, `gitOID`, `gitRemote`, `agentModel`, the per-kind `check` methods) with the intent family and survivor rows (≈123 lines), plus E2's two rows, E9(b)'s four kind rows and E11's four rows. Runner leg `named-s2a4b` (adds the `intent` family).
- Then S2a5–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 533 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a4b LANDED (PR #1004): the intent rules and the `TestOnboardingProof/intent` family, plus E2's untagged-toolchain row, E9(b)'s four kind rows, E11's witness rows and the controller's E12 correction of E11(c); 137 lines; judge `pi:openrouter/minimax/minimax-m3` r1 PASS 96, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now refuses an onboarding action whose profile or preset intent is malformed: a project or preset name that does not name its target, a root that climbs out of the checkout, unordered or untagged toolchains, malformed Git facts, an unknown agent or mode, or a profile pin without its health facts. S2a is at 884 of its 1,500-line cap. S2a5 (strict decode, digest and message) is next.

**Pick:** row 269 Phase 2a S2a4b + E2's X13 row + E9(b) + E11, which was 532's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 3 (its watermark file is absent, so the read covered the whole issue).
  - Step 6a: rc 0, 0 crash notices on #1002 and #845. The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–532).
  - `mission-world` inbox: 0 unread. Two controlplane notices on the shared list: the mission Go cache is now 50 GB (49 GB at 532), and this fire's planner/executor codex lanes are degraded (probe rc 75; executor handed to `claude:claude-sonnet-5-5`, the same lane as 529–532). Both informational.
  - Not a rotation week (rotated at 532); no sweep due.
- **Gate 1:** local dev fast-forwarded to origin/dev = `0b67ac02` (532's record merge; untracked files only in the main checkout). No open PRs from this account.
  - Dev CI on `0b67ac02`: 4/4 green at attempt 1 (run 49238460567; check-runs total 4, all success).
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from the pin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`, the same five files as at 530–532. The pin copy's own rule (c) says the copy equal to `origin/dev` wins, so every gate was read from the pin.
  - **The rig rebooted between 532 and 533**: `uptime` read 1 h 06 at Gate 3 (10 days at 532). Load was 16–30 during the base legs. Nothing was lost: all mission slots were clean and every 532 branch had landed.
- **Already-landed check:** `gitRef`, `gitOID`, `gitRemote` and `agentModel` absent from `host/approval/onboarding_action.go` at base; `git log origin/dev -i --grep S2a4b` returned only 532's record commit (which names S2a4b as next).
- **Orphan traces:** none. Every mission slot was clean and held landed work.

**Routing evidence:** base=`0b67ac02c65606a2eeb7d9745412b0ffb20acd30`@2026-12-14T10:57:56Z (Gate 1). The Gate 3 snap was identical (no drift). Gate 3b targets: PR head `460ae25d`, then this iteration's own merge `9dd6c55d`.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex` only, so the reroute target was in ration and used as printed. No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter533-row269-s2a4b` at `0b67ac02`, bounded at 1,800 s.
  - Run 1: rc 0, 253 s, 21 turns; 32 in + 71,095 cache-create + 1,008,512 cache-read + 19,059 out. `STATUS: DONE`, no git writes, `.snap/S2a4b/`.
  - Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `460ae25d`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`.
  - The PI handshake preamble was delivered verbatim (diffed against the skill text); the judge reports `session_protocol_ack` `acked=true`.
  - Verdict `ok`, fenced, 611 s, 143 tool executions, 0 provider errors. Tokens: 533,901 in + 9,177,216 cache-read + 66,612 out. **$0.79 metered** (NDJSON `usage.cost`).
  - Tree restored: `git status --porcelain` shows only `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,098,698 · evaluator `pi:openrouter/minimax/minimax-m3` 9,777,729.
- **Metered:** $0.79 of the $5 budget.
- **Operator's standing request met:** the request asked for the roles to be spawned exactly as the skill's routing table specifies. The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane. So each role ran through its own lane's recipe, not the Agent tool. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No designer or planner was due, and no role failed to spawn.

**What landed (PR #1004; commit `460ae25d`, 136 added, 1 removed, 2 files):**
- **S2a4b (plan §S2a4, the half E2 cut):** `host/approval/onboarding_action.go` (+51/−1, pure):
  - the regexes `gitRef`, `gitOID` (40 or 64 hex), `gitRemote` and `agentModel`;
  - `OnboardingProfileIntent.check`: the project matches the exec grammar and names the `.proposed.json` target; the root is relative, clean, and neither `..` nor `../…`; 1–8 toolchains, each `sha256:`-tagged and strictly above its predecessor;
  - `OnboardingPresetIntent.check`: the checkout equals the action's; the name is not `se-tools`, is at most 51 bytes, matches the grammar and names the `.json` target; base, base OID, remote and remote URL; agent in {codex, agy, claude}, a model, mode in {headless, interactive}; a profile pin needs se-tools, its sha, `health_started_at` and `health_build`, and with no profile no pin field may be set;
  - `shape` calls the check of the intent the action carries through a `switch` (profile first), recording into `intent`; the law still picks the class.
  - No new exported function, so `semantic-laws.json` is unchanged and the lawratchet stays green.
- `host/approval/onboarding_action_test.go` (+85): `t.Run("intent", obIntent)` with the plan's 11 profile and 20 preset rows and its three accepted controls (8 toolchains under a sub-directory root; claude interactive with a 64-hex base OID and no profile; a 51-byte name); the amendment rows in `obEnvelope`.
- **Executor decision, judge-confirmed:** the dispatch is a `switch`, not two `if`s. With two `if`s, "both intents" alone no longer kills E23 (the preset check also fails on the profile target and masks the dropped exclusivity rule). The judge reproduced this (its F4); E23 is still killed by "no intent" in either form.
- **E12, a controller decision recorded in the directive:** E11(c) asked for a 255-byte target to be accepted. That is impossible once the intent rules land: `episodePattern` caps a project at 64 bytes (`host/approval/request.go:93`). The rows are "a 256-byte target" → `paths` and "a 255-byte target passes paths" → `intent`. The plan's own earlier lesson (iteration 527: read amendment rows against the code before handing them on) caught it before the run.
- **E9(b), a controller decision:** the four kind rows are `Validate` rows, not sketch rows, so `minRows` and Leg 2j stay at 66 names.
- E2's decode-boundary row (X17) moves to S2a5, as E2 provides.
- The controller checked `.snap/S2a4b/` against the tree with `cmp` (2 of 2) and committed from the tree.
- Runner re-pinned at `~/.ailang/state/world-iter533/run-scratch/outside-s2.sh` (sha256 `722cd424…`): only `BASE_SHA` (`0b67ac02`) and `S` changed from 532's `abe38623…`.

**Executor mutants:** the plan's E23–E36 (E27a and E35 included), the toolchain lower bound, descending order, mode, the remote-URL tag, the dispatch removed, X13, the four E9(b) `kindOK` variants, E11(a)(b)(d), the three E12 bound mutants, the four accepted-control breakers and P18: all killed. N0 (`|| false` on the toolchain-count clause) survived, as the null control must.

**Controller reproduction** (`ctl-scratch/repro.sh` on a copy of `460ae25d`; control rc 0, every file restored by `cmp`): `{0,254}` → `*` / `{0,255}` killed by "a 256-byte target" (`class "intent", want "paths"`); → `{0,253}` killed by "a 255-byte target passes paths"; X13 killed by its row (`class "", want "intent"`); E36 killed by "short base OID"; the four E9(b) variants each killed by their named row; N0 rc 0.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`, `460ae25d`): PASS 96, 0 blocking.** Fidelity 25, gates 14, mutation 28, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `TestOnboardingProof` with both families and the whole of `host/approval`. It reported `verify_ail.sh` rc 1 in its sandbox, and rc 1 at base too (`Observatory:` lines before the JSON). The controller's `verify_ail` leg was rc 0 at both the head and the base with an isolated `AILANG_STATE_DIR`, so that reading is the sandbox's environment (the same as at 531 and 532).
- **Mutants:** its own walk of every changed production line plus the plan's set. It re-derived every executor verdict and confirmed the E12 correction and the E9(b) placement.
- **Non-blocking survivors, checked by the controller** (same harness):
  - F1: `gitRef` without `-` in its class survives. No row uses a dashed base, and the shipped code ACCEPTS `feature/x-y`.
  - F2: `gitRemote` `{1,64}` → `+` survives. No row sets a remote over 64 bytes.
  - F5 is **refuted**: `agentModel` without `-` is killed by the accepted control's `claude-opus-5-5` model (`:284`). The judge named "model with a space" as the killing row; it is not.
  - The judge's proposed rows "base with a dash" → `intent` and "model with a dash" → `intent` would each assert the mutant's behaviour. **Amendment E13** binds the shipped behaviour to S2a5: an accepted dashed base, and a 65-byte remote → `intent` with an accepted 64-byte control.

**Controller legs outside the sandbox** on `460ae25d` (load 10–18), all rc 0:
- named-s2a4b with families `[envelope intent]` (rc 3 at base, where the intent family is absent: the leg discriminates), `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (196 s).

Base legs on `0b67ac02` were all rc 0 except the expected `FAMILIES named-s2a4b` rc 3.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1004 CI run 49274676501 on head `460ae25d`: **4/4 green at attempt 1**. `mergeable` MERGEABLE / CLEAN.
- Merged with `--match-head-commit 460ae25d…` → merge `9dd6c55d9476fa01881a79166e53da45c635e06f`.

**Dev CI on the merge:** run 49277244912 (push, `9dd6c55d`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **A second judge round for F1 and F2.** Neither is a wrong refusal or acceptance, and the rows that pin them are small and named (E13 at S2a5).
- **Treating the judge's `verify_ail` rc 1 as a red.** The controller's isolated-state leg was rc 0 at head and base.
- **E11(c) as written** ("a 255-byte target → `""`"). It is unsatisfiable once the intent rules land; E12 replaces it.

**Frictions:**
1. **The controller's own mutant harness produced four vacuous kills.** The scratch E9(b) mutants need `import "strings"` in `onboarding_law.go`, and the guard `'"strings"' not in s` skipped the import, because the file already contains `"strings"` as a class name. All four "killed" with rc 1 from `undefined: strings`. Caught because no failing row printed (rule (e): a paired reading that disagrees with a single reading means suspect the instrument). Re-run with the import: four genuine kills. One instance; no rule change, since the existing read-the-failing-line discipline caught it.
2. **The judge again proposed rows that would pin their own mutant** (2 of 3 here; 1 at 532), and it named a wrong killing row for F5. Reproducing before acting caught both. This is the second instance in two iterations. The existing "reproduce a judge's finding before acting on it" rule covers it, and the directive already carried the "state the class under the SHIPPED code" sentence that 532's friction prompted. The judge did not follow it; note it for a third instance.

**Process fix:** none. E13 binds S2a5.

**Bar-moving check (Gate 5 2c):** the last three landings (531 S2a3, 532 S2a4a, 533 S2a4b) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 514–533; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a5 executor run**: strict decode, digest and message (≈162 lines), plus E2's X17 row ("decode at exactly 131,072 canonical bytes is accepted") and E13's three rows. Runner leg `named-s2a5` (adds the `decode` family).
- Then S2a6–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 534 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a5 LANDED (PR #1006): strict onboarding decode, the signature digest and the 99-byte proof message with the `TestOnboardingProof/decode` family, a controller-added literal hex golden, E2's X17 decode-boundary row and E13's three intent rows; 175 lines; judge Agent `opus` r1 PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a can now decode an onboarding action strictly from its canonical bytes and compute the exact message a passkey will sign. Non-canonical, oversized, non-UTF-8, NUL-bearing, duplicate-key, trailing, unknown-key and mistyped inputs are all refused before validation. S2a is at 1,059 of its 1,500-line cap. S2a6 (the confirmation law without the counter) is next.

**Pick:** row 269 Phase 2a S2a5 + E2's X17 row + E13, which was 533's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 6, and #845 had 0 of 59 (no watermark file for either, so both were read whole).
  - Step 6a: rc 0, 0 crash notices on #1002 and #845. The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–533).
  - Shared controlplane list: the mission Go cache notice (52 GB at the notice, 54 GB measured at Gate 5; 50 GB at 533), informational. No `mission-world` directive or cross-mission request.
  - Not a rotation week (rotated at 532); no sweep due.
- **Gate 1:** local dev = origin/dev = `c1db1fa3` (533's record merge; untracked files only in the main checkout). No open PRs from this account.
  - Dev CI on `c1db1fa3`: check-runs total 4, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from the pin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`; the other 8 resource files match. Same five as at 530–533. The pin's rule (c) says the copy equal to `origin/dev` wins, so every gate was read from the pin.
- **Already-landed check:** `DecodeOnboardingAction` and `OnboardingActionMessage` absent from `host/approval/onboarding_action.go` at base (0 matches); `git log origin/dev -i --grep S2a5` returned only 533's record commit.
- **Orphan traces:** none. Every mission slot was clean except `judge-1`'s `.judge/` directory from 533 (reset when this fire acquired it).

**Routing evidence:** base=`c1db1fa3f81afef931b74a99506dfb8b0dfabede`@2026-12-14T14:57:45Z (Gate 1). Gate 3b targets: PR head `b39bada7`, then this iteration's own merge ``c824de56bc09ea7c52dc03cbb05eac35bdcae119``.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge`: `MISSION_OVER_RATION` was `codex openrouter`, so the first fallback (`pi:openrouter/minimax/minimax-m3`) was skipped, `claude:claude-sonnet-5-5` is the executor's own model, and `opus` was the target. No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter534-row269-s2a5` at `c1db1fa3`, bounded at 1,800 s.
  - Run 1: rc 0, 267 s, 20 turns; 38 in + 67,673 cache-create + 1,157,037 cache-read + 16,333 out. `STATUS: DONE`, no git writes, `.snap/S2a5/`.
  - Subscription, so $0 metered.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model opus`, foreground (`run_in_background: false`), prompt starting `MISSION-ROLE: evaluator`, directive file `judge-scratch/directive-r1.md` (8,264 B). Slot `judge-1` detached at `b39bada7`. 448 s, 23 tool uses, 124,687 subagent tokens. It could not write its report file (the harness blocks sub-agent report writes, as at 524–529); the controller saved the report to `judge-scratch/REPORT-r1.md`. Tree restored: `git status --porcelain` empty.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,241,081 · evaluator Agent `opus` (`claude-opus-5-5`) 124,687.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the request asked for the roles to be spawned exactly as the skill's routing table specifies. The resolver answered `recipe <provider:model>` for the executor, and the routing table says the Agent tool is not a valid path for that answer, so the executor ran through the claude lane recipe. The evaluator answer was `reroute opus`, an alias, so the judge was spawned with the Agent tool (`model: opus`). The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model in a fresh context (same vendor; the cross-vendor lane, openrouter, was over ration — `judge-independence: same-vendor-different-model-fresh-context`). No designer or planner was due, and no role failed to spawn.

**What landed (PR #1006; commit `b39bada7`, 172 added, 3 removed, 3 files):**
- **S2a5 (plan §S2a5):** `host/approval/onboarding_action.go` (+74/−3, pure; new imports `crypto/sha256`, `encoding/binary`, `errors`):
  - `ErrOnboardingDecode`, `OnboardingActionPrefix`, `OnboardingActionMessageLen` (99);
  - `DecodeOnboardingAction`: cap, UTF-8, NUL, `strictObject`, `DisallowUnknownFields`, canonical equality, then `Validate`; every refusal before `Validate` wraps `ErrOnboardingDecode` (`%w: %w`);
  - `OnboardingSignatureDigest`, `OnboardingActionMessage`, `OnboardingActionMessageHash`.
  - Byte-identical to the trial's `db022f5` except that `OnboardingActionLifetime` and the `time` import are left to S2a6, which uses them.
- `design_docs/semantic-laws.json` (+4): codec class A for `DecodeOnboardingAction`; crypto class A for the message, hash and digest. Removing any one reds the lawratchet (executor and judge).
- `host/approval/onboarding_action_test.go` (+94): `t.Run("decode", obDecode)`; E13's three rows in `obIntent`.
- **Controller addition, judge-confirmed:** a literal hex golden for the message (digest `0x11`×32, challenge `0x22`×32, expiry 1600). The trial's check rebuilt its expected bytes with the same `append`s as production. With the rebuild and distinctness checks disabled, the golden alone kills D8, D9, a dropped NUL and a little-endian expiry (judge).
- Runner re-pinned at `~/.ailang/state/world-iter534/run-scratch/outside-s2.sh` (sha256 `5c3ede06…`): only `BASE_SHA` (`c1db1fa3`) and `S` changed from 533's.

**Executor mutants:** D1–D4, D6, D7, D8 (golden + distinctness), D9 (golden), D10, D11, the unwrapped refusal, little-endian expiry, the length constant, X17, E13(a), E13(b) ×3, and D5+D6: all killed. D5 alone survived (equivalent, as the plan says). N0 and N0b survived, as null controls must.

**Judge r1 (Agent `opus`, `b39bada7`): PASS 92, 0 blocking.** Fidelity 23, gates 15, mutation 25, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `verify_ail.sh` (rc 0, Leg 2j all 66) and `TestOnboardingProof` with all three families. 78 mutant runs, every one compiled.
- **Equivalent, with reasons:** D5, D6b (canonicalisation error ignored), `Decode`'s error ignored, `Validate` refusal returning a zero action.
- **Non-blocking survivors, reproduced by the controller** (`ctl-scratch/repro.sh` on a copy of `b39bada7`; control rc 0; X17 killed at `:382` as the positive control; N0 rc 0; file restored by `cmp`): X17b (`> Max+1`), D7b (a `Validate` refusal wrapped in `ErrOnboardingDecode`), D10b (`expiry <= 0`), M9 (`uint64(uint32(expiry))`).
- **The judge's proposed rows, checked both ways** (`ctl-scratch/rows.py` + `repro2.sh`): with all four added the control stays rc 0, and each mutant fails on its own row (`:391`, `:341`, `:372`, `:354`). **Amendment E14** binds them to S2a6. Unlike 532 and 533, no proposed row pinned its mutant: this directive asked the judge to confirm each row PASSES at the shipped code and FAILS under the mutant, and it did.
- **To row 307:** the byte-guard order (R1 NUL before UTF-8, R2 cap after NUL) is unwitnessed; only the reported cause changes. W4 and D3b change only a cause or message.

**Controller legs outside the sandbox** on `b39bada7` (load 7–9), all rc 0:
- named-s2a5 with families `[envelope intent decode]` (rc 3 at base, where the decode family is absent: the leg discriminates), `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (202 s).

Base legs on `c1db1fa3` were all rc 0 except the expected `FAMILIES named-s2a5` rc 3.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1006 CI run 49319000482 on head `b39bada7`: **4/4 green at attempt 1**. `mergeable` MERGEABLE / CLEAN.
- Merged with `--match-head-commit b39bada7…` → merge `c824de56bc09ea7c52dc03cbb05eac35bdcae119`.

**Dev CI on the merge:** run 49322572678 (push, `c824de56`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **A second judge round for N1–N4.** None is a wrong refusal or acceptance, and each fix is a small named row already checked both ways (E14 at S2a6).
- **Folding E14 into this PR.** S2a5 is green and judged as built; the rows land with the next checkpoint, as E11 and E13 did.

**Frictions:**
1. **No new friction.** The two process lessons from 532–533 held: the directive told the judge to confirm a proposed row passes at the shipped code and fails under the mutant (it did, 4 of 4), and it told the executor that a compile error is not a kill (it reported "non-compiling runs excluded").
2. The Agent-tool judge again could not write its report file; the controller saved it. This is known (524–529) and the directive already asks for the report in the final message.

**Process fix:** none. E14 binds S2a6.

**Bar-moving check (Gate 5 2c):** the last three landings (532 S2a4a, 533 S2a4b, 534 S2a5) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 515–534; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a6 executor run**: the confirmation law without the counter (≈206 lines; `onboarding_signed.go`, `ConfirmOnboardingAction`, W1–W14, the 600 s lifetime boundary, one exemption), plus E14's four decode-family rows. Runner leg `named-s2a6` (adds the `confirm` family). E8 N3 applies: Confirm sets facts and lets `OnboardingActionRefusal` pick the class.
- Then S2a7–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 535 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a6 LANDED (PR #1010): the onboarding confirmation law without the counter (`onboarding_signed.go`, `ConfirmOnboardingAction`, the `TestOnboardingProof/confirm` family, the 600 s boundary) plus E14's four decode rows; 236 lines; built without the pruned trial; judge Agent `opus` r1 PASS 93, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a can now judge a passkey confirmation of an onboarding action: format, admission, the row's digest, a lifetime of at most 600 s, the approver at now, and the WebAuthn assertion over the 99-byte onboarding message. Every check records a fact and the bound law picks the class. S2a is at 1,295 of its 1,500-line cap. S2a7 (counter, accessors, cross-kind and binding) is next.

**Pick:** row 269 Phase 2a S2a6 + E14's four decode rows, which was 534's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 8; no watermark file, so it was read whole.
  - Step 6a: rc 0, 0 crash notices on #1002 and #845. The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–534).
  - Shared controlplane list: the mission Go cache notice (53 GB), informational. The `mission-world` inbox had no unread message.
  - Not a rotation week (rotated at 532); no sweep due.
- **Gate 1:** local dev was 6 behind origin/dev; fast-forwarded (clean tree, untracked files only) to `104720cf`, the merge of PR #1008 (an out-of-loop commit moving every AILANG role from v1.0.0-rc.5 to v1.0.0). No open PRs from this account.
  - **Dev CI on `104720cf`: RED.** The race job failed on `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656` "the old staging dir survived the restart"); the job's two DATA RACE blocks are the gate's own known-positive control. This is row 259's flake (recorded at 2 earlier merges); #1008 touches no seed code. Re-ran the failed job: run 49365756463 attempt 2 **4/4 green**.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`; the pin copy equals origin on all of them. Gates 0–1 are identical in both; gates 2–5 were read from the pin.
- **Already-landed check:** `onboarding_signed.go` absent at base; `git log origin/dev -i --grep S2a6` returned only record commits.
- **Orphan traces:** none. Every mission slot was clean.

**Routing evidence:** base=`104720cff8105a6f38d3f407a260531f9eddc86f`@2026-12-14T18:58:36Z (Gate 1; re-measured identical before the slot acquire). Gate 3b targets: PR head `c400667b`, then this iteration's own merge `0d851781931f7ef0ef5158e06057bac1632c1c24`.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge` (`MISSION_OVER_RATION` = `codex openrouter`). No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter535-row269-s2a6` at `104720cf`, bounded at 1,800 s.
  - Run 1: rc 0, 297 s, 24 turns; 42 in + 103,459 cache-create + 1,689,461 cache-read + 27,105 out. `STATUS: DONE`, no git writes, `.snap/S2a6/` (all five files `cmp`-identical to the worktree).
  - Subscription, so $0 metered.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model opus`, foreground (`run_in_background: false`), prompt starting `MISSION-ROLE: evaluator`, directive file `judge-scratch/directive-r1.md`. Slot `judge-1` detached at `c400667b`. 405 s, 30 tool uses, 132,034 subagent tokens. It wrote a short report file (907 B); the full report is its final message, saved by the controller to `judge-scratch/REPORT-r1-full.md`. Tree restored: `git status --porcelain` empty.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,820,067 · evaluator Agent `opus` (`claude-opus-5-5`) 132,034.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the resolver answered `recipe <provider:model>` for the executor, and the routing table says the Agent tool is not a valid path for that answer, so the executor ran through the claude lane recipe. The evaluator answer was `reroute opus`, an alias, so the judge was spawned with the Agent tool (`model: opus`). The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model in a fresh context (same vendor; the cross-vendor lane, openrouter, was over ration — `judge-independence: same-vendor-different-model-fresh-context`). No designer or planner was due, and no role failed to spawn.

**Two inputs changed under the plan:**
- **Pin v1.0.0.** The plan's run contract names `v1.0.0-rc.5`; PR #1008 retired it. The executor, judge and runner used `~/.pinned-ailang/v1.0.0/ailang` (`AILANG v1.0.0`, commit `32083c8`). Base legs at `104720cf` on v1.0.0: all rc 0 except the expected `FAMILIES named-s2a6` rc 3.
- **The plan's scratch is gone.** `world-iter528/plan-scratch` (the trial tree, `trial-s2a.patch`, `tools/mutants.py`, `tools/attribute.py`) no longer exists; `world-iter529` is gone too, `530`–`535` remain. Cause: the driver's `_mc_prune_iter_state` (keep the newest 2 `world-iter*` dirs plus anything modified in 24 h). The plan calls the trial reference-only, so S2a6 was built from the plan spec and the shipped V4 operator law. The runner survives as each fire's re-pinned copy. This is a harness defect, so it was **escalated, not fixed**: `ailang mission ticket file --signature prune:iter-state-deletes-live-plan-scratch --blocking none` (id `inbox_1797274924661_f81f2b88`), queue row 309.

**What landed (PR #1010; commit `c400667b`, 234 added, 2 removed, 5 files):**
- **S2a6 (plan §S2a6):** `host/approval/onboarding_signed.go` (+87, new, pure): `SignedOnboardingAction` (without `confirmed`/`artifactHash`, plan P17), `OnboardingConfirmInput`, `ConfirmOnboardingAction`, `onboardingDigest`, `onboardingProof`.
  - `ConfirmOnboardingAction` records shape, admission (`Admit`, P1), digest (stored ≠ canonical), lifetime (`ExpiresAt − CreatedAt > 600`) and the proof, then calls `j.verdict(kind)`. The only early return is the nil-passkey branch, after P3w has recorded `approver`.
  - `onboardingProof` records format (≠ webauthn, wrapping `ErrVerbFormat`), `checkApprover` at now, and `assertionSteps` (W1–W14) over `OnboardingActionMessageHash(d, challenge, expiry)`. No W15.
- `host/approval/onboarding_action.go` (+4): `OnboardingActionLifetime = 10 * time.Minute` and the `time` import.
- `design_docs/semantic-laws.json` (+1): `ConfirmOnboardingAction` (verification pipeline, class A). Removing it reds the ratchet ("1 problems"; executor and judge).
- `host/approval/onboarding_signed_test.go` (+131, new): `obPasskey` (EdDSA seed 84), `obAssert`/`obIn`/`obRefused`, `obConfirm` — accepted controls for both kinds, 22 refusal rows per kind, the 600 s boundary.
- `host/approval/onboarding_action_test.go` (+11/−2): `t.Run("confirm", obConfirm)`; E14 (a)–(d).

**Executor deviations (judge: all accepted).** "Stored bytes differ" is refused as admission (P1 `RefuseDigestMismatch`, as in the V4 law and Plan decision 6), not digest as the plan's witness list said; "no enrolled passkey" as approver (P3w), as the plan's approver list says; `ErrOperatorLifetime` reused as the cause; `t.Errorf` in the accepted control.

**Executor mutants:** P1, P2, P3, P4, P5, P6, P9, P9b, P21, assertion steps skipped, challenge and expiry dropped from the hash, X17b, D7b, D10b, M9, little-endian: all killed. N1 survived, as a null control must.

**Judge r1 (Agent `opus`, `c400667b`): PASS 93, 0 blocking.** Fidelity 24, gates 15, mutation 25, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `verify_ail.sh` (rc 0, Leg 2j all 66) and `TestOnboardingProof` with all four families; a `len(j) > 1` probe showing no confirm row breaks more than one fact; 40+ mutants of its own.
- **Equivalent, with reasons:** the digest compared to `BytesDigest`, `checkApprover` with `in.Format`, a fact set in the nil-passkey branch, the hash over `StoredDigest`, early returns after format/approver.
- **Non-equivalent survivors, reproduced by the controller** (`ctl-scratch/repro.sh` on `git archive c400667b`; control rc 0; each mutant rc 0 against the shipped rows; N1 rc 0): L-neq (`!=` 600), H-exp-created600 (the hash over `CreatedAt+600`), A-nowCreated (approver at creation), V-verdict-kind (`j.verdict(OnboardingProfilePropose)`, under which a `profile-activate` action is **accepted**).
- **The judge's proposed rows, checked both ways:** with them added, the control stays rc 0 and each mutant fails on its row (`:134` "a 300 s lifetime" ×2, `:139` "enrolled at now", `:149` "a profile-activate action"); N1 still survives; the test file restored by `cmp`. **Amendment E15** binds them, plus the judge's schema row for SH-off (P18), to S2a7.
- **To row 307:** NB-5 (the nil-passkey branch records no fact; with `checkApprover` off, "no enrolled passkey" panics at `bytes.Clone`), NB-6 (digest rows pass `want nil`; `ErrOperatorLifetime` text; Plan decision 3 vs E14(b)).

**Controller legs outside the sandbox** on `c400667b` (load 3–5), all rc 0: named-s2a6 with families `[envelope intent decode confirm]` (FAMILIES rc 3 at base: the leg discriminates), `-laws`, lawratchet, semantic-share, pure-approval, no-mint-judge, no-exec-site, v4-parity (20 + 34), fmt, vet, vet-linux, compile, verify_ail, context-roots, broker-guard (41), whole `host/approval`.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1010 CI run 49370807368 on head `c400667b`: **4/4 green at attempt 1**. Merged with `--match-head-commit c400667b…` → merge `0d851781931f7ef0ef5158e06057bac1632c1c24`.
- **An attended commit landed between the PR's CI and the merge:** PR #1009 (`d193cc6f`, `host/store/invocation_intents*.go`, merged 19:26Z) — disjoint files from S2a6. The merge commit combines both trees, which the dev-CI-on-merge run covers.

**Dev CI on the merge:** run 49374229285 (push, `0d851781`). Attempt 1 was 3/4: the race job failed `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`), row 266's flake, named in the plan's known-unrelated list; neither #1010 nor #1009 touches that package. Re-ran the failed job: **attempt 2 4/4 green** → LANDED.

**Ruled out:**
- **A second judge round for E15.** None of the survivors is a wrong refusal or acceptance at the shipped code, and each fix is a small named row already checked both ways.
- **Folding E15 into this PR.** S2a6 is green and judged as built; the rows land with S2a7, as E11, E13 and E14 did.
- **Recreating the trial from memory or keeping scratch out of the prune by renaming it.** The first is not evidence; the second is a local workaround for a harness defect, which Gate 2 forbids. Ticket filed instead.

**Frictions:**
1. **The plan's reference trial was deleted mid-sprint** by the driver's iter-state prune (instance 1). Not blocking for S2a6–S2a8 (reference-only), but every multi-iteration plan that keeps scratch under `<mission>-iter<N>` has the same exposure. Ticketed.
2. **Two race-job flakes, two re-runs:** dev arrived red on the out-of-loop pin merge #1008 (row 259, broker seed survivor; a re-run cleared it), and this fire's own merge hit row 266 (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`). Both are in packages no diff this fire touched.
3. The Agent-tool judge again wrote only a short report file; its final message carried the full report. Known (524–534); the directive already asks for the report in the final message.

**Process fix:** none. E15 binds S2a7; the S2a7 directive uses the v1.0.0 pin and drops the trial reference.

**Bar-moving check (Gate 5 2c):** the last three landings (533 S2a4b, 534 S2a5, 535 S2a6) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 516–535; the attended-only rule holds; this fire's harness defect was escalated as a ticket, not worked).

**Next:** row 269 Phase 2a **S2a7 executor run**: W15 (counter), `Binds`/`ApprovedBy`/`PasskeyUse`, the W-step assertion rows, the precedence rows, the crosskind and binding families (≈180 lines), plus E15's four confirm rows. Runner leg `named-s2a7`.
- Then S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch), row 309 (ticket, fleet-owned) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.
