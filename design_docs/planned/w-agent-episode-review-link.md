# Episode review link for confined agents

- Status: PLANNED, iteration 598, r3. Charter 308(d), issue #905, clause 5.
- Estimate: M1 about 190, M2 about 105 changed lines after r3's shared vectors (r2: 164 and 92). Cap 250 each.
- Base: `6cec97de` (origin/dev), 2026-12-22, plus the r1 design commit [V1].

## Problem as measured

Agents need an episode-specific URL for their final message. Session self, generated context and the panel expose the bare Surface [C3, C6, V2, V3, V7]. Slice 2 offers Finish & review PR and Passkey signing. Slice 3 offers Herdr `f` [C1, C2, V4, V5]. The live Surface answers 200 [C5]. Deliver slice 1 and the panel link.
The existing `/surface#review/<encoded episode>` opens even without a matching node [C4, V6]. An unfollowed repo returned 404 [C7]. The review view then offers Episode not found, Return to surface and Try episode report, with no Finish button [V6]. A stable link does not guarantee evidence coverage.

## r2 changes

- O1 (two reviewers, silent fallbacks): M1/M2 publish links only from the daemon. Consumers show local or unavailable status. The panel retains its bare Surface on report failure. Acceptance tests distinguish every degraded case.
- O2 (controller, IP literal): M1 uses localhost for passkeys [V23]. Preserve the bytes of `addr` and `surface`.
- O3 (reviewer, conflict evidence): cite controller file list C8 and supersede V20 for #1028.
- O4 (reviewer, origin order): record the single live configured origin in C9.

## M1 — Publish and deliver the agent's own review link

Add one daemon-only builder beside SessionSelf, `episodeReviewURL(origins, r, episode) (string, bool)`. Select the first configured origin in order whose hostname is not `localhost`. Otherwise derive a valid numeric port from `http.LocalAddrContextKey` using `net.SplitHostPort`, then from `r.Host` if no port was found. Use `http://localhost:<port>` and return local=true. If both lack a port, return empty/false. Ignore forwarded headers and enrolled origins. The daemon already validates and preserves configured origins [V9, V10]. Only this builder constructs review URLs on the Go side. The browser's `reviewHashURL` (app.js:2785) remains the JS formatter, and both must satisfy `parseReviewHash(fragment) == episode`. Configured origins cannot be IP literals: `checkSurfaceOrigin` refuses them at startup [V23], so `ip-literal-origin` only verifies that the local link says localhost, not 127.0.0.1. The live service has exactly one public origin [C9].
Append `/surface#review/` and `url.QueryEscape(episode)` with `+` replaced by `%20`. The browser decodes percent escapes and legacy colon/space IDs [V6, V8]. WebAuthn uses an rpId, which cannot be an IP address. `approval.ParseCeremonyOrigin` refuses IP literals. `surfaceOrigins` admits localhost on the request port [V23].
Append `Review string` (`json:"review,omitempty"`) and `ReviewLocal bool` (`json:"review_local,omitempty"`) to SessionSelf. Populate from the authenticated episode including zero calls. Preserve all old field bytes, especially `addr` and `surface` [V2]. No new configuration.
Use these exact strings in whoami text and all agent context. A supplied review gets `Review: <URL>` plus ` (opens on the World machine only; no public --surface-origin is configured)` when `review_local` is true. Absent, null or empty review gets `Review: unavailable (this daemon does not supply a review link)`. Treat null as empty. Only with a link, agent context adds `When your work is ready for review, end your final message with this link, including the marker if present, so the operator can finish it there.`
`whoami` text prints the review line after the surface line. JSON preserves the daemon's additive fields and omits empty review. Extend help. In `world-context` append the review and conditional instruction after the call-log line. Keep the existing one-line command failure and statusline cache [V3, V11].
All four generated hosts use `world-context` [V12]. Keep static `codex/AGENTS.md` and `agy-plugin/rules/AGENTS.md` byte-identical. Direct episode/operator launches also use Go `launchContext`; Python trial mirrors it. Headless agy uses staged episode rules [V13, V14]. Append the same review lines after their call-log line, reading only the response fields. With no session (unauthorized or unreachable) the context keeps its present bytes: that text already says why, and blaming the daemon for a missing link would be false. Keep prompt, wiring, tool map and confinement text.

| Files | Prod/docs / test |
|---|---:|
| `host/daemon/session_self.go`, `host/daemon/session_self_test.go` | 25 / 36 |
| `cmd/ailang-worldd/whoami.go`, `cmd/ailang-worldd/whoami_test.go` | 8 / 14 |
| `cmd/ailang-worldd/hosts_awareness.go`, `cmd/ailang-worldd/hosts_awareness_test.go` | 5 / 20 |
| `cmd/ailang-worldd/episode_launch_text.go`, `scripts/trial/trial.py` | 12 / 0 |
| `scripts/trial/testdata/launch_vectors.json`, `scripts/trial/test_trial.py` | 0 / 24 |
| `docs/QUICKSTART.md`, `website/docs/reference/cli.md`, `website/docs/reference/http-api.md`, `website/docs/guides/agents-through-world.md` | 20 / 0 |

## M2 — Use the same episode link in the Herdr panel

Append the same two omitempty fields to EpisodeReport. Populate using M1's builder on successful GET and the Surface verb JSON branch. The CLI passes through the HTTP JSON bytes [V15]. Keep the journal builder, report text and v1 schema.
The panel calls `episode report <ep> --json` once per confined row [V7]. Initialize the selected URL to bare Surface and clear its marker/reason each frame. Capture each row's supplied review and local flag from the successful report, retaining only the selected row's values. Show `surface: <URL>` with the same local marker, and use that raw URL for every `open_url` branch, with marker in printed output. Keep bare Surface for plain/fallback arms and no selection. Update the comment and `o` help. Keep `f`.
`report()` at line 126 drops stderr and returns success on any CLI error. The CLI uses the same exit code for no calls and other failures [V7, V15]. Keep stdout and stderr apart (a stderr warning on success must not corrupt the JSON) and branch on command success. On failure, match the exact `ailang-worldd episode report: episode <ep> has no committed calls` diagnostic (404) and set `review link unavailable: no recorded calls yet`. Other failures set `review link unavailable: report failed`. With success but missing/null/empty review show `review link unavailable: daemon supplied no link (it may be too old)`. Missing fields alone cannot identify the daemon version. Discard failed output. Keep the bare Surface line and `o` behaviour in all three cases. No extra RPC.

| Files | Prod/docs / test |
|---|---:|
| `host/daemon/episode_report.go`, `host/daemon/episode_report_test.go` | 5 / 15 |
| `host/daemon/surface_verb.go`, `host/daemon/surface_verb_outcomes_test.go`, `cmd/ailang-worldd/verb_report_e2e_test.go` | 3 / 7 |
| `host/surfacepage/testdata/verb-route.golden.json` | 0 / 2 |
| `integrations/herdr/ailang-world/bin/world-panel`, `integrations/herdr/ailang-world/test/run.sh` | 24 / 26 |
| `integrations/herdr/ailang-world/README.md`, `website/docs/reference/http-api.md`, `website/docs/guides/agents-through-world.md` | 10 / 0 |

## Coupling inventory

- `TestWhoami` uses inline JSON/text, with no tracked whoami golden [V11, V16]. Assert public/local fields and exact text, including missing/null/empty. Document both fields in the CLI and HTTP examples.
- `TestWorldContextAndStatusline` pins context and failure bytes. Add identical review lines for public, local and absent values. Pin all four recipients with `TestHostsAwarenessOfflineBoundary` and `TestHostAwarenessHooks`. Keep `TestHostsAwarenessCallsTheInitBinary` and `TestHostsInitWritesEveryFile` as controls. Regenerate the context digest via hosts init. File count and static rule bytes stay fixed [V11, V12, V17].
- `TestLaunchSharedVectors` and Python `test_launch_shared_vectors` compare full bytes [V14]. Update the four episode-bearing context expectations; the unauthorized/null-session one keeps its bytes. Use the four episode vectors for public, local, missing and null review. Add one minimal empty-review vector. Use literal wire URLs distinct from the test address. Update developer_instructions context/value with the existing encoder. Keep prompt and empty-context floor argv goldens. Keep `test_world_context_text_matches_hosts_init`. Trial context SHA follows rendered bytes [V13, V14, V22].
- `TestEpisodeReportRESTRoute` asserts literal projected fields, then compares the old fields to its builder. Exercise explicit request Host and configured origin. `TestVerbRouteReportIsTheCLIs` checks exact bytes with configured origin. Regenerate `verb-route.golden.json` with `WORLD_UPDATE_VERB_GOLDEN=1` and `TestSurfaceVerbOutcomes`. The rig at 127.0.0.1:7644 yields `"review":"http://localhost:7644/surface#review/w1","review_local":true` in the one JSON report answer. Replay `TestSurfaceAppVerbs`, the pin harness and `TestOperatorOtherVerbParity` [V15, V18].
- Panel 20/21 pin the `surface:` line, footer, `o` and `f` [V5, V7]. Extend the fake report with public/local cases, missing/null/empty and the CLI's actual 404 diagnostic and other failure. Assert selected-row change and report-call count. Preserve the `f` assertion and credential absence.
- Quickstart gets a runnable whoami example using its existing session construction. Run verbatim in a scratch rig. Keep `TestQuickstartServiceSectionMatchesTheCLIHelp`, `TestQuickstartSection19MatchesTheBar`, `TestQuickstartSection20MatchesTheFinishFlag`. Align website HTTP, CLI, guide and Herdr examples [V19, V22].

## Acceptance criteria (S6)

| Criterion | Named mutant | Test and failing assertion |
|---|---|---|
| First non-local configured origin, even after localhost; local with request port; omit if no port | `first-origin-lost`, `last-origin`, `localhost-wins`, `host-port-wins`, `forwarded-origin`, `ip-literal-origin`, `no-port-invented`, `local-flag-lost` | `TestEpisodeReviewURL`: literal URL/flag table with two public origins, leading/local-only localhost, listener vs Host ports, Host-only port, absent/invalid ports. Compare local origin literally to `http://localhost:7644`; public and absent flag false. |
| Own episode including zero calls, escaped fragment, additive bytes and no authority | `wrong-episode`, `no-calls-no-link`, `raw-fragment`, `token-query`, `approval-href`, `rewrite-self-address` | `TestSessionSelf` and URL table: literal encoded colon/space/plus/slash, raw old addr/surface equal, no credential/hash, 401 arms refuse, no-port fields omitted. |
| Whoami passes wire fields and distinguishes degraded text | `json-drop-review`, `json-drop-local`, `text-drop-review`, `whoami-local-unmarked`, `old-daemon-synthesised` | `TestWhoami`: exact JSON fields/omission and exact public/local/unavailable line for missing/null/empty. No invented URL or literal null. |
| Context instructs only with a link and discloses local scope | `ignore-review`, `jq-null`, `context-synthesised`, `local-unmarked`, `instruction-without-link`, `instruction-drops-marker`, `no-final-instruction` | `TestWorldContextAndStatusline`: exact review and instruction lines for public/local; exact single unavailable line, zero instruction and zero review URL for missing/null/empty. Failure/cache bytes preserved. |
| All four recipients receive context | `skip-codex-context`, `skip-pi-context`, `skip-agy-context`, `skip-claude-context` | `TestHostsAwarenessOfflineBoundary`, `TestHostAwarenessHooks`: each recipient references the script, including Claude's exact command. |
| Direct and trial consumers agree on supplied and degraded review | `headless-bare-link`, `trial-bare-link`, `launch-local-unmarked`, `trial-local-unmarked`, `launch-synthesised`, `trial-synthesised`, `launch-instruction-without-link`, `trial-instruction-without-link` | Go/Python shared vector exact bytes for supplied public/local, absent/null/empty review, null session and developer instruction. Each language must fail its own mutant. |
| Go and browser codecs agree | `go-js-codec-drift`, `plus-as-space`, `approval-port-drift` | `TestEpisodeReviewURL` and the surfacepage node test over the shared vectors; `TestEpisodeReviewURLMatchesApprovalLocalPort`. |
| Panel's no-calls match follows the CLI's words | `cli-diagnostic-reworded` | A Go test asserts the exact diagnostic from a shared testdata file, with a comment naming world-panel as its consumer; run.sh's fake reads the same file. |
| Report additive fields and CLI/bar parity | `report-omits-review`, `report-omits-local`, `bar-omits-review`, `bar-omits-local` | `TestEpisodeReportRESTRoute` literal public/local fields and no-port omission. `TestVerbRouteReportIsTheCLIs` public JSON equality and literal URL. `TestSurfaceVerbOutcomes` local golden. |
| Panel displays/opens selected supplied link; degraded states visibly distinct | `stale-row`, `open-bare`, `panel-local-unmarked`, `panel-synthesises-on-404`, `panel-synthesises-on-error`, `panel-old-daemon-synthesised`, `panel-no-reason`, `panel-404-as-error`, `panel-error-as-404`, `null-report`, `extra-report` | Test 20/21 exact selected URLs and local marker; j/o selects next row; plain row o returns bare. Each degraded case asserts bare Surface on frame and o, its exact reason and no `#review/` or null. Count one report per confined row per frame. Keep `f` and credential checks. |

Run named mutants individually, record failing assertion/exit, restore and rerun green. Attended browser smoke covers existing Finish/Passkey and missing-node review. A review URL is a navigation GET with a fragment. It carries no authority.

## Why is this not a package? Where is its .ail law?

Request-port and configured-origin selection, URL escaping and display flags are host transport formatting of episode identity. They grant no authority and change no semantic key, eligibility or transition. S1/S3 need no new `.ail` contract. Keep existing approval origin grammar/guards [V9, V23]. Literal transport fixtures verify the codec and disclosure. No kernel or package change.

## Conflict Surface

Existing machinery: app.js `reviewHashURL`/`parseReviewHash` already encode and decode this address. It is not reused because the daemon cannot call JS and the origin prefix is daemon-only knowledge. Drift is prevented by a shared vector file `host/surfacepage/testdata/review-hash-vectors.json` (episode, expected fragment), consumed by `TestEpisodeReviewURL` in Go and by a node test that asserts `parseReviewHash` round-trips each Go fragment and that `reviewHashURL` decodes to the same episode. Vectors cover colon, space, plus, slash, percent and `!'()*` [V24, V25].
In-package overlap: `surface_approve.go` :58-71 derives the ceremony origin from the connection local address plus enrolled origins [V9]. `episodeReviewURL` deliberately shares only the LocalAddrContextKey/SplitHostPort port step and excludes enrolled origins (enrollment must not change a review link). No refactor of the guard in this sprint. `TestEpisodeReviewURLMatchesApprovalLocalPort` asserts both code paths extract the same port from one rig request [V26].
Controller reports open #1150, #1027 and #1028. Local PR-head diffs show #1150 app.js and assistant_workbench_test.go, #1027 mission/roadmap docs [V20]. The controller read #1028’s live list: verification evidence, Docusaurus config, fetch-media script, claims data and two index page files. No path under `website/docs/` [C8]. Avoid all three PRs' paths. Keep controller-reported unrelated `cmd/ailang-worldd/app.go`, `host/daemon/daemon.go`, `host/surfacepage/app.go` edits out of this sprint.

## Rollout, alternatives and deferrals

Executor exports `AILANG_BIN=$HOME/.pinned-ailang/v1.0.0/ailang`, `WORLD_PKG_AILANG_BIN=$AILANG_BIN`, `GOCACHE=$HOME/.cache/ailang-mission-go`. Run each focused Go test with its own `-run` and Go `-timeout`. Controller runs `./scripts/verify_ail.sh`, `go build ./...` and `go test ./...` with those exports. No attended state changes during implementation.
After CI, operator approves `ailang-worldd service upgrade --binary <candidate>` in Herdr with `y`. Verify status JSON running digest and visit public Surface. Upgrade refreshes hosts when present [V17]. If absent or refresh warns, operator runs hosts init --replace. Restart sessions and reopen the linked panel [V7]. Test whoami and both URL surfaces, then Finish with an existing passkey on operator approval.
Rejected: consumer-side fallback synthesises a loopback URL which points remote operators at the wrong machine. New public config duplicates `--surface-origin` [V10]. Per-panel whoami requires session credentials and fails for expired rows [V3, V11]. A new endpoint duplicates report. Static rules cannot name the active episode [V12].
Deferred: unfollowed-repo evidence and finishing missing-node reviews. Revisit no-report remote URL discovery if frequent. Remote browser handoff beyond printing the link is out of scope.

## Verification Log (2026-12-22)

| ID | Command / source | Observation |
|---|---|---|
| C1 controller | Controller measurement | Slice 2 landed, rows 243 S5/S6/V4 S9, `f45da2a9`, 295 M1/M2, #863. Episode card and review actions. |
| C2 controller | Controller measurement | Slice 3 landed `7f726d1e`, Herdr f + row 21. |
| C3 controller | Controller measurement | Bare surface in world-context and session self; no surface_url/SurfaceURL matches. See V2 control. |
| C4 controller | `node -e` calling `reviewViewHTML("no-such-episode-598",{})` from `host/surfacepage/app/app.js`, 2026-12-22 | Output contains `Episode not found`: the address renders without a model node. Boot reads the hash at :8776 and :8655 [V6]. |
| C5 controller | Controller live check | Configured origin GET /surface 200. |
| C6 controller | Controller measurement | Panel comment, surface line and o use bare URL. |
| C7 controller | `curl -s -o /dev/null -w '%{http_code}' 'http://127.0.0.1:7644/surface/episode-live.json?episode=no-such-episode-598'`, control `/surface` | 404; control 200. An earlier read with a real episode of an unfollowed private repo (id withheld) also gave 404. |
| C8 controller | `gh pr view 1028 --repo sunholo-data/ailang-world --json files --jq '.files[].path'` run by controller on 2026-12-22 | Listed `design_docs/verification/world-self-heal-ab-2026-12-16/*`, `website/docusaurus.config.js`, `website/scripts/fetch-media.sh`, `website/src/data/claims.js`, `website/src/pages/index.js`, `website/src/pages/index.module.css`. No path under `website/docs/`. Listed paths are positive controls. |
| C9 controller | Running service command line read by controller on 2026-12-22 | Exactly one `--surface-origin`, `https://<host>.ts.net:8453`. Live origin is public. Order cannot matter there. |
| V1 | `git rev-parse --short HEAD`, `git --no-optional-locks status --short`, `git log -2 --oneline` | r2 HEAD `6421222a`, parent `6cec97de`, empty status before edit. `rg -n '308.*905' design_docs/world-mission.md` finds charter :6643. |
| V2 | `nl -ba host/daemon/session_self.go`; `git grep -nE 'surface_url\|SurfaceURL\|reviewHashURL' -- host cmd integrations` (alternation) | :28–39, :46–72, :97. Search found reviewHashURL controls (app.js:2785), no surface_url/SurfaceURL. |
| V3 | `nl -ba cmd/ailang-worldd/whoami.go`; `nl -ba cmd/ailang-worldd/hosts_awareness.go` | CLI :18, :57–95 decode/encode and surface line; awareness :92–113 bare URL, :129–143 cache whitelist. |
| V4 | `nl -ba host/surfacepage/app/app.js` (2277–2311, 2986–3065); `git show -s --format='%h %s' f45da2a9 7f726d1e` | :2298 Finish, :3045–50 Passkey/Finish; signed no-terminal local finish and Herdr finish commits. |
| V5 | `nl -ba integrations/herdr/ailang-world/test/run.sh` (778–852); `nl -ba integrations/herdr/ailang-world/bin/world-panel` | Panel :245–265, :302 f; run.sh :847–849 asserts episode finish ep20 and output. |
| V6 | `nl -ba host/surfacepage/app/app.js` (2774–2791, 2868–2930, 4380–4495, 8771–8835); r1 `node -e 'const a=require("./host/surfacepage/app/app.js"); console.log(a.reviewHashURL("ep 42"), a.parseReviewHash("#review/ep%2042")); const s=a.reviewViewHTML("ep42",{}); console.log("not found",s.includes("Episode not found"),"report",s.includes("Try episode report"),"finish",s.includes("episode finish"));'` | :2785–87 formatter, :2894–2905 no node, :4445–4489 loading/read, :8787–88 boot. r1 node `/surface#review/ep%2042 ep 42`; `not found true report true finish false`. |
| V7 | `nl -ba integrations/herdr/ailang-world/bin/world-panel`; `nl -ba integrations/herdr/ailang-world/README.md`; `nl -ba integrations/herdr/ailang-world/test/run.sh` | Panel :53–59, :64–120, :122–132 (stderr discarded, rc neutralized), :174–201, :217–229, :294–319; README :32–33, :106–128; tests :116–119 report fake, :807–811, :845–846. |
| V8 | `rg -n 'episode.*[Vv]alid\|validEpisode\|episodeIDPattern\|episode.*a-zA-Z\|episode.*a-z0-9' cmd/ailang-worldd host/daemon` (alternation); `nl -ba host/daemon/episode_report_test.go` | workspace.go:66 grammar, episode_report_test.go:326–329 colon case. |
| V9 | `nl -ba host/daemon/surface_approve_guard.go`; `nl -ba host/daemon/surface_approve.go` | guard :18–36 origin set/validator, :39–63 guards; approve :58–71 uses connection local address and enrolled origins for approval. |
| V10 | `nl -ba cmd/ailang-worldd/main.go`; `nl -ba host/daemon/daemon.go`; `nl -ba cmd/ailang-worldd/service.go` | main:625–631 append, :760 config; daemon:804–807 validation; service:374–379 append, :555–559 plist argv and record. |
| V11 | `nl -ba cmd/ailang-worldd/whoami_test.go`; `nl -ba cmd/ailang-worldd/hosts_awareness_test.go`; `nl -ba host/daemon/session_self_test.go` | Whoami :31–33, :50–69 fixtures; awareness :35, :60–89, :91–109, :129 (init binary test); self :46–89 old fields and denials. |
| V12 | `nl -ba cmd/ailang-worldd/hosts_awareness.go`; `nl -ba cmd/ailang-worldd/hosts_awareness_test.go` | :68–73 Claude/static, :159–170 Codex/pi, :201–206 agy static/hook, :230 injection; test :196–209 recipients. |
| V13 | `nl -ba cmd/ailang-worldd/episode_launch_text.go`; `nl -ba cmd/ailang-worldd/episode_launch.go`; `nl -ba cmd/ailang-worldd/operator_launch.go`; `nl -ba cmd/ailang-worldd/mcp_stdio.go`; `rg -n 'contextText\|contextSHA\|world_context_sha256\|context_sha256' cmd/ailang-worldd scripts/trial` (alternation) | text :33–92 renderer, :148–150 append; launch :420, :479/489, :564 agy; operator :134–146; mcp_stdio :460–468 staged rules; trial.py:291 SHA. |
| V14 | `nl -ba scripts/trial/trial.py`; `nl -ba scripts/trial/test_trial.py`; `nl -ba cmd/ailang-worldd/episode_launch_text_test.go`; `nl -ba scripts/trial/testdata/launch_vectors.json` | trial :195–226, test :273–291 Python parity and addr replacement; Go :15–57 exact vectors; expected :31,61,73,82,88 and developer :112–113. |
| V15 | `nl -ba host/daemon/episode_report.go`; `nl -ba cmd/ailang-worldd/episode_report.go`; `nl -ba host/daemon/surface_verb.go`; `nl -ba host/daemon/episode_report_test.go` | report :52–79, :883–887 404/200; CLI :104–121 fetch, :126–132 fixed no-calls diagnostic vs other error, both exitUsage, :146–147 raw bytes; verb :96–116 same projection; REST test :308–330 comparison. |
| V16 | `git ls-files '*whoami*' '*launch_vectors*' '*verb-route.golden*'` | Only whoami.go and whoami_test.go for whoami; controls launch_vectors.json and verb-route.golden.json. |
| V17 | `nl -ba cmd/ailang-worldd/service_upgrade.go`; `nl -ba cmd/ailang-worldd/hosts.go`; `nl -ba cmd/ailang-worldd/hosts_test.go` | upgrade :60–85, :338 refresh, absent dir skip; hosts :122–128 file hashes, tests :73–90 census/digests. |
| V18 | `nl -ba host/daemon/surface_verb_outcomes_test.go`; `nl -ba host/daemon/surface_verb_test.go`; `nl -ba host/daemon/surface_approve_rig_test.go`; `nl -ba cmd/ailang-worldd/verb_report_e2e_test.go`; `rg -n 'verb-route.golden' host/surfacepage host/verbs` | golden :76–95, verb :31–38 w1/rig, rig :111–117 local addr 127.0.0.1:7644; e2e :118 exact JSON; app_verb_test.go:29, app_pins_test.go:33, operator_policy_test.go:166. |
| V19 | `nl -ba docs/QUICKSTART.md`; `nl -ba cmd/ailang-worldd/quickstart_service_test.go`; `nl -ba website/docs/reference/http-api.md`; `nl -ba website/docs/reference/cli.md`; `nl -ba website/docs/guides/agents-through-world.md` | Quickstart :45, :169–190; test :15–44 commands; HTTP :207–225/report, :238–250/self; CLI :653–669; guide :140–143, :152–164, :185–196. |
| V20 | r1 `git diff --name-only 08efa002 aa4197e7`, `git diff --name-only 6429012d 384dd6b7`; GitHub `list_pr_changed_filenames(repo_full_name="sunholo-data/ailang-world", pr_number=1150/1027/1028)` individually | Local diffs: #1150 `host/surfacepage/app/app.js`, `host/surfacepage/assistant_workbench_test.go`; #1027 `design_docs/planned/w-website-claims-roadmap.md`, `design_docs/world-mission.md`. Live reads UNAUTHORIZED. Superseded by C8 for #1028. |
| V21 | r1 `AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go" go test ./cmd/ailang-worldd -run '^TestLaunchSharedVectors$' -count=1 -timeout=40s` | PASS, 3.647s. Baseline only. |
| V22 | `nl -ba cmd/ailang-worldd/episode_launch_text_test.go`; `nl -ba cmd/ailang-worldd/hosts_hooks_test.go`; `rg -n 'func Test\|QUICKSTART' cmd/ailang-worldd/quickstart_finish_surface_test.go cmd/ailang-worldd/quickstart_verbs_test.go` (alternation) | Floor :77 empty context, hooks :45–49 exact command, section 19/20 tests :15 and :17. |
| V23 | r2 `nl -ba host/daemon/surface_approve_guard.go`; `nl -ba host/approval/origin.go`; `nl -ba host/surfacepage/app/app.js` (8585–8607); `nl -ba host/approval/webauthn_parts_test.go` (173–201) | Guard :21–28 admits http://localhost at request port; :30–37 calls ParseCeremonyOrigin. Parser :16, :23–33 rejects IP literal, returns hostname at :44. JS :8599–8602 calls navigator.credentials.get with rpId. Origin test :176 accepts localhost:7644, :186 refuses 127.0.0.1:7644. |
| V24 controller | `node -e` running `parseReviewHash` on the Go fragment for `a:b c+d/e%f!(g)*'`; Go `strings.ReplaceAll(url.QueryEscape(s),"+","%20")` run separately | Go gives `a%3Ab%20c%2Bd%2Fe%25f%21%28g%29%2A%27`; `parseReviewHash` returns the same episode (true). `reviewHashURL` leaves `!()*'` bare: different bytes, same decode. |
| V25 controller | `sed -n 60,70p host/daemon/workspace.go` | ``episodeIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)``. |
| V26 controller | `grep -n LocalAddrContextKey -r host cmd --include=*.go` | One production read: `host/daemon/surface_approve.go:60`. The rest are tests, including the instrument at `surface_verb_why_test.go:120`. |

## Quorum log

- Round 1 (2026-12-22T15:00Z, author vendor benched): `oc-glm-5-4`, `oc-kimi-k3-1-pro`, `claude-fable-5-2` all reject. Answered by r2.
- Round 2 (2026-12-22T15:11Z): glm pass, kimi pass, fable reject, none absent. Every objection carries its reviewer's own fix and none disputes the direction. r3 applies those fixes in the reviewers' words under the narrow-refinement carve-out; no third round.
