# Episode review link for confined agents

- Status: PLANNED, iteration 598, one sprint.
- Item: charter 308(d), issue #905 (2026-12-08), clause 5.
- Estimated: M1 172 changed lines, M2 99 changed lines, including tests and usage docs.
- Measurement base: `6cec97de` (origin/dev), 2026-12-22, clean designer worktree [V1].

## Problem as measured

The operator needs an episode-specific URL at the end of the agent's final message. The session endpoint and generated context expose the bare Surface today [C3, V2, V3].
Slice 2 of #905 landed. The episode card offers Finish & review PR…, and the review view offers Finish and Passkey signing [C1, V4]. Slice 3 landed. Herdr `f` runs `episode finish <ep>` [C2, V5].
The existing address is `/surface#review/<encoded episode>`. Boot opens it even without a matching node [C4, V6].
The live configured origin answers 200 [C5]. The panel still prints and opens the bare Surface [C6, V7]. Only slice 1 and the panel link need delivery.
An unfollowed repository's episode-live read returned 404 [C7]. The review view shows Loading review evidence, then Episode not found, Return to surface and Try episode report. It has no Finish button in that state [V6]. A stable link does not guarantee evidence coverage.

## M1 — Publish and deliver the agent's own review link

Add one Go URL builder, `daemon.EpisodeReviewURL(origins, addr, episode)`, beside SessionSelf. Use the first configured origin in order, otherwise the request's loopback HTTP address. Join with `/surface#review/` and an escaped episode segment. Use `url.QueryEscape` with `+` replaced by `%20` for fragment-segment escaping. The browser decodes percent escapes, including legacy colon and space IDs [V6, V8]. Normal workspace IDs are lower-case alphanumeric and hyphens [V8].
Derive the request fallback from `http.LocalAddrContextKey` (the loopback listener), or `http://r.Host` when that context is absent in an in-process request [V9]. Use explicit loopback Hosts in route tests. Ignore forwarded headers. The helper also accepts a normalized CLI address for compatibility fallback. No lookup of passkey origins or Surface nodes.
Add `Review string` (`json:"review,omitempty"`) at the end of SessionSelf. Populate it after resolving the authenticated episode, including sessions with zero calls. Preserve existing `addr`, `surface` and other field values. The session's own episode is the sole episode input [V2].
`--surface-origin` already supplies this setting. Both serve and service install validate and preserve its order, and install puts the flags in the recorded plist [V10]. No new flag, config file or service.json field is needed. Direction A assumes a public origin and loopback request Host. The grammar also accepts localhost, and legacy `addr` uses the request Host directly [V2, V9]. A first configured localhost origin is therefore possible and will be honored as ordered. The new fallback uses the actual loopback listener.
`whoami` displays `review: <URL>` after the surface line. JSON carries the same value. With an old daemon's missing/empty field, the new CLI can fill it via the builder using its `--addr`. Extend help by one output description.
Keep the existing call-log line in `world-context`. Append `Review: <URL>` and the instruction `When your work is ready for review, end your final message with this link so the operator can finish it there.` Use `.review` if nonempty, else `${addr%/}/surface#review/` plus jq `@uri` of `.episode`. Handle missing, null and empty equally. A successful response from an old CLI must work. Preserve the one-line failure response and statusline cache [V3, V11].
All four generated hosts use that script. Claude runs its SessionStart hook, Codex injects developer_instructions, pi appends the system prompt and agy injects a SessionStart system message [V12]. Keep generated static `codex/AGENTS.md` and `agy-plugin/rules/AGENTS.md` byte-identical. They are built before the episode is known.
There is a second context path beyond the direction. `episode launch` and operator launch use `launchContext` in Go, also mirrored by the Python trial renderer [V13, V14]. Add the same two lines there when an episode exists, preferring the supplied review value and using the same fallback with each language's URI codec. Preserve the absence/error vectors with no episode. Headless agy uses episode-specific staged rules, so it gets the link too [V13]. Keep prompt, tool map and confinement text as-is. Interactive launch may already receive both context paths. Avoid changing that wiring.

### Files touched (estimated changed lines, production / test)

| Path | Prod / test |
|---|---:|
| `host/daemon/session_self.go`, `host/daemon/session_self_test.go` | 22 / 34 |
| `cmd/ailang-worldd/whoami.go`, `cmd/ailang-worldd/whoami_test.go` | 10 / 16 |
| `cmd/ailang-worldd/hosts_awareness.go`, `cmd/ailang-worldd/hosts_awareness_test.go` | 6 / 25 |
| `cmd/ailang-worldd/episode_launch_text.go`, `scripts/trial/trial.py` | 16 / 0 |
| `scripts/trial/testdata/launch_vectors.json`, `scripts/trial/test_trial.py` | 0 / 17 |
| `docs/QUICKSTART.md`, `website/docs/reference/cli.md`, `website/docs/reference/http-api.md`, `website/docs/guides/agents-through-world.md` | 26 / 0 |

M1 total 80 production/docs + 92 test/fixture lines = 172.

## M2 — Use the same episode link in the Herdr panel

The panel already calls `episode report <ep> --json` once per confined row [V7]. Using only loopback would strand a remote operator. Add additive `review` to the end of the existing EpisodeReport wire struct (omitempty). Set it using the M1 builder on successful GET and the equivalent Surface verb JSON path. Both project the report, and the CLI returns the HTTP bytes [V15]. Leave the internal journal report and text output unchanged. Maintain CLI/bar JSON parity and keep the v1 schema.
No additional RPC per frame. Capture the selected row's URL while rendering the rows. Reset the URL to bare Surface at the start of every frame. For each confined row, default its review URL to normalized `WORLD_ADDR` plus `/surface#review/` and jq `@uri` of the episode. Override with a nonempty report `review` only on successful report retrieval. Use the selected row's value for both the `surface:` detail and every branch of `open_url` (including --keys/remote no opener). Keep bare Surface for plain/fallback/no selection; never reuse the previous confined row's URL. Change the obsolete comment and key help [V7].
The report route returns 404 for episodes with no committed calls, and other report errors remain possible [V15]. Fall back to the loopback review URL in these cases, including older daemon reports. This preserves a usable local link without reading credentials or service configuration from the panel. The remote operator can use the origin already shown by the agent when available. `f` remains the direct attended CLI finish.

| Path | Prod / test |
|---|---:|
| `host/daemon/episode_report.go`, `host/daemon/episode_report_test.go` | 4 / 16 |
| `host/daemon/surface_verb.go`, `host/daemon/surface_verb_outcomes_test.go` | 2 / 4 |
| `host/surfacepage/testdata/verb-route.golden.json` | 0 / 2 |
| `integrations/herdr/ailang-world/bin/world-panel`, `integrations/herdr/ailang-world/test/run.sh` | 26 / 33 |
| `integrations/herdr/ailang-world/README.md`, `website/docs/reference/http-api.md`, `website/docs/guides/agents-through-world.md` | 12 / 0 |

M2 total 44 production/docs + 55 test/fixture lines = 99.

## Coupling inventory

- `TestWhoami` uses inline JSON/text fixtures, including old responses. Add public URL assertions to JSON and text, plus the old-daemon fallback. No separate whoami golden file was found in the tracked whoami file list [V11, V16]. Document `review` in both website output examples and session/self JSON.
- `TestWorldContextAndStatusline` pins context substrings and failure bytes. Add exact success lines, old/missing/null/empty cases and escaped ID. `TestHostsAwarenessOfflineBoundary` pins all four wiring paths. `TestHostAwarenessHooks`, `TestHostsAwarenessCallsTheInitBinary` and `TestHostsInitWritesEveryFile` remain controls. `hosts.json` digests derive from generated bytes, so regenerate the context digest through hosts init. File count and static rule bytes stay fixed [V11, V12, V17].
- `TestLaunchSharedVectors` and Python `test_launch_shared_vectors` compare full context bytes. Update four episode-bearing `expected` strings and the developer_instructions context/value pair in `scripts/trial/testdata/launch_vectors.json`. Derive each line from its fixture's review or fallback addr + episode. Add a configured-origin vector. Re-encode its developer instruction using the existing JSON encoder. No-episode vector, prompt vectors and floor argv goldens (empty context) keep their bytes. `test_world_context_text_matches_hosts_init` checks the existing tool-map/boundary constants. Trial context SHA derives from rendered bytes [V13, V14, V22].
- Report REST comparison `TestEpisodeReportRESTRoute` must first assert the exact projected URL, then compare the old report fields to its builder. `TestVerbRouteReportIsTheCLIs` checks CLI/bar parity. Regenerate `verb-route.golden.json` with `WORLD_UPDATE_VERB_GOLDEN=1` and `TestSurfaceVerbOutcomes`. The one report JSON answer gains `review` from the rig's `127.0.0.1:7644` and `w1`. Replay `TestSurfaceAppVerbs`, the pin harness and `TestOperatorOtherVerbParity` [V15, V18]. No route or verb census changes.
- Panel cases 20/21 pin the `surface:` line, footer and `o` output. Update the fake report and expectations from each fixture's selected episode. Preserve the successful `f` assertion. Test both configured and fallback origins [V5, V7].
- Quickstart maintains service `whoami --json` under `TestQuickstartServiceSectionMatchesTheCLIHelp`. Agent section gains the review text and runnable `whoami` example using its existing session construction. Run it verbatim in a scratch rig. Keep the existing service and section 19/20 verb sequences and tests (`TestQuickstartSection19MatchesTheBar`, `TestQuickstartSection20MatchesTheFinishFlag`). Website HTTP JSON, CLI help/output, guide context bytes and Herdr README must match the new examples [V19, V22].

## Acceptance criteria (S6)

| Criterion | Named mutant | Test and failing assertion |
|---|---|---|
| Configured origin wins, first of two; loopback if none; own episode including zero calls; escaped segment; link carries no authority | `first-origin-lost`, `last-origin`, `bare-surface`, `raw-fragment`, `token-query`, `approval-href`, `no-calls-no-link` | `TestSessionSelf` table and new `TestEpisodeReviewURL`: literal expected URLs, old fields equal and no credential/hash in body. Existing 401 arms must still refuse. |
| CLI exposes review in both formats including old daemon | `json-drop-review`, `text-drop-review`, `old-self-empty` | `TestWhoami` exact review value in JSON and line in text. |
| Agent gets final-message instruction and public URL, legacy fallback works | `ignore-review`, `jq-null`, `no-final-instruction` | `TestWorldContextAndStatusline`: exact two success lines and no null/credential, one-line failure and cache unchanged. |
| Every launcher receives context | `skip-codex-context`, `skip-pi-context`, `skip-agy-context`, `skip-claude-context` | `TestHostsAwarenessOfflineBoundary`: each generated recipient references the context script; `TestHostAwarenessHooks` pins Claude's actual command. |
| Direct and trial launches have the same review lines | `headless-bare-link`, `trial-bare-link`, `missing-episode-link` | `TestLaunchSharedVectors` and `test_launch_shared_vectors`: independent expected bytes including null session. |
| Report is additive and browser bar matches CLI | `report-omits-review`, `bar-omits-review` | `TestEpisodeReportRESTRoute` exact review, `TestVerbRouteReportIsTheCLIs` JSON byte equality with configured origin, `TestSurfaceVerbOutcomes` golden. |
| Panel displays/opens the selected URL, including older reports or report errors | `always-loopback`, `stale-row`, `open-bare`, `null-report`, `extra-report` | `test/run.sh` 20/21: literal public/fallback URL, j then o for second row, plain row o returns bare, exact report-call count per frame. Keep `f` command and credential absence assertions. |

Run the named mutants individually, restore the changed hunk and rerun green. Record assertion and exit per mutant. An attended browser smoke checks the existing Finish and Passkey sequence and the missing-node view. Opening the link is a navigation GET with a fragment. It carries no token and grants or approves nothing. No new effect, grant, capability, route, authority or approval path. No new kernel law.

## Why is this not a package? Where is its .ail law?

This is host transport addressing and a display projection of authenticated episode identity. The URL codec and configured address selection are transport formatting, with no semantic key, eligibility or transition decision. S1/S3 require no new `.ail` contract here. Preserve the already-existing approval origin grammar and guards [V9, V10]. The literal URL and decoded fragment fixtures verify the codec. No package publish, kernel or verification-floor change.

## Conflict Surface

Controller reports open #1150, #1027, #1028. Local diffs of the recorded PR heads confirm #1150's app.js + assistant_workbench_test.go and #1027's mission/roadmap docs. #1028 concerns website claims/self-heal [V20]. Avoid app.js and its tests, and charter edits. The controller read #1028's live file list on 2026-12-22: `design_docs/verification/world-self-heal-ab-2026-12-16/`, `website/docusaurus.config.js`, `website/scripts/fetch-media.sh`, `website/src/data/claims.js` and `website/src/pages/`. None is touched here. The main checkout's unrelated edits in `cmd/ailang-worldd/app.go`, `host/daemon/daemon.go`, `host/surfacepage/app.go` are controller-reported. Keep all three out of this sprint. Changes are in the listed files only.

## Rollout, alternatives and deferrals

Executor runs focused single tests with both AILANG binary env vars at v1.0.0 and mission Go cache, then the normal pinned AILANG and Go CI gates. No attended state changes during implementation.
After CI, operator reviews the verified candidate in the Herdr World workspace and types `y` for `ailang-worldd service upgrade --binary <candidate>`. Observe outcome, compare `service status --json` running digest and visit the public Surface. Existing service upgrade invokes the installed binary's `hosts init --out-dir <hosts> --addr <addr> --replace` on successful upgrade if the hosts dir exists; if absent or refresh warns, operator uses `hosts init --replace` [V17]. Restart confined host sessions as needed to pick up their launch-time context. The Herdr plugin is linked from the checkout [V7]; reopen the updated panel. Test `whoami` in an approved test session and both URL surfaces, then use an existing passkey ceremony for a real finish only with operator approval.
Rejected alternatives: a new public URL config duplicates `--surface-origin`; per-panel whoami requires session credentials and breaks for expired/ended rows; adding a fresh endpoint duplicates the report. Duplicating the JS address in static rules cannot name the active episode.
Deferred: review evidence for unfollowed repos (reopen if valid links frequently end in Episode not found); finish from a missing-node review would require a separate authority/evidence design. No-report remote URL discovery (reopen if remote users regularly need review before a report succeeds); remote GUI/browser handoff beyond printing the link (reopen if copying the public URL is insufficient). No changes to existing Finish UI, passkey flow or `f`.

## Verification Log (2026-12-22)

| ID | Command / source | Observation |
|---|---|---|
| C1 controller | Controller measurement, 2026-12-22 | Slice 2 landed, rows 243 S5/S6/V4 S9, `f45da2a9`, 295 M1/M2, #863. Episode card and review actions exist. |
| C2 controller | Controller measurement | Slice 3 landed `7f726d1e`, Herdr f + row 21 test. |
| C3 controller | Controller measurement | Bare surface only in world-context and session self; no surface_url/SurfaceURL matches. |
| C4 controller | Controller measurement | Existing hash address opens before/after model node exists. |
| C5 controller | Controller live check | Configured `https://<host>.ts.net:<port>`; GET /surface 200. |
| C6 controller | Controller measurement | Panel comment, surface line and o use bare URL. |
| C7 controller | Controller live check | Unfollowed repo episode GET /surface/episode-live.json?episode=<ep> 404. |
| V1 | `git rev-parse --short HEAD`, `git status --short`, `rg -n '308\|905' design_docs/world-mission.md` (regex alternation) | `6cec97de`, empty worktree status before doc, charter :6643 names 308(d). |
| V2 | `nl -ba host/daemon/session_self.go`; `git grep -nE 'surface_url\|SurfaceURL\|reviewHashURL' -- host cmd integrations` (alternation) | Self :28–39, :46–72, :97. Search returns app.js:2785 and other reviewHashURL controls only, no surface_url/SurfaceURL. |
| V3 | `nl -ba cmd/ailang-worldd/whoami.go`; `nl -ba cmd/ailang-worldd/hosts_awareness.go` | CLI :18, :57–95 decode/encode and surface line; awareness :92–113 bare URL, :129–143 cache whitelist. |
| V4 | `nl -ba host/surfacepage/app/app.js` (ranges 2277–2311, 2986–3065); `git show -s --format='%h %s' f45da2a9 7f726d1e` | :2298 Finish, :3045–50 Passkey/Finish; f45da2a9 signed no-terminal local finish, 7f726d1e Herdr finish. |
| V5 | `nl -ba integrations/herdr/ailang-world/test/run.sh` (778–852); `nl -ba integrations/herdr/ailang-world/bin/world-panel` | Panel :245–265, :302 f; run.sh :847–849 asserts episode finish ep20 and output. |
| V6 | `nl -ba host/surfacepage/app/app.js` (2774–2791, 2868–2930, 4380–4495, 8771–8835); `node -e 'const a=require("./host/surfacepage/app/app.js"); console.log(a.reviewHashURL("ep 42"), a.parseReviewHash("#review/ep%2042")); const s=a.reviewViewHTML("ep42",{}); console.log("not found",s.includes("Episode not found"),"report",s.includes("Try episode report"),"finish",s.includes("episode finish"));'` | :2785–87 formatter, :2894–2905 no node, :4445–4489 loading/read, :8787–88 boot. Node `/surface#review/ep%2042 ep 42`; `not found true report true finish false`. |
| V7 | `nl -ba integrations/herdr/ailang-world/bin/world-panel`; `nl -ba integrations/herdr/ailang-world/README.md`; `nl -ba integrations/herdr/ailang-world/test/run.sh` (778–852) | Panel :53–59, :64–120, :122–132, :174–201, :217–229, :294–301; README :32–33, :106–128; tests :807–811, :845–846. |
| V8 | `rg -n 'episode.*[Vv]alid\|validEpisode\|episodeIDPattern\|episode.*a-zA-Z\|episode.*a-z0-9' cmd/ailang-worldd host/daemon` (alternation); `nl -ba host/daemon/episode_report_test.go` (302–352) | workspace.go:66 grammar, episode_report_test.go:326–329 colon case. |
| V9 | `nl -ba host/daemon/surface_approve_guard.go`; `nl -ba host/daemon/surface_approve.go` (48–78) | guard :18–36 origin set and validator, :39–63 guards; approve.go:58–71 uses connection local address and enrolled origins for approval. |
| V10 | `nl -ba cmd/ailang-worldd/main.go` (621–632, 756–762); `nl -ba host/daemon/daemon.go` (801–810); `nl -ba cmd/ailang-worldd/service.go` (369–383, 549–560) | main:625–631 append, :760 config; daemon:804–807 startup validation; service:374–379 append, :555–559 plist argv and record. |
| V11 | `nl -ba cmd/ailang-worldd/whoami_test.go`; `nl -ba cmd/ailang-worldd/hosts_awareness_test.go` (14–125, 160–245); `nl -ba host/daemon/session_self_test.go` (27–100) | Whoami :31–33, :50–69 fixtures; awareness :35, :60–89, :91–109; session :57–89 old fields and denials. |
| V12 | `nl -ba cmd/ailang-worldd/hosts_awareness.go`; `rg -n '^(func Test)\|golden\|world-context\|surface\|context' cmd/ailang-worldd/{hosts_awareness_test,whoami_test}.go host/daemon/session_self_test.go` (alternation) | :68–73 Claude/static, :159–170 Codex/pi, :201–206 agy static/hook, :230 injection. hosts_awareness_test.go:196–209 recipients. |
| V13 | `nl -ba cmd/ailang-worldd/episode_launch_text.go` (1–170); `nl -ba cmd/ailang-worldd/episode_launch.go` (388–465); `nl -ba cmd/ailang-worldd/operator_launch.go` (111–160); `rg -n 'contextText\|contextSHA\|world_context_sha256\|context_sha256' cmd/ailang-worldd scripts/trial` (alternation); `nl -ba cmd/ailang-worldd/mcp_stdio.go` (450–468) | text :33–92 renderer, :148–150 append; launch :420, :479/489, :564 agy; operator :134–146; mcp_stdio :460–468 staged rules; trial.py:291 SHA. |
| V14 | `nl -ba scripts/trial/trial.py` (175–235); `nl -ba scripts/trial/test_trial.py` (265–330); `nl -ba cmd/ailang-worldd/episode_launch_text_test.go` (1–70); `rg -n 'launchContext\|contextText\|Every call is recorded\|worldToolMap\|worldOfflineBoundary' cmd/ailang-worldd scripts/trial` (alternation) | trial :195–226, :273–291 Python parity, Go :15–57 exact vectors, :65 floor goldens; vector expected lines :31,61,73,82,88 and developer :112–113. |
| V15 | `nl -ba host/daemon/episode_report.go` (46–80, 856–890); `nl -ba cmd/ailang-worldd/episode_report.go` (49–126, 124–146, 146–153); `nl -ba host/daemon/surface_verb.go` (84–126); `nl -ba host/daemon/episode_report_test.go` (302–352) | report :52–79, :883–887 404/200; CLI :104–114, :146–147 raw bytes; verb :96–116 same report/projection; REST test :308–325 comparison. |
| V16 | `git ls-files '*whoami*' '*launch_vectors*' '*verb-route.golden*'` | whoami.go and whoami_test.go only for whoami; positive controls launch_vectors.json and verb-route.golden.json. |
| V17 | `nl -ba cmd/ailang-worldd/service_upgrade.go` (60–85, 327–343); `nl -ba cmd/ailang-worldd/hosts.go` (108–155); `nl -ba cmd/ailang-worldd/hosts_test.go` (26–103, 138–170); `rg -n 'Test.*(Host\|Awareness)' cmd/ailang-worldd/service*test.go` (alternation) | upgrade :60–85, :338 refresh, absent dir skip; hosts :122–128 file hashes, tests :73–90 census/digests; service_upgrade_test.go:381,433,457. |
| V18 | `nl -ba host/daemon/surface_verb_outcomes_test.go` (18–105); `nl -ba host/daemon/surface_verb_test.go` (25–48); `rg -n 'apLoopback\s*=' host/daemon/*test.go`; `nl -ba cmd/ailang-worldd/verb_report_e2e_test.go` (30–127); `rg -n 'verb-route.golden\|panel-frame.txt\|launch_vectors.json\|surface: http://127.0.0.1:47330/surface\|"episode":"mine"' --glob '!design_docs/**' --glob '!verification/**'` (alternation) | golden :76–95; rig apLoopback 127.0.0.1:7644; e2e :118 exact JSON; consumer app_verb_test.go:29, app_pins_test.go:33, operator_policy_test.go:166. |
| V19 | `nl -ba docs/QUICKSTART.md` (23–60, 164–195); `nl -ba cmd/ailang-worldd/quickstart_service_test.go`; `nl -ba website/docs/reference/http-api.md` (199–225, 225–265); `nl -ba website/docs/reference/cli.md` (650–672); `nl -ba website/docs/guides/agents-through-world.md` (140–170, 170–205) | Quickstart :45, :169–190; service test :15–44 checks commands; HTTP :207–225/report, :238–250/self; CLI :653–669; guide :140–143, :152–164, :185–196. |
| V20 | `nl -ba design_docs/planned/w-schedule-blocked-reason-and-profile-reload.md` (127–134); `nl -ba design_docs/planned/w-ailang-run-bytecode.md` (88–95); `rg -n '^.*V23.*(1150\|1027\|1028)' design_docs/planned/w-exec-profile-worktree-check.md` (alternation); `git diff --name-only 08efa002 aa4197e7`; `git diff --name-only 6429012d 384dd6b7`; GitHub `list_pr_changed_filenames(repo_full_name="sunholo-data/ailang-world", pr_number=1150/1027/1028)` individually | Recorded conflict scans :129, :91, :252. Local diffs: #1150 `host/surfacepage/app/app.js`, `host/surfacepage/assistant_workbench_test.go`; #1027 `design_docs/planned/w-website-claims-roadmap.md`, `design_docs/world-mission.md`. All three live reads UNAUTHORIZED (reauthentication required). Current #1028 path details unverified. |
| V21 | `AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go" go test ./cmd/ailang-worldd -run '^TestLaunchSharedVectors$' -count=1 -timeout=40s` | PASS, 3.647s. Baseline only. No live daemon or loopback bind tests run in designer turn. |
| V22 | `nl -ba cmd/ailang-worldd/episode_launch_text_test.go` (48–90); `nl -ba cmd/ailang-worldd/hosts_hooks_test.go` (11–53); `rg -n 'whoami\|world-context\|surface:\|world-panel' docs --glob '*.md'` (alternation); `rg -n 'func Test\|QUICKSTART' cmd/ailang-worldd/quickstart_finish_surface_test.go cmd/ailang-worldd/quickstart_verbs_test.go` (alternation) | Floor golden call :77 uses empty context, hooks :45–49 tests exact command. Only docs/QUICKSTART.md:45,173–174 match. Section 19/20 tests :15 and :17. |
