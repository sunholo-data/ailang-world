# Row 273 Phase 3 · Messages read and draft · S1

Iteration 504 · design r2 · detached base `587c2936d921c84918a23f2df76f464cc86ba72d` · D-WORLD-142 = A, resolved by Mark on 2026-12-08. Planner and executor use `codex:gpt-6.2-sol`. The planner used the role’s provider pin when the agent-tool resolver returned `opus fail-closed:no-doc`. [Ruling](../world-mission.md#human-decision-ledger-authoritative-current-state) · [Ratified design r2](w-agent-messages-read-and-draft.md)

## Checkpoints

| ID | Deliverable | Added | Deleted | Own increment | Cumulative |
|---|---|---:|---:|---:|---:|
| S1a | Checked laws, drift binding, and flags-first peek seam | 192 | 27 | **219** | **219** |
| S1b | Connector admission cut, draft validation, and assistant guidance | 142 | 82 | **224** | **443** |

The 443 estimate charges additions and deletions at each checkpoint. Scratch `git diff --no-index --numstat` measured the argv extraction at +38/−17 and the follow-on transport hunk at +40/−38. The trial mirror is 43 lines and the checked S1 sketch is 56 lines. Remaining test and wiring allocations are estimates. Proof-first staging keeps the runtime cut, its behavioral tests and assistant changes together in S1b. S1a gives existing reads `--peek` while existing grants and admission continue through that checkpoint. S1b applies the checked laws at the transport boundary.

| Stage | Incremental path | + / − / total | Edit |
|---|---|---:|---|
| S1a | `host/connector/ailang_messages.go` | 38 / 17 / 55 | Pure argv seam and read flags |
| S1a | `host/connector/ailang_messages_test.go` | 22 / 9 / 31 | M1 and preparation of shared refusal/argv assertions |
| S1a | `host/connector/messages_law.go` | 43 / 0 / 43 | Six mirrors |
| S1a | `host/connector/messages_law_drift_test.go` | 28 / 0 / 28 | Replay and count parsed rows |
| S1a | `design_docs/sketches/messagesauthority.ail` | 56 / 0 / 56 | Six r2 laws and Unicode vectors |
| S1a | `scripts/verify_ail.sh` | 2 / 0 / 2 | Module and five named verified identities |
| S1a | `design_docs/semantic-laws.json` | 3 / 1 / 4 | Binding, source role, and ratchet scope |
| S1b | `host/connector/ailang_messages.go` | 40 / 38 / 78 | Dispatcher deletion, preflight and draft checks |
| S1b | `host/connector/gateway.go` | 12 / 0 / 12 | Two messages-specific hooks in `Gateway.Call` |
| S1b | `host/connector/config.go` | 3 / 0 / 3 | Load guard after generic mode parsing |
| S1b | `host/connector/ailang_messages_test.go` | 80 / 42 / 122 | Runtime and config tests, adapted prior assertions |
| S1b | `apps/world-assistant/README.md` | 6 / 1 / 7 | Explain pause and exact draft grant |
| S1b | `apps/world-assistant/heartbeat.schedule.json` | 1 / 1 / 2 | Remove unread-message task clause |

## S1a · Proof and peek argv

- Extract pure `messagesArgv(toolName string, args map[string]any) ([]string, error)` from the transport switch. Preserve timeout, fake injection and success/error redaction. Its read arm validates the ID and calls `readMessageArgv(id string) []string`, which returns `[]string{"messages", "read", "--peek", "--json", id}`. This seam stays on the runner path S2 will admit. Go flag parsing stops at the first positional. Preserve current list defaults and clamps 20/1/100 in this dormant builder for S1b. S2 owns the new limit law. [Base argv](../../host/connector/ailang_messages.go#L36) · [Design V13–V14](w-agent-messages-read-and-draft.md#12-verification-log)
- **J1.** `TestReadMessageArgvPeeksFlagsFirst` directly asserts the exact pure-builder slice and its use by `messagesArgv`. Keep the existing fake-runner read assertion with corrected argv in S1a. S1b has a separate gateway refusal witness under broad and exact grants with zero runner calls.
- Add the six r2 laws under `module sketches/messagesauthority`, with the five original Z3 contracts and two sender interpolation vectors. Export `ToolClass`, `ModeAdmitted`, `DraftArgAllowed`, `DraftSizeOk`, `CorrelationOk` and `SenderStamp` in the one ratcheted Go file. Their names match the explicit AILANG identities case-insensitively under the ratchet. `TestMessagesLawDrift` uses `sketchtest.Load` from the actual sketch path and `sketchtest.Replay` with one named adapter per law. Require the exact set and 36 parsed rows with varied expectations, plus equality against every decoded row. Use the existing typed sketch argument accessors. Three tool classes remain read (list inboxes/list/read), draft (send), refuse (ack/unknown). Go handles decoded argument types and subprocess I/O. [Coding standards](../coding-standards.md) · [Decision packet pattern](../../host/coordinator/decisionpacket_drift_test.go) · [Shared parser](../../host/sketchtest/sketchtest.go) · [Ratchet identities](../../host/lawratchet/lawratchet.go#L195)
- **J5.** Correlation caps at **128 Unicode code points**, using pinned `std/string.length` and Go `utf8.RuneCountInString(c)`. Empty correlation is valid. Leading dash, ASCII space and comma are refused. Keep body/title limits in UTF-8 bytes with `len(body)` and `len(title)`. Add a 65-`é` literal (130 bytes, true) and a 129-`é` literal (false) to the sketch and replay them in Go. Validate the original Unicode request text after decoding and pin expansion. Preserve the bytes in the proposal.
- **J3 handoff.** `messagesRefusal` and its Go mirror land in **S2**. In the S2 edit of this sketch add these adjacent simultaneous-failure test rows (class,args,inbox,grant,budget,size) / expected first code:

  ~~~text
  (false,false,true,true,1,true)   -> 1
  (true,false,false,true,1,true)   -> 2
  (true,true,false,false,1,true)   -> 3
  (true,true,true,false,0,true)    -> 4
  (true,true,true,true,0,false)    -> 5
  ~~~

  `MR-ORDER` swaps `else if not argsOk then 2` and `else if not inboxOk then 3` in `design_docs/sketches/messagesauthority.ail`. `messagesRefusal_test_10` kills the AILANG body swap, sole killer in the trial. Its Go counterpart is killed by the S2 parsed row for the same pair. In scratch the extended Appendix A verified 12/12 and tested 99/99. The swapped copy still verified 12/12, then tested 98 PASS, 1 FAIL, 0 SKIP, rc 1.

## S1b · Authority cut

- Retain loadable `read` mode for each of the three read-class names, and admit `send_message` only in `draft`. `ParseConfig` applies `cfg.Transport == TransportAilangMessages && !ModeAdmitted(toolName, tool.Mode)` after generic mode validation, following gh-read. Return typed/sentinel `MessagesWriteRefused` with tool and mode. Invalid config is skipped by existing daemon discovery. `ack_message` and unknown names also refuse at the gateway if a caller constructs a config by hand.
- In high-collision `gateway.go` keep only a messages preflight call after lookup of the configured spec and before the missing-tool, scope and budget branches and a messages-draft validator immediately after `ResolveArgs`. Preflight sees either content tool first and returns `MessagesContentReadRefused` under broad or exact grants, with the budget and runner untouched. `list_inboxes` continues to run with `["messages","inboxes","--json"]`. Keep generic `matchingScopeLocked` and `ProjectedTools` behavior. Both old content tools can still be listed from valid read configs and refuse on invocation. Delete `ack_message` and `send_message` arms from `messagesArgv`, with a typed write refusal at the dispatcher default. Read/list assembly stays in the internal seam for S2. [Gateway order](../../host/connector/gateway.go#L212) · [Daemon config load](../../host/daemon/connectors.go#L60) · [MCP propagation](../../host/projection/mcp_connector.go#L72)
- Reuse the generic draft proposal and debit path. Validate the post-pin map’s keys with `DraftArgAllowed` and its provided values as strings. Require nonempty inbox and body and preserve `validateSafeToken`’s inbox dash/control check. Enforce `DraftSizeOk(len(body), len(title))` and `CorrelationOk(correlation)` before hashing/debit. Missing argument and unsafe inbox errors retain their prior diagnostic evidence, now typed. Stamp `args["from"] = SenderStamp(episode)` using the authenticated `EpisodeContext.EpisodeID` from daemon binding. Reject caller `from` even when empty, identical to the expected stamp or supplied through `pin_args`. Other forbidden fields include `github`, `type`, `repo`, `inputs_file` and `envelope_*`. The exact tool scope admits a successful draft, which consumes one budget and returns `DraftProposal` and `TruthClaimed` with zero runner calls. S1 returns the proposal in the connector response. Existing generic hashes cover it. Persistence, durable content digests/timestamps, claims and surfacing belong to S3–S5. [Draft contract](w-agent-messages-read-and-draft.md#26-drafts-host-stamped-persisted-surfaced-mark-sends) · [Episode binding](../../host/daemon/connectors.go#L160)
- **J2.** Keep `apps/world-assistant/ailang-messages.connector.json` byte-identical. It allowlists all three read tools and a separate grant is required. The shipped app manifest and 20 local preset files sampled have zero `Mcp.Call` grants. An assistant session that was explicitly granted access could previously list messages and read bodies, including marking read via the original argv. In S1b an affected operator gets inbox discovery and sees the typed refusal when either listed content tool is invoked. The morning digest drops its unread-message portion. Remove “Inspect unread ailang-messages inboxes” from the checked-in heartbeat template, preserving the rest. Replace the README’s write-mode invitation with discovery, the temporary refusal, S2 restoration and explicit `send_message: draft` plus `connector:ailang-messages:send_message` grant guidance. Describe the response proposal. `TestWorldAssistantMessagesConnectorConfigIsValid` passes unchanged, including its exact count and names/modes. `TestWorldAssistantScheduleTemplatesValidate` still validates the shipped schedule. [Assistant grants](../../apps/world-assistant/app.json#L13) · [Starter config](../../apps/world-assistant/ailang-messages.connector.json) · [Heartbeat](../../apps/world-assistant/heartbeat.schedule.json#L6)

## Test migration and mutations

Each gateway refusal asserts the typed refusal/class, nil success record, zero fake runner calls and unchanged applicable budget. When an exact scope is absent, compare the pre/post existing grant budget(s). Direct dispatcher refusal asserts class and zero fake calls without a gateway debit. For argument-only and config-only rows the boundary has no runner or budget. Check no budget spend even when a downstream refusal would also intercept the call. Positive discovery and draft controls check `TruthClaimed`, exact runner calls and one budget debit.
 Use `errors.Is` for `MessagesWriteRefused` (ack, unknown, disallowed mode or direct send), `MessagesContentReadRefused` (both content tools), `MessagesArgumentsRefused` (forbidden key, nonstring value, absent/empty required input or unsafe token) and `MessagesDraftSizeRefused` (body/title caps and invalid correlation). Use the existing `*PinMismatchError` and `ErrBudgetExhausted` for those paths. The expected no-grant draft control checks the existing scope refusal diagnostic. Distinguish budget exhaustion's already zero state from a newly spent call.


| Existing test | Preservation and deliberate changes |
|---|---|
| `TestAilangMessagesParseConfig` | S1b happy config goes from five tools to the exact four admitted definitions. Keep transport identity and exact named modes. M3 tests removed modes explicitly. |
| `TestAilangMessagesAllToolsAndArgValidation` | S1a corrects the read argv and prepares shared assertions. Its fixture preparation also shares unchanged-budget validation with `TestAilangMessagesPinArgsBudgetAndModeGating`. S1b keeps list defaults/named inbox/unread/upper/lower argv and old list/read malformed-input substring assertions via the pure builder. Keep discovery’s exact argv and move the external `TruthClaimed` assertion to that admitted call. The old ack and send/from dispatch successes become typed untouched-budget refusals under V16. Old malformed ack inputs get the earlier class refusal. Old missing inbox/body/dash draft cases keep their input and diagnostics in the draft refusal table. Keep title/body/inbox evidence in the positive draft control with the host stamp. |
| `TestAilangMessagesPinArgsBudgetAndModeGating` | Preserve one projected read, read-grant write refusal, typed pin mismatch with exact Want/Got, auto-fill, one invocation spent, and typed terminal exhaustion. Use discovery for the actionable read and verify its pin in effective args and the exact list-with-pin argv via the builder. Also assert broad read alone cannot admit a draft, with the exact grant as success control. |
| `TestAilangMessagesSecretRedaction` | S1b swaps its admitted tool from `list_messages` to `list_inboxes` and keeps secret exclusion and exact redaction markers for response and error. |
| `TestWorldAssistantMessagesConnectorConfigIsValid` and `TestWorldAssistantScheduleTemplatesValidate` | Kept, including three-tool positive control and template-schema checks. |

Mutate isolated candidates one expression at a time. “Sole” is the planned expectation within the selected suite. Record the observed failed test set after running the named killer and then the whole named selection. A compile error, missing test or sandbox refusal does not kill a behavioral mutant.

| Stage / ID | Exact hunk and mutation | Killer and assertion | Sole |
|---|---|---|---|
| S1a M1a/M1b | `host/connector/ailang_messages.go`, `[]string{"messages", "read", "--peek", "--json", id}` → remove `"--peek"` or move `id` before the flags | `TestReadMessageArgvPeeksFlagsFirst` exact pure slice. Existing runner read arm also catches it in S1a. | No in S1a, yes in S1b |
| S1a M23 | `host/connector/messages_law.go`, `return "world:" + episode` → `return episode` | `TestMessagesLawDrift`, parsed sender rows | Yes at S1a |
| S1a M23-Unicode | Same file, `utf8.RuneCountInString(c) <= 128` → `len(c) <= 128`, remove unused import only if required | `TestMessagesLawDrift`, 65-`é` positive row | Yes in S1a, no with S1b runtime vector |
| S1a M32-contract | `design_docs/sketches/messagesauthority.ail`, remove `&& not startsWith(c, "-")` from `correlationOk` body only | `ailang verify` / `verify_ail` reports `VIOLATION correlationOk`. `ailang test` also rejects `correlationOk_test_3`. | No |
| S1b M2a | `host/connector/ailang_messages.go`, `if !ModeAdmitted(tool, mode)` → `if tool != "ack_message" && !ModeAdmitted(tool, mode)` | `TestMessagesNeverAcks`, configured-bypass fixture returns write refusal before budget. Include valid, empty and flag-shaped ack IDs with exact scope. | Yes for bypass fixture |
| S1b M2b | Same file, restore `case "ack_message": cliArgs = []string{"messages", "ack", "msg-42"}` before builder default | `TestMessagesNeverAcks` direct fake transport with valid ID, class and zero calls | Yes for the direct valid-ID row |
| S1b M3 | `host/connector/config.go`, delete `if cfg.Transport == TransportAilangMessages && !ModeAdmitted(toolName, tool.Mode)` block | `TestMessagesConfigRefusesWriteModes`, typed error naming tool. Cases send/write, send/read, ack/read/draft/write, bogus/read and content tool/write/draft. | Yes |
| S1b M4a | `host/connector/ailang_messages.go`, `args["from"] = SenderStamp(episode)` → `args["from"] = "world:someone-else"` | `TestMessagesDraftStampsHostSender`, exact sender tied to two fixture IDs, request/record args and unchanged raw input | Yes |
| S1b M4b/M5 | `host/connector/messages_law.go`, append the disjunct `key == "from"` or individually append `key == "type"`, `key == "github"` or `key == "inputs_file"` to `DraftArgAllowed` | `TestMessagesDraftRefusesForbiddenKeys` typed refusal, no debit/calls. Parsed rows catch the widened mirrors. | No |
| S1b M5-extra | Same return, append the disjunct `key == "repo"` | `TestMessagesDraftRefusesForbiddenKeys` includes repo, envelope, argument type and effective-pin injection cases | Yes for repo |
| S1b M6 | `host/connector/messages_law.go`, `bodyBytes <= 16384` → `bodyBytes <= 16385` or `titleBytes <= 200` → `titleBytes <= 201` | `TestMessagesDraftSizeCaps` includes 1/16384 body, 0/200 title, 0/16385 body and 201 title, plus multibyte byte limits. `TestMessagesLawDrift` catches overflow changes. | No |
| S1b S1-SEND | `host/connector/ailang_messages.go`, restore the original `case "send_message":` arm ahead of `default: return nil, errMessagesWriteRefused` | `TestCallAilangMessagesNeverDispatchesSend` calls the transport directly with the fake and hostile flag-shaped title/body, then checks the granted gateway returns only a draft. The direct arm detects dispatcher reintroduction even when the gateway branch masks it. | Yes for valid direct send row |
| S1b M31 | `host/connector/ailang_messages.go`, remove either label from `case "list_messages", "read_message":` in `messagesCallRefusal` | `TestMessagesS1RefusesContentReads` tests both exact and broad grants with valid list inbox/read ID, before debit and runner. List-inboxes success proves the fake is wired. | Yes |
| S1b M32 | `host/connector/messages_law.go`, delete `!strings.HasPrefix(c, "-")` in `CorrelationOk` | `TestMessagesDraftSizeCaps` leading-dash row, pre-debit class and zero fake calls. `TestMessagesLawDrift` also catches it. | No |

## J6 · Scope of the guarantee

Static inventory at this base, read-only inventory of local configuration, and four confined-tool controls. No real messages command is needed to reproduce the measurements.

| Route | Observed |
|---|---|
| Built-in messages MCP | `host/projection/mcp.go:100–113` checks a session binding. `host/projection/mcp_connector.go:72–83` calls the connector. `host/daemon/connectors.go:92–123,160–166` binds exact `Mcp.Call` scopes and authenticated identity. Dispatch is `host/connector/gateway.go:300–301`. |
| `Ailang.Run` / Env / Net | `host/broker/handlers_ailang.go:431–438,718–744` uses the pinned tool. `host/broker/handlers_ailang_run.go:621–631` fixes top-level argv to `run --policy` and places inner argv after a second `--`. The se-tools entry has only policy-constrained program arguments (`packages/se-tools/transitions.json:427,512–529`). Zero direct messages verb. The argv framing and plumbing tests passed. |
| `Ailang.CLI` / se-tools | `packages/se-tools/se_tools/cli.ail:104–115` enumerates 20 ops, zero `messages`. `host/broker/handlers_ailang.go:370–387,420–427,456–464,701–705` rechecks policy-summary ops and fixes the entry to `policy-tool`. Audited-op and write-flag refusal controls passed. se-tools exec emits a profile command ID (`packages/se-tools/se_tools/exec.ail:323–342`). |
| `Workspace.Exec` / Long | `host/broker/handlers_exec.go:306–338` and `host/broker/exec_long.go:302–359` select and check a configured command. Native settings deny operator HOME/state reads and use an empty network allowlist (`host/broker/exec_settings.go:125–139`). The default profile inventory gives **12 profiles, 44 commands, zero direct `messages send`**, six AILANG prefixes all fixed at `check` or `test`. Source for directory resolution is `cmd/ailang-worldd/main.go:786–803` and `cmd/ailang-worldd/session_new.go:182–186`. Confined general-purpose worktree code execution does exist. `~/.ailang-world/presets/ple.json:7,17,37` binds a write/exec-capable preset to `~/.ailang-world-exec/profiles/ple.json:18–27`, which runs worktree Python. The World profile permits Go tests and exposes an AILANG tool path (`~/.ailang-world-exec/profiles/ailang-world.json:16–22,34–47`). Fixed profile argv is evidence against a direct configured send command. Indirect child execution and shared-store reachability were not tested. |
| Other MCP transports | Operator-selected stdio can launch its own configured command (`host/connector/config.go:119–126`, `host/connector/stdio.go:44–53`). Four local configs are messages, docparse, gh-read, world-inspect, with zero stdio/HTTP entries. External MCP servers and harness-native execution were outside the read-only inventory. |

S1b guarantees **through the built-in `ailang-messages` connector** that only inbox discovery can reach its runner, acknowledgments refuse, and `send_message` produces host-stamped drafts only. This scopes the design `7 wording to the measured boundary. Separately granted profile children and shared-store reachability are outside that guarantee.

## Census, coupling and CI

- `verify_ail.sh` base membership is **42 modules**, `REQUIRED_VERIFIED` **35 module keys / 286 named identities**. S1a adds the path to `LEG1_MODULES` and five identities (`toolClass, modeAdmitted, draftArgAllowed, draftSizeOk, correlationOk`) to the required set (**43, 36, 291**). `EXACT_TOTAL_VERIFIED` applies only to `world/*` and stays **16**. Keep **42** world named tests, **1195** se-tools tests over **22** modules and the world package **9/9** gate. The S8 kernel floor’s canonical module/projection, manifest/golden, runbook, and pristine marker stay byte-identical. The sketch’s inline sender and authority rows run in pinned controller `ail-test`. [Module list](../../scripts/verify_ail.sh#L177) · [Named identities](../../scripts/verify_ail.sh#L351) · [World-only tally](../../scripts/verify_ail.sh#L489)
- `semantic-laws.json` adds one explicit six-law binding with `go`, one mirrored source record, and one scope entry for the exact `messages_law.go` file. Base **26 bindings, 20 sources, 12 scope entries, 93 exemptions, 185 bound, 0 unbound, 0 Go-only** → **27, 21, 13, 93, 191, 0, 0**. `semantic-share` verifies actual paths and test/mirror names. `lawratchet` actively covers the exported mirrors by explicit identity.
- Census leg searches `len(` over tools, projected list and changed transport symbols in `host/connector`, `host/daemon` and `host/projection`. Positive control `host/connector/ailang_messages_test.go:60` (exact three) stays. The parsing fixture at `:33` moves 5→4, and the projected one-tool fixture at `:235` still expects one. Neighbor controls `host/connector/connector_test.go:237` (generic three), `host/daemon/surface_directory_test.go:151–155` (two per fixture), `host/projection/mcp_absence_test.go:113–122` (absence/exact-single) and downstream tests continue to run. No daemon or projection source change. `host/schedule/store_test.go:242–261` consumes the template, so both a named and whole-package leg cover it.

| CI job | Steps and paths S1 reaches |
|---|---|
| `ailang-verify` / ailang-code verify gate | “Verify all .ail modules” (`ci.yml:113–114`) runs `./scripts/verify_ail.sh` across the module and identity changes. The first compiler resolves the latest release on PATH (`:40–51`), and the package leg has its own rc.5 pin (`:77–108`). The contract exemption ratchet (`:28–33`) and kernel/PUB011 mutation controls (`:110–111`) still target the kernel/package. |
| `go-verify` | “go build + test gate” (`:304–310`), `VERIFY_GO_LEGS=plain ./scripts/verify_go.sh`, builds/tests the connector, drift, schedule and downstream consumers. It runs `host/verifygate` (which drives the AILANG script). “Semantic-share instrument suite”, “Law inventory matches the tree” and “Law ratchet” (`:398–408`) read the inventory or its checkers. |
| `go-race-verify` | “go -race gate” (`:547–553`), `VERIFY_GO_LEGS=race ./scripts/verify_go.sh`, rebuilds and tests the same packages under `-race`, including the drift and verifygate script readers. |
| `go-real-binary` | “Run the five real-binary packages” (`:576–588`) runs broker, daemon, projection, CLI and pins. It exercises downstream connector compilation, MCP/directory consumers, and source guards. It omits `host/connector`’s own tests. The “Assert real-binary tests executed” log census (`:590 onward`) keeps its existing names. |

Only `go-real-binary` exports `WORLD_TOOL_AILANG_BIN`. Use fakes so the new tests run in both ordinary Go lanes. The local base tests deliberately export all three rc.5 binary variables. Zero kernel `world/` changes, workflow edits, pin bumps, installed preset edits, `tools/launchd/*` work or publication. [CI workflow](../../.github/workflows/ci.yml)

## Run contract and controller commands

The executor is `codex:gpt-6.2-sol` for one 30-minute workspace-write run per checkpoint, with no Git writes. Start on the approved preceding tree. Run the fast fence, measure additions plus deletions including new files, then copy **every cumulative created or modified file** preserving relative path and mode to `.snap/<checkpoint>/`. Supply a deletion manifest if needed. The controller archives the snapshot, deletes `.snap/` before any census or whole-package leg, and checks measured increments ≤250 each and their sum ≤450. Census tests walk untracked copies. Obtain new-file counts via `git diff --no-index --numstat /dev/null <file>` and per-checkpoint own counts by comparing each file to the preceding checkpoint. After commit, measure using `git diff --numstat "$PREVIOUS" "$CHECKPOINT"` using that checkpoint’s actual parent. Print both sums. The controller builds one commit per checkpoint. Keep the cut and each test witness in the same commit, and report a measured partial result if the cap cannot be met.

~~~sh
S="$HOME/.ailang/state/world-iter504/plan-scratch"
R="$S/outside-s1.sh"
BASE=587c2936d921c84918a23f2df76f464cc86ba72d
TREE="$PWD"
: "${GOCACHE:?inherited GOCACHE required}"
export GOCACHE
# Controller pre-executor baseline of outside and pending legs, on clean BASE
"$R" "$BASE" "$TREE" base broker whole flake-net6 flake-commit
# S1a executor, before snapshot
"$R" "$BASE" "$TREE" current prompt ail-check ail-verify ail-test ail-ai-check named-s1a compile vet vet-linux fmt census-scan lawratchet semantic-share
# S1a controller
"$R" "$BASE" "$TREE" current connector race-connector verify_ail semantic-share semantic-report semantic-instrument lawratchet verifygate broker build
# S1b executor, before snapshot
"$R" "$BASE" "$TREE" current named-s1b schedule-template compile vet vet-linux fmt census-scan
# S1b controller
"$R" "$BASE" "$TREE" current connector schedule projection connector-consumers race-connector verify_ail semantic-share lawratchet verifygate broker build whole
~~~

Both stages repeat denied fast legs outside before approval. Apply each mutant only in a throwaway candidate derived from that checkpoint, with the same env, starting with the named Go test or parsed sketch assertion in the table and then the full stage selection to establish sole-killer status. Compare the clean candidate again after each mutation. Every touched Go package gets a whole-package leg. `go build ./...` cannot compile test sources. `compile` is `go test -v -run '^$' ./host/connector`. Native and `GOOS=linux` vet plus `gofmt -l` cover the same package.

Every Go test process gets `PATH=/opt/homebrew/bin:$PATH`, `AILANG_BIN`, `WORLD_PKG_AILANG_BIN`, `WORLD_TOOL_AILANG_BIN` all pinning `$HOME/.pinned-ailang/v1.0.0-rc.5/ailang`, distinct scratch `AILANG_STATE_DIR` and `AILANG_CACHE_DIR`, unset `GOFLAGS` and an explicitly exported inherited `GOCACHE`. The isolated state avoids observatory pollution in the contract quality gate. Use only fake `MessagesRunner` calls in tests, fixture daemons and temp state. Milestones neither restart the daemon nor write installed state. The land path is an **attended daemon restart/upgrade** through the Herdr workflow. Stage a verified binary, let the operator confirm in their pane, and verify the running digest. No se-tools descriptor moves, so no publication step.

Suggested commit subjects and bodies

- `test(connector): bind messages authority laws and pin read peek argv`. Mention the r2 sketch subset, 5 checked identities, Unicode correlation, exact argv and the staged enforcement.
- `fix(connector): restrict ailang-messages to discovery and drafts`. Mention that configured message content reads return `MessagesContentReadRefused` until S2, that the assistant heartbeat temporarily omits message content, and that inbox discovery continues. Describe write/ack config refusal, exact grant draft-only behavior and absent store dispatch.

## Measured baseline

All base readings use the clean tracked tree before source edits. PASS/SKIP count verbose Go status lines including subtests. Shell and static legs report status and their own evidence. `compile` deliberately selects no tests. The new names in `named-s1a` and `named-s1b` are absent on base. The existing names have a separate baseline and the runner requires each exact named PASS.

| Leg | Base rc | PASS / SKIP | Seconds | Evidence or finding |
|---|---:|---:|---:|---|
| `named-base` | 0 | 14 / 0 | 2 | Five existing tests plus nine argument subtests |
| `connector`, `race-connector` | 0 each | 107 / 0 each | 3, 15 | Whole touched Go package |
| `compile`, `vet`, `vet-linux`, `fmt` | 0 each | 0 / 0 each | 3, 2, 2, 1 | Empty fmt output, compilation fence selected zero tests |
| `build` | 0 | 0 / 0 | 34 | `go build ./...` |
| `census-scan` | 0 | 0 / 0 | <1 | Positive control found `len(cfg.Tools) != 3` |
| `verify_ail` | 0 | 9 package steps / 9 named no-generator skips | 146 | 42 modules, 16 verified kernel identities, 42 world and 1195 se-tools tests passed. Sketch legs: execargs 138, appmanifest 122, appregistry 42, operatoraction 180, approvallaw 220, policylaw 103. |
| `semantic-share`, `semantic-report` | 0 each | 0 / 0 each | 1, 2 | Inventory validates and prints 185 bound, 0 unbound, 0 Go-only |
| `semantic-instrument` | 0 | 14 / 0 | 16 | Script arms all passed |
| `lawratchet` | 0 | 6 / 0 | 7 | All six ratchet tests |
| `connector-consumers` | 0 | 7 / 0 | 5 | Exact downstream daemon/MCP plus five directory tests |
| `projection` | 0 | 159 / 0 | 23 | Whole downstream package |
| `schedule-template`, `schedule` | 0 each | 1 / 0, 8 / 0 | 2, 2 | Named template and whole reader package |
| `route-controls` | 0 | 4 / 0 | 7 | Exact argv framing, execution plumbing, CLI audited ops and write-flag refusal |
| `verifygate` | 0 | 169 / 1 | 449 | Linux-only `TestKernelRefusesExecOfWriterOpenFile` skipped on macOS. Initial 300s sampling bound expired at 18 PASS / 0 SKIP and no failures. |
| `broker` | 1 diagnostic | 848 / 10 | 237 | **PENDING-OUTSIDE**, `UNINFORMATIVE UNDER SANDBOX`: 63 diagnostic FAILs, first `NewAIHostServer … listen unix … bind: operation not permitted`, later denied `httptest`. Initial 300s sample timed out at 808/10. |
| `whole` | 1 diagnostic | 4832 / 23 | 839 | **PENDING-OUTSIDE**, `UNINFORMATIVE UNDER SANDBOX`: 74 diagnostic FAILs including `TestApproveDecideWriteMessageAndSignature` (`httptest … listen tcp6 [::1]:0: bind: operation not permitted`), daemon/broker/pinfetch/marketingcheck listener arms. |
| `flake-commit` | 0 retest | 5 / 0 | 5 | **Base finding** in combined exact-name arm first: `commit_budget_test.go:314` `error class = "Timeout", want "CommitUncertain"`. Combined rc 1, 6 PASS, 0 SKIP, 2 FAIL lines. Isolated `TestCommitInvocationReceiptIdentity` green. |
| `flake-exec` | 0 | 3 / 0 | 6 | `TestDaemonBindsExecLongAndShutsItDown` |
| `flake-worldd` | 0 | 1 / 0 | 47 | `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` |
| `flake-publish` | 0 | 1 / 0 | 19 | `TestAppsVerbSlowConfirmation` |
| `flake-net6` | 1 diagnostic | 0 / 0 | 32 | **PENDING-OUTSIDE**, `UNINFORMATIVE UNDER SANDBOX`: `TestExecProbeNet6ForeignDialIsRetriedNotRefused/raw-twice-proxy`, `exec_probe_net6_dial_test.go:188` listener and reverse leg `bind: operation not permitted` |
| `prompt` | 0 | 0 / 0 | 1 | rc.5 prompt read before scratch edits |

Other base findings within the denied package legs are recorded separately. `host/capsule` and `host/broker` `TestOrdinaryOverflowCarriesNoESRCH` reported “group leader … never became an unreaped zombie.” PTY tests `TestTransitionsReadsTheConfirmationFromThePtyWhenStdinIsDevNull` and `TestTheTwoShapesOfControllingTerminal` had empty transcripts. Exact lines and stacks are in `base-whole.log` and `base-broker-long.log` under scratch. Controller repeats whole/broker outside and records any persistent base red as unrelated to S1. Keep known flakes unmodified.

**PENDING — controller to measure:** the following clean-base commands before the executor. They select `go test -timeout 10m -v -count=1 ./host/broker`, `go test -timeout 12m -p 2 -v -count=1 ./...` and `go test -v -count=1 -run '^TestExecProbeNet6ForeignDialIsRetriedNotRefused$/^raw-twice-proxy$' ./host/broker`. Also repeat exact `flake-commit` due to the observed base flake.

~~~sh
"$R" "$BASE" "$TREE" base broker
"$R" "$BASE" "$TREE" base whole
"$R" "$BASE" "$TREE" base flake-net6
"$R" "$BASE" "$TREE" base flake-commit
~~~

Runner bounds derive from measured wall times with headroom. The long legs have 650s broker, 1680s whole, 990s verifygate and 420s AILANG gate. The broker and whole wall-time observations include early sandbox failures. `bounded.py` SHA-256 `63656c4d030d3cf61d80e2eef4e9c46f78ccfe2f61cbaf823354c79b19654d70`. `$S/outside-s1.sh` SHA-256 `03aba04b072f0d3e6a248adf064611859c24f8b47cbba9bc01b8b12f61b89d20`. Bash 3.2 syntax passed and empty invocation refused with its usage message.

### AILANG pin evidence

Base has no `sketches/messagesauthority.ail`. From `$S/<variant>/design_docs` each command ran as `$AILANG_BIN <verb> sketches/messagesauthority.ail` with isolated state/cache after `prompt`. These are scratch readings.

| Variant | `check` | `verify` | `test` | `ai-check` |
|---|---|---|---|---|
| `appendix` (r2, path corrected only) | rc 0 | rc 0, 12/12, 1 no-contract | rc 0, 92/92, 0 skipped | rc 0, verified 12/12, 0 errors/counterexamples |
| `s1` (56 lines, 6 laws) | rc 0 | rc 0, 5/5, 1 no-contract | rc 0, 41/41, 0 skipped (36 inline + 5 property) | rc 0, verified 5/5, 0 errors/counterexamples |
| `ordered` (extended r2 trial) | rc 0 | rc 0, 12/12, 1 no-contract | rc 0, 99/99, 0 skipped | rc 0, verified 12/12, 0 errors/counterexamples |
| `swap` (J3) | n/a | rc 0, 12/12 | rc 1, 98 pass, 1 fail, 0 skipped, `messagesRefusal_test_10` | n/a |
| `s1-leading` (M32) | n/a | rc 1, 4 verified, 1 `VIOLATION correlationOk`, 1 no-contract | n/a | n/a |

The original Appendix A’s unmodified bytes match its recorded SHA-256. S1 trial SHA-256 `1fb471e1cdba9d92876cabdb65a9ff6b020475c78073d4ac636945bc0742d735`. Review the pinned prompt and run `check`, `verify`, `test` and `ai-check` on final bytes. Inspect detected module path, names and counts. Keep AILANG scratch out of the swept tree.

### Premises refined on this base

- Connector JSON declares names/modes. Actual grants come from the binding at `host/daemon/connectors.go:92–100`. The app manifest at `apps/world-assistant/app.json:13–39` and the 20 sampled local presets carry zero `Mcp.Call` grants.
- Appendix A says “bytes”, while the pinned implementation permits the measured 130-byte, 65-code-point value. S1 adopts code points for correlation. The estimated 40 sketch lines in `9 become 56 in the verified S1 subset.
- The older pin in `CLAUDE.md:25` and `scripts/verify_go.sh:12` is stale prose. The workflow’s executed pins and the mission use rc.5. The AILANG job’s compiler for the initial sweep tracks a release on PATH, while its package gate uses rc.5. Local validation used rc.5 throughout.
- The current list clamp is 1/100 at `host/connector/ailang_messages.go:48`. The future 1/50 with default 20 belongs to S2. `read_message` positional ordering is unsafe at base (`host/connector/ailang_messages.go:69`, design V13–V14), so S1a fixes the flags before the S1b content refusal.
- The direct route audit supports a connector-level guarantee. Separate confined profile code execution is present as described in J6. Shared-store reachability from other routes is outside the measured scope.

## S2 outline · next fire

Estimate **~250 changed lines** from r2 before sizing the paired-failure rows and assistant restoration. Add named inbox read/draft scopes and `scopeForCall`, lift the temporary content refusals, narrow legacy `read` to inbox discovery, bind and check each returned row, classify not-found/ambiguous consistently and implement allowlisted untrusted output/caps and pinned absolute runner binary. Restore the heartbeat’s inbox-content task and update the README once a named grant actually makes those calls work. S1 leaves the flags-first argv seam, mode/draft checks, fixture tests, and six laws bound to the exact manifests. S2 adds its inbox rules and `messagesRefusal` with the five order rows above. [Design `9](w-agent-messages-read-and-draft.md#9-slices)

## Controller amendments (iteration 504, from the judge)

The independent judge (Agent `sonnet`, round 1) scored this plan **PASS 81**, 0 blocking. It re-measured the S1 trial sketch on rc.5 (`check` clean, `verify` 5 verified + 1 without contracts, `test` 41/41), the J3 swap mutant (`verify` 12 verified, `test` 98 passed / 1 failed), the 14 `--- PASS` connector baseline, the J6 citations and the CI matrix (`ci.yml:583`, `:114`, `:400–408`). Its findings become binding amendments. Where an amendment and the text above disagree, the amendment wins.

- **E1 (S1b is split, the cap is re-baselined).** S1b's 122-line test allotment covers seven new tests plus the rewrite of the 136-line `TestAilangMessagesAllToolsAndArgValidation`; the judge expects 300–400 lines. S1b becomes two checkpoints, each ≤250 own changed lines and each green with its own witnesses in the same commit:
  - **S1b1 · admission cut:** the content-read refusal preflight, the `ack_message` refusal, the dispatcher deletion for `send_message`, the config-load `ModeAdmitted` guard, the typed errors they return, and `TestMessagesNeverAcks`, `TestMessagesConfigRefusesWriteModes`, `TestMessagesS1RefusesContentReads`, `TestCallAilangMessagesNeverDispatchesSend`, plus the existing-test migration those cuts force.
  - **S1b2 · draft validation:** `DraftArgAllowed`, `DraftSizeOk`, `CorrelationOk`, the `SenderStamp` stamp, `TestMessagesDraftStampsHostSender`, `TestMessagesDraftRefusesForbiddenKeys`, `TestMessagesDraftSizeCaps`, and the README and `heartbeat.schedule.json` edits (J2).
  - Sprint cap is **700** own changed lines (S1a ≤250, S1b1 ≤250, S1b2 ≤250, sum ≤700). Print each checkpoint's increment and the running total. If any checkpoint measures over 250, the executor stops at that checkpoint and reports measured numbers; it never trims an assertion to fit.
- **E2 (typed errors have a home).** `MessagesWriteRefused`, `MessagesContentReadRefused`, `MessagesArgumentsRefused` and `MessagesDraftSizeRefused` live in `host/connector/ailang_messages.go` and are charted against that file's S1b1/S1b2 budget. Tests stay table-driven, with one shared helper asserting zero runner calls and an unchanged budget.
- **E3 (no claimed gate that does not exist).** `verify_ail.sh` has per-sketch named-test legs (2c–2h) and none is planned for `messagesauthority.ail`. S1a either adds a `Leg 2i` that runs the sketch's inline tests with an exact pass-count assertion, or the plan's wording is read as: the inline rows are gated only through the Go drift replay (`TestMessagesLawDrift`) and the controller's `ail-test` leg, not by CI's `ailang-verify` job. The executor chooses and the controller records which.
- **E4 (correlation edge).** Add one invalid-UTF-8 or combining-character row to `correlationOk` and its Go mirror, so the code-point definition (J5) is pinned at an edge where bytes, runes and grapheme counts disagree; or state in the sketch comment that behaviour on invalid UTF-8 is unspecified and that the Go mirror counts `utf8.RuneCountInString`.
- **E5 (sole-killer claims are observed).** Every mutant runs in a throwaway copy; the report records the full failing-test set per mutant, and each sole-killer claim is reported as observed, not as this plan's expectation.
- **E6 (base legs).** The PENDING-OUTSIDE base legs (`broker`, `whole`, `flake-net6`, `flake-commit`) are run by the controller outside the sandbox on base `587c2936` before the first executor run; their readings are recorded in the iteration-504 log.

## S1a result and controller amendments (iteration 505, from the S1a judge)

**S1a landed as `b9ef8071` plus a controller census fix** (executor `codex:gpt-6.2-sol`, 119,041 tok). The executor's commit is 241 own changed lines (+220/−21). The controller's fix adds 15 (+8/−7), so S1a is **256 own changed lines against the 250 cap** (see E9), and the running total is **256 of 700**. E3 was taken as **Leg 2i** (`verify_ail.sh`, exact 37-name set). E4 was taken as a row: 65 `q`+U+0301 is 130 code points, 195 bytes and 65 graphemes, and it is expected `false`, so the row pins code-point counting where all three measures disagree. The sketch now has 37 inline rows and `ailang test` reports 42/42 (37 inline + 5 property). The independent judge (Agent `sonnet`) scored **PASS 90**, 0 blocking. Its two surviving mutants were reproduced by the controller and become binding amendments:

- **E7 (pin the dispatcher default).** The S1a `default:` arm's `unsupported ailang-messages tool %q` text is not asserted anywhere: a one-word change left `./host/connector` green. S1b1 replaces that arm with a typed write refusal, so `TestMessagesNeverAcks` (or the S1b1 unknown-name row) must assert `errors.Is(err, MessagesWriteRefused)` **and** the tool name in the message for an unknown tool through the direct transport, with zero fake-runner calls.
- **E9 (census pins the plan missed; S1a is 6 over its cap).** The controller's out-of-sandbox `whole` leg went red in `host/verifygate` only: 24 `--- FAIL` lines, all `isolated copy landed 45 files / 43 .ail files, want 44 / 42`. `host/verifygate/module_manifest_gate_test.go` pins the swept module set in five places: the isolated-copy count, `pristineMarker` (`… across 42 module(s)`), the pristine digest file count, the `ai-check` line count, and the literal `LEG1_MODULES=(…)` block that `TestModuleManifestEmptyAllowlistFailsLoudly` uses as its mutation anchor. Adding the 43rd module moves all five; the controller's first fix moved only four, and the re-run caught the anchor (`copied-script mutation anchor count=0, want 1`). The plan's census section said the pristine marker "stays byte-identical", and that is false. The same bump has a precedent: #913 moved the counts 43/41 → 44/42 when `narrow.ail` landed. The controller applied it (+8/−7), which takes S1a to 256 lines. That is 6 over the 250 cap, and the overage is census, not scope. The sprint cap stays **700**, so S1b1 + S1b2 together get **≤444**, each still ≤250. Any future checkpoint that adds or removes an `.ail` module must move these five pins in the same commit and run the `verifygate` leg before snapshot.
- **E8 (law set, not only tested laws).** `sketchtest.Replay` pins the law set only for laws that carry `tests` rows: appending an exported law with no rows to `messagesauthority.ail` left `TestMessagesLawDrift` and `semantic_share.sh --check` both green. This is a property of the shared sketch pattern, not of S1a. S2, which adds `messagesRefusal`, must also assert that the sketch's exported-function set equals the binding's `laws` list in `design_docs/semantic-laws.json`, or record the gap as unmeasured in its report.

## S1b1 result and controller amendments (iteration 506, from the S1b1 judge)

**S1b1 landed as `0db768f7`** (executor `codex:gpt-6.2-sol`, 111,491 tok). It is **346 own changed lines (+198/−148)** against the 250 cap: `ailang_messages.go` +19/−44, `ailang_messages_test.go` +170/−104, `config.go` +3/−0, `gateway.go` +6/−0. Production code is +28/−44, and all of the overage is in the test file. The executor stopped at the checkpoint and reported PARTIAL with measured numbers, as E1 requires. It trimmed nothing. The running total is **602**. The independent judge (Agent `sonnet`) scored **PASS 84**, 0 blocking. It reproduced all seven S1b1 mutants plus two extras (an untyped default and a disabled gateway preflight): M2a was killed by three tests, and M2b, M3, S1-SEND, M31-list, M31-read and E7 each had a sole killer. The controller reproduced M3 first-party (sole killer `TestMessagesConfigRefusesWriteModes`, restore byte-identical). Its findings become binding amendments:

- **E10 (the sprint cap is re-baselined from 700 to 900).** The judge ruled the overage is not scope creep. It is the forced migration of the four existing connector tests that E1 assigned to S1b1, and none of it belongs to S1b2. Moving any of it would leave the S1b1 commit red or unwitnessed, and E1 forbids trimming. Holding the 700 cap would leave S1b2 98 lines for two validators, four tests, the stamp and the J2 edits, so S1b2 would have to drop assertions. The sprint cap becomes **900**, and S1b2 gets **≤298** (900 − 602). If S1b2 measures over 298, the executor stops and reports, as before. Precedent: row 291 D1c re-baselined its cap at iteration 501 (E10 of that sprint).
- **E11 (S1b2 carries three hand-offs from S1b1).**
  - (a) The base test's `send_message` missing-inbox, missing-body and leading-dash-inbox diagnostics were deleted in S1b1 and are owed to S1b2's draft refusal table, typed `MessagesArgumentsRefused`, with their original inputs.
  - (b) The base test's `send_message` title, `from` and body argv evidence is gone. S1b2's positive draft control must carry title, body and inbox in the proposal's effective arguments, together with the host stamp.
  - (c) The gateway preflight runs before the allowlist check, so an ailang-messages tool absent from the config (for example `bogus`) now returns `MessagesWriteRefused` instead of "not allowlisted". This follows the plan's placement, but no test pins it. S1b2 adds one gateway row for an unlisted tool on this transport, asserting the typed refusal, zero runner calls and an unchanged budget.
- **E12 (S2 restores the end-to-end read argv).** `TestAilangMessagesAllToolsAndArgValidation` now checks `list_messages` and `read_message` argv through the pure `messagesArgv` builder, because the gateway refuses both until S2. When S2 lifts the content refusal, it restores a gateway-plus-runner argv assertion for both tools. It also adds a one-line comment at `callAilangMessages` saying that the direct transport's list and read arms are the internal S2 seam: the guarantee is enforced at `ParseConfig` and `Gateway.Call`, and no production caller bypasses the gateway (judge finding 2).

## S1b2 result and controller amendments (iteration 507, from the S1b2 judges)

**S1b2 landed as `e3810418` + `6899ca82`** (executor `codex:gpt-6.2-sol`, 88,768 tok, then a 9-line controller fix). It is **214 own changed lines (+205/−9)** against the 298 cap: `ailang_messages.go` +50/−0, `ailang_messages_test.go` +143/−7, `gateway.go` +5/−0, `apps/world-assistant/README.md` +6/−1, `heartbeat.schedule.json` +1/−1. The running sprint total is **816 of 900**, so S1 closes 84 under the E10 cap. `ailang-messages.connector.json`, `messages_law.go` and the sketch are byte-identical to base.

- **What shipped.** `validateMessagesDraft` runs in `Gateway.Call` immediately after `ResolveArgs` and before the request hash and the budget debit, for ailang-messages tools in `draft` mode. It refuses any key outside `DraftArgAllowed` (so `from` is refused whether empty, equal to the stamp or pinned), any non-string value, a missing or blank inbox or message, an unsafe inbox, a padded inbox and a title with control characters, all as `MessagesArgumentsRefused`. It refuses `DraftSizeOk` and `CorrelationOk` failures as `MessagesDraftSizeRefused`. Only then does it stamp `from = SenderStamp(episode)` into the effective arguments. The caller's map is untouched, because `ResolveArgs` copies it.
- **E11 discharged.** (a) `TestMessagesDraftRefusesForbiddenKeys` rows `missing_inbox`, `missing_message` and `dash-leading_inbox` keep the original inputs and diagnostics, typed. (b) `TestMessagesDraftStampsHostSender` carries inbox, title, message and the host stamp for two episodes, and checks the request hash, the unchanged caller input, one debit and zero runner calls. (c) `TestMessagesNeverAcks/unlisted_bogus_tool` pins the typed refusal for an unlisted tool.
- **Judges (Agent `sonnet`).** Round 1 on `e3810418`: **PASS 90**, 0 blocking. It reproduced all ten executor mutants and seven of its own, and removing only the gateway hook turned all three new tests red. Its finding 1 was that a whitespace-only message became a draft, where the deleted send arm trimmed and refused it. The controller reproduced that and found the sharper case: an inbox of `" -x"` passed the dash guard, because the old arm trimmed before checking. `6899ca82` refuses blank inbox and message as missing and refuses a padded inbox outright. Three rows pin it, and each branch has a sole killer. Round 2 on `6899ca82`: **PASS 93**, 0 blocking, finding 1 CLOSED. It probed Unicode spaces, padded titles and correlations, and interior spaces, and found no new defect.
- **E13 (non-blocking, carried).** (a) The key walk is in map order, so when several keys are bad the diagnostic is nondeterministic. S2 sorts the keys when it touches the validator. (b) An explicitly empty `message` wraps both `MessagesArgumentsRefused` and `MessagesDraftSizeRefused`. Both judges accepted it, and `body_0_bytes` pins it. (c) An empty authenticated episode ID stamps `world:`. The gateway takes the ID from the daemon's session binding, so the refusal for an unbound draft belongs with persistence in S3.
