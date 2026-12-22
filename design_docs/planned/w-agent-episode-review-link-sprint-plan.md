# Iteration 598 · 308(d) · #905 · Episode review links

Implement `design_docs/planned/w-agent-episode-review-link.md` r3 (quorum lines 134–137), M1 then M2. Base `16d44f98db8934897213db42bbfb7b1ec96aaf12`. Use the paired `sprint_w-agent-episode-review-link.json` for literal commands by ID, full launch strings and file budgets. Paths below use D = `host/daemon`, C = `cmd/ailang-worldd`, N = `host/surfacepage`, H = `integrations/herdr/ailang-world`, W = `website/docs`, Y = `scripts/trial`. References use base lines.
Keep formatting at the transport boundary (coding-standards.md:21–46, design:77–85). No authority, new configuration, endpoint, journal change, kernel or package work. Do not edit app.js, daemon.go, either app.go, PR overlap files or live state. Navigation may show “Episode not found” with report/return actions (N/app/app.js:2894–2906). Leave Finish and passkeys attended.

## Result (iteration 598)

Landed in PR #1182, merge `d1de1955`, in five commits of 171, 226, 103, 171 and 34 changed lines.

- **Code judge:** PASS 90 on `a020a19e`, nothing blocking, 48 mutants of its own run (45 red, 2 equivalent, 1 real gap, since closed). PASS 93 on `0caef3a7`.
- **Fix after the judge (JR1):** the link would have entered the digest a finish approval signs, so an upgrade or a new `--surface-origin` between approval and finish would have voided the approval. The digest now leaves the link out, with a test that fails without the fix and a control that changed evidence still changes the digest. The same commit tests that the panel leaves no temporary file.
- **Known limit.** A report call that succeeds with unreadable output makes the panel say the daemon supplied no link. The bare Surface it then shows is still right.

## Controller amendments

- **CA1.** M1 ships as two commits, each at most 250 changed lines and green alone. M1a = AC1 and AC2 (`session_self.go`, `surface_approve.go`, `session_self_test.go`, the vector file, `app_test.go`, and the `http-api.md` lines for session self). M1b = AC3 to AC6 with the other docs. Mutants go with the file they edit. Snapshots are `.snap/M1a`, `.snap/M1b`, `.snap/M2`. Never trim a test to fit: split further and say so.

- **CA2 (judge 1).** Each verify command, test and mutant in the JSON follows the file it edits into M1a or M1b. "Split further, never trim" holds for M2 as well (M2a report, M2b panel).
- **CA3 (judge 2).** Replace the assertions at `integrations/herdr/ailang-world/test/run.sh:807` and `:846`: both expect the bare Surface with a confined row selected and must now expect that row's review link.
- **CA4 (judge 3).** The new QUICKSTART command uses the `/tmp/ailang-worldd` path that §9 uses, and `TestWhoami` pins that spelling. The controller runs it in a scratch rig.
- **CA5 (judge 4).** No CI job runs `integrations/herdr/ailang-world/test/run.sh`. Command H is a required gate for the executor and the controller.

## Planner corrections

- A second production Value read in a free function leaves `TestWhyHandlersReadNoMiddlewareState` green. It scans receiver bodies for Value/activityRequestKey, requires a direct hit in approvalOrigins and forbids hits only in the seven why methods (D/surface_verb_why_test.go:118–160, D/surface_verb_why.go:35–45). Moving the entire read breaks its control. Share the address extraction below and leave the instrument intact. The separate `TestSurfaceVerbIsReadOnly` counts even field selectors on d. Add exactly cfg in M2 (D/surface_verb_test.go:163–180).
- A recorder supplies no connection. Path-only NewRequest uses example.com without port, absolute targets set Host (D/handlers_test.go:35–40, D/session_self_test.go:46–49, Go 1.26.6 src/net/http/httptest/{recorder.go:50–57,httptest.go:18–28,54,88}). NewServer binds ephemeral loopback TCP and Serve sets LocalAddrContextKey to the accepted connection's LocalAddr (*net.TCPAddr), as on World, including bind port 0 (httptest/server.go:69–71,106–110,341, net/http/server.go:1891, D/daemon.go:809–815,1094,1443–1473). No second HTTP or Unix listener (`rg 'net.Listen\(|\.Serve\(' host/daemon cmd/ailang-worldd -g '!*test.go'` → D/daemon.go:1447,1473,1644 and C/service.go:764, a probe closed at :768). Unix taskbridge is a client (D/daemon.go:316–323,856–865). Approval rig explicitly sets 7644 (D/surface_approve_rig_test.go:111–119).
- Literal census, 23 hits, all keyed or empty (`rg -n '(SessionSelf|EpisodeReport)\{' -g '*.go'`). Self at D/session_self.go:70, C/{episode_launch_interactive_r2_test.go:153,episode_finish_test.go:160,episode_launch_start_test.go:63,episode_launch_test.go:137,operator_launch_test.go:102}. Report at D/{episode_report.go:261,285,290,302,307,surface_schedules_test.go:533}, C/{episode_launch_start_test.go:61,episode_launch_test.go:116,episode_present_test.go:42,143,202,301,episode_report_test.go:87,operator_finish_card_test.go:55,operator_finish_route_test.go:53,operator_runner_process_test.go:140,policylaw_drift_test.go:96}. No positional edits.
- No closed top-level key decoder found. Self uses typed decode, maps or field selection (C/{whoami.go:81–86,episode_finish.go:251–253,episode_launch.go:407–420,operator_launch.go:123–134,episode_launch_text.go:39–51,hosts_awareness.go:102–108,265–276}, Y/trial.py:203–211). Reports use Unmarshal including the surface subset (C/{episode_report.go:102–121,surface_index.go:395–414}, host/surface/episodes.go:251–285). Finish's strict decoder guards a different POST (D/episode_finish.go:142–165). Operator finish discards raw bytes (C/operator_finish_runner.go:59, operator_finish_card.go:165). Connector returns text and trial records the file hash (host/connector/world_inspect.go:118–127,148–158, Y/trial.py:526–546).
- Self assertions select fields (D/{session_self_test.go:53–89,session_git_test.go:59–78,session_narrow_test.go:103–116,episode_start_test.go:54–95}, C/whoami_test.go:31–69). Report REST compares the entire decoded builder then a required subset (D/episode_report_test.go:308–325). Keep this exact no-port control. App, output, cost and writes assertions are selective (D/episode_report_outputs_test.go:22–41,174–192,292–316, episode_writes_test.go:41–45). Keep the separate hosts settings/TOML/MCP byte checks (C/hosts_test.go:41–65). Keep rig reports, model/index and empty-context argv fixtures (C/surface_index_test.go:167–198, N/app_test.go:141–147, C/episode_launch_text_test.go:65–80). Change only the two existing data files specified below.
- CLI trims then restores LF (C/episode_report.go:111–115,146–149). CLI/bar bytes are compared in C/verb_report_e2e_test.go:105–125, browser text in C/verb_bar_chrome_test.go:31–64. N/app/app.js:3497–3518 treats nested json as text. Both `TestOperatorOtherVerbParity` tests matter, host/verbs/operator_policy_test.go:165–203 checks grammar over golden keys and N/app_operator_test.go:49–62 checks synthetic actions. Neither compares report bytes. Operator routes check outcome or reportHref, never add fields there (D/surface_operator_test.go:353–367,480–498, surface_operator_confirm_test.go:635–643, N/operator/card.js:11–20).
- Zero calls can still give HTTP 200 via start, finish, cost or cache (D/episode_report.go:314–315,905–924, episode_start_test.go:22–65). Only classified NotFound produces the CLI diagnostic (C/episode_report.go:115–132). No-session launch text has no explanation (C/episode_launch_text.go:62–92, Y/testdata/launch_vectors.json:85–88). Direct and operator launch validate first (C/episode_launch.go:392–420, operator_launch.go:113–139). Keep those paths and existing no-session bytes. ACP passes prompt without contextText and skips staged agy rules (C/episode_launch.go:472–479,563–565,590–600). Do not alter ACP or claim it receives this block.
- CI runs trial discovery in go-verify (.github/workflows/ci.yml:117,460–462). No CI job runs H/test/run.sh (`rg 'herdr|test/run.sh' .github/workflows scripts/verify_go.sh` → no hits, `rg 'integrations/herdr|test/run.sh' scripts host cmd` → no runner). Run it explicitly.

## M1 · Self, launch context and docs · +225 −15 = 240

**AC1** In D/surface_approve.go:58–62 extract `func localPort(value any) string` taking the result of `r.Context().Value(http.LocalAddrContextKey)` at both sites. Return "" unless net.Addr, then return port from net.SplitHostPort(addr.String()) ignoring error as today. Keep approval's configured/enrolled handling, never read Host there. In D/session_self.go add `func episodeReviewURL(origins []string, r *http.Request, episode string) (string, bool)`. Compute `suffix := "/surface#review/" + strings.ReplaceAll(url.QueryEscape(episode), "+", "%20")`. In order use `host, err := approval.ParseCeremonyOrigin(origin)`, immediately return `origin + suffix, false` for nil error and host != "localhost" (D/daemon.go:804–807, host/approval/origin.go:23–44). Ignore enrolled and forwarded origins. Then try localPort, then net.SplitHostPort(r.Host) port only. For each accept `n, err := strconv.ParseUint(port, 10, 16)` with nil error and n > 0, return `"http://localhost:" + strconv.FormatUint(n, 10) + suffix, true`. Else return `"", false`. Preserve the configured spelling. No IP-origin fixture except the existing refusal (host/approval/webauthn_parts_test.go:173–191).
- New D/session_self_test.go `TestEpisodeReviewURL(t *testing.T)` compares literal URL and flag for ep-1 (suffix `/surface#review/ep-1`) with [https://localhost:9000, https://one.ts.net:8453, https://two.ts.net], public alone without port on request, localhost only and nil config. Inject TCP 7644 vs Host bad.example:9999 plus Forwarded and X-Forwarded-Host, expect http://localhost:7644 locally and https://one.ts.net:8453 publicly, each with suffix. Cover Host alone [::1]:7123, invalid local 0 then Host, no port, nonnumeric, negative, zero and 65536 (empty/false), boundaries 1 and 65535. New `TestEpisodeReviewURLMatchesApprovalLocalPort(t *testing.T)` uses newApprovalRig and one injected request as above, require first a.d.approvalOrigins(t.Context(), r) member http://localhost:7644 and exact matching link/true. Also check no listener yields no approval loopback with Host alone.
- Create `host/surfacepage/testdata/review-hash-vectors.json` as one line plus LF. In TestEpisodeReviewURL read ../surfacepage/testdata/review-hash-vectors.json and unmarshal []struct{ Episode, Fragment string }, require two rows and compare each public result to literal origin + "/surface" + Fragment and false. Add file to N/app_test.go:142–147 as review.json. In `TestSurfaceAppPure` at :1250 require two rows, parseReviewHash(fragment) and parseReviewHash(reviewHashURL(episode).slice(8)) both equal episode. Compare decoded identity because encodeURIComponent leaves punctuation bare (N/app/app.js:2774–2788).
```json
[{"episode":"ep-1","fragment":"#review/ep-1"},{"episode":"a:b c+d/e%f!(g)*'","fragment":"#review/a%3Ab%20c%2Bd%2Fe%25f%21%28g%29%2A%27"}]
```

**AC2** Append `Review string` tagged `json:"review,omitempty"` and `ReviewLocal bool` tagged `json:"review_local,omitempty"` after Surface (D/session_self.go:28–39). After resolution and denial checks, report, spend, start and git reads, before :97 assign `body.Review, body.ReviewLocal = episodeReviewURL(d.cfg.SurfaceOrigins, r, b.EpisodeID)` outside known. In D/session_self_test.go `TestSessionSelf` keep :46–89 and assert raw addr http://127.0.0.1:47330 and surface with /surface, review http://localhost:47330/surface#review/mine and true. Repeat with same credential bound to fresh episode zero and public config, expect exact https://one.ts.net:8453/surface#review/zero, absent review_local and entries. Repeat with no config and portless Host, both keys absent by map membership. Require 200 and no credential or credential id throughout, no review on all four 401s. Never dump a credential on failure.

**AC3** C/whoami.go:18 append `Review links open the episode. JSON adds review and review_local when available.\n`. Keep :42–86 typed JSON (omit empty review and false review_local), print one review line via fmt.Fprintln after :88 before Git. Use `const reviewMarker` for the leading-space parenthesis below and `const reviewUnavailable` for the full unavailable line, shared with launch. Empty wins, otherwise print `Review: ` + URL and append marker only on true. No instruction in whoami.
- C/whoami_test.go `TestWhoami` retain :16–72. Add table using selfTransport with episode mine, grants [], other old fields zero. Compare exact old encoded prefix through `"addr":"","surface":""` plus optional tail and `}\n`, also full `World · mine\nworktree: \nsession: 0h0m left\ndaemon: \nsurface: \n` then review line + LF. Cases public https://one.ts.net/surface#review/mine with flag missing and false (only review emitted), local http://localhost:7123/surface#review/mine with true (both emitted), missing/null/"" (neither emitted). Require code 0, empty stderr, no secret. Assert --help line and run Quickstart below.

**AC4** Insert literally after C/hosts_awareness.go:112 inside the raw sh string. Keep URL in jq as data. Each output line has one LF. Keep :92–105 early exits and :113 boundaries.
```sh
printf '%s' "$data" | jq -r '
  (.review // "") as $u |
  if $u == "" then "Review: unavailable (this daemon does not supply a review link)"
  else ("Review: " + $u + (if .review_local == true then " (opens on the World machine only; no public --surface-origin is configured)" else "" end)),
       "When your work is ready for review, end your final message with this link, including the marker if present, so the operator can finish it there."
  end'
```
- C/hosts_awareness_test.go `TestWorldContextAndStatusline` before :84 reuse :74–79 fake generation with w223d, grants [], git null. Compare whole block (JSON world_context_bytes prefix + insert + suffix) from C/hosts_awareness.go:106–113 with literal episode line as :61 ending ` left · daemon http://127.0.0.1:47330`, `Grants left: ` then LF, call line using init addr http://127.0.0.1:7644 (C/hosts_test.go:19–23,73), exact insert above then offline and budget lines. Cover URL https://one.ts.net/surface#review/a%20b%2Bc with false and missing flag, local http://localhost:7123/surface#review/w223d true, old CLI missing review, null and empty even with true. No invented link or instruction. Restore :35 fake with local URL/true before status checks. For exit 10/11/126/127 use the FAKE_CODE fake, use stdout {} with exit 0 for invalid response. Pin exact exit-11 output `World context unavailable: session invalid or expired; ask the operator to mint a new session.\n`. Also assert the other failure lines verbatim (C/hosts_awareness.go:96–104, JSON context_failures). Check status `World · w223d · 1h1m · ok │ quota-input\n`, cached on failure, one 0600 file, only episode,secondsLeft,cachedAt,health and no link or credential (C/hosts_awareness.go:116–151, test:91–109).

**AC5** A regenerated script calling an older successful whoami sees missing fields, so show the unavailable line. Previously generated scripts need refresh (C/hosts_awareness.go:26–37,92–113, service_upgrade.go:60–85,338). Keep static rules and host wiring (C/hosts_awareness.go:68–73,159–170,201–206,230). `TestHostsAwarenessOfflineBoundary` requires world-context path on all four generated recipients, `TestHostAwarenessHooks` exact Claude command (C/hosts_awareness_test.go:160–210, hosts_hooks_test.go:45–49). `TestHostsAwarenessCallsTheInitBinary` pins missing CLI, `TestHostsInitWritesEveryFile` checks generated count, modes and digests (C/hosts_awareness_test.go:129–157, hosts_test.go:73–90). Regenerate only in scratch via hosts init (C/hosts.go:122–128).

**AC6** After C/episode_launch_text.go:87 and Y/trial.py:222 before sandbox, only inside the same nonempty episode condition as the header, append the same insert (including LF). Go recheck `if ep, _ := me["episode"].(string); ep != ""`, use `u, _ := me["review"].(string)` and `me["review_local"] == true`, never str on null. Python recheck `if isinstance(me, dict) and me.get("episode"):` then use `u = me.get("review") or ""` and `me.get("review_local") is True`. Keep token check last, no trailing LF on budget line. Leave argv, staged agy rules and SHA computation unchanged (C/episode_launch.go:479,489,564, mcp_stdio.go:460–468, operator_launch.go:134–146, Y/trial.py:290–292).
- In Y/testdata/launch_vectors.json insert immediately after `why <entry>\n`. At :31 base-and-grants add session_self.review `https://one.ts.net:8453/surface#review/ep9` and Review line plus instruction. At :61 dirty add `http://localhost:7123/surface#review/ep9` and review_local true with marked line plus instruction. At :73 git-error leave missing, :82 minimal-episode add review null, clone minimal before unauthorized as empty-review with review "" and review_local true. All three get unavailable + LF only. Leave :88 unauthorized and :91–110 prompts byte-identical. Set :112 context to first expected and :113 value to `json.dumps(context, ensure_ascii=True)`. Copy exact values from JSON launch_vectors, preserving unrelated formatting. In C/episode_launch_text_test.go:40–56 and Y/test_trial.py:254–282 require six rows and developer context equals first expected. `TestLaunchSharedVectors` and `Argv.test_launch_shared_vectors` compare all bytes, prompts and encoding (Python replaces only fixture address). Keep `TestLaunchArgvFloorGoldens`, `Argv.test_world_context_text_matches_hosts_init` and `Argv.test_world_context_reaches_codex_and_claude`.

**AC3 docs** In docs/QUICKSTART.md after :177 point to the §9 ep1 mint (:925–926) and server, then show `export WORLD_SESSION=$(cat /tmp/se-session)` as at :1026. With that session add fenced `ailang-worldd --addr http://127.0.0.1:7644 whoami`. In TestWhoami extract this unique line, require exact spelling and execute strings.Fields(line)[1:] via run against selfTransport with synthetic session and local response, verify Review bytes. Keep service section and §§0/9,19,20 intact (C/{quickstart_service_test.go:15–44,quickstart_attended_test.go:30–61,quickstart_verbs_test.go:15–55,quickstart_finish_surface_test.go:17–50}). Sync W/reference/cli.md:653–669 help and output, W/reference/http-api.md:238–250 both fields and omission, W/guides/agents-through-world.md:152–164,185–196 context and whoami. Use http://localhost:47330/surface#review/ep1 with marker, instruction only in context. Explain first public origin, local scope, unavailable, refresh, final message and missing evidence.

Allocation (additions/deletions) · session_self.go +23/-0, surface_approve.go +9/-4, session_self_test.go +61/-0, whoami.go +11/-1, whoami_test.go +30/-0, hosts_awareness.go +6/-0, hosts_awareness_test.go +30/-2, episode_launch_text.go +8/-0, episode_launch_text_test.go +2/-1, trial.py +7/-0, test_trial.py +2/-0, launch_vectors.json +14/-6, review-hash-vectors.json +1/-0, app_test.go +6/-0, QUICKSTART.md +5/-0, cli.md +3/-0, http-api.md +3/-1, agents-through-world.md +4/-0.

Run A B C D E F I J L P Q U V, controller T. Keep the report and panel unchanged.

|Mutant|Exact edit in indicated file|Single killing test and assertion|
|---|---|---|
|first-origin-lost|session_self.go · Range over origins[min(1,len(origins)):]|TestEpisodeReviewURL · public alone|
|last-origin|session_self.go · Iterate origins from len(origins)-1 down to 0|TestEpisodeReviewURL · first of two|
|localhost-wins|session_self.go · Replace host != "localhost" with host != ""|TestEpisodeReviewURL · leading localhost|
|host-port-wins|session_self.go · Reverse listener and Host candidate order|TestEpisodeReviewURL · 7644 vs 9999|
|forwarded-origin|session_self.go · Return "https://" + X-Forwarded-Host + suffix,false before loop when header nonempty|TestEpisodeReviewURL · ignore spoof|
|ip-literal-origin|session_self.go · Replace local localhost with 127.0.0.1|TestEpisodeReviewURL · localhost URL|
|no-port-invented|session_self.go · Change final empty return to "http://localhost:7644"+suffix,true|TestEpisodeReviewURL · no port|
|local-flag-lost|session_self.go · Change local return bool to false|TestEpisodeReviewURL · true|
|port-overflow|session_self.go · ParseUint bitSize 16 → 32|TestEpisodeReviewURL · 65536 rejected|
|raw-fragment|session_self.go · Set suffix := "/surface#review/"+episode and remove unused imports|TestEpisodeReviewURL · escaped row|
|go-js-codec-drift|session_self.go · Replace "%20" replacement with "+"|TestEpisodeReviewURL · space|
|plus-as-space|review-hash-vectors.json · Change %2B in second fragment to %20|TestSurfaceAppPure · decoded plus|
|approval-port-drift|surface_approve.go · Insert port = "9999" before surfaceOrigins call|TestEpisodeReviewURLMatchesApprovalLocalPort · approval prefix|
|wrong-episode|session_self.go · Pass "other" instead of b.EpisodeID to URL builder|TestSessionSelf · mine|
|no-calls-no-link|session_self.go · Wrap both assignments in if known|TestSessionSelf · zero|
|token-query|session_self.go · After assignment append "?token=sentinel" to body.Review|TestSessionSelf · literal URL|
|approval-href|session_self.go · Change suffix prefix to "/surface/approve/"|TestSessionSelf · review URL|
|rewrite-self-address|session_self.go · Set addr := "http://localhost:47330"|TestSessionSelf · raw addr|
|json-drop-review|whoami.go · Clear self.Review just before Encode|TestWhoami · public JSON|
|json-drop-local|whoami.go · Clear self.ReviewLocal just before Encode|TestWhoami · local JSON|
|text-drop-review|whoami.go · Change text prefix Review: to Link:|TestWhoami · text bytes|
|whoami-local-unmarked|whoami.go · Set self.ReviewLocal=false only in text arm|TestWhoami · local suffix|
|old-daemon-synthesised|whoami.go · Replace unavailable text with "Review: "+self.Surface in text branch|TestWhoami · missing|
|guide-drift|QUICKSTART.md · Change new whoami command to whoami --bad|TestWhoami · exact command|
|ignore-review|hosts_awareness.go · Read .missing instead of .review|TestWorldContextAndStatusline · public|
|jq-null|hosts_awareness.go · Remove // "" from review binding|TestWorldContextAndStatusline · null|
|context-synthesised|hosts_awareness.go · Use .addr instead of "" as jq fallback|TestWorldContextAndStatusline · old CLI|
|local-unmarked|hosts_awareness.go · Replace .review_local == true with false|TestWorldContextAndStatusline · marked line|
|instruction-without-link|hosts_awareness.go · Emit instruction after unavailable too|TestWorldContextAndStatusline · empty|
|instruction-drops-marker|hosts_awareness.go · Delete ", including the marker if present,"|TestWorldContextAndStatusline · instruction bytes|
|no-final-instruction|hosts_awareness.go · Delete jq comma and instruction|TestWorldContextAndStatusline · public pair|
|cache-review|hosts_awareness.go · Add review:.review to :134 whitelist|TestWorldContextAndStatusline · four keys|
|skip-codex-context|hosts_awareness.go · At :161 replace shellQuote(context) with shellQuote("true")|TestHostsAwarenessOfflineBoundary · codex path|
|skip-pi-context|hosts_awareness.go · Replace shellQuote(context) with shellQuote("true") at :165|TestHostsAwarenessOfflineBoundary · pi path|
|skip-agy-context|hosts_awareness.go · Replace shellQuote(context) with shellQuote("true") at :230|TestHostsAwarenessOfflineBoundary · agy path|
|skip-claude-context|hosts_awareness.go · At :70 append " --bad" to shellQuote(context)|TestHostAwarenessHooks · Claude command|
|headless-bare-link|episode_launch_text.go · Overwrite nonempty u with base+"/surface"|TestLaunchSharedVectors · base-and-grants|
|trial-bare-link|trial.py · Overwrite nonempty u with base+"/surface"|Argv.test_launch_shared_vectors · base-and-grants|
|launch-local-unmarked|episode_launch_text.go · Replace me["review_local"] == true by false|TestLaunchSharedVectors · dirty|
|trial-local-unmarked|trial.py · Replace local condition with False|Argv.test_launch_shared_vectors · dirty|
|launch-synthesised|episode_launch_text.go · After extraction set empty u to base+"/surface"|TestLaunchSharedVectors · git-error|
|trial-synthesised|trial.py · Replace or "" with or base+"/surface"|Argv.test_launch_shared_vectors · minimal|
|launch-instruction-without-link|episode_launch_text.go · Append instruction + LF to unavailable|TestLaunchSharedVectors · empty-review|
|trial-instruction-without-link|trial.py · Append instruction + LF to unavailable|Argv.test_launch_shared_vectors · empty-review|
|launch-no-session|episode_launch_text.go · Change only insert guard to ep != "-"|TestLaunchSharedVectors · unauthorized|
|trial-no-session|trial.py · Before token check append unavailable on me is None|Argv.test_launch_shared_vectors · unauthorized|

## M2 · Report and Herdr · +181 −30 = 211

**AC7** Append the M1 fields with identical tags after ExecCache in D/episode_report.go:78. In handleEpisodeReport leave validation → deadline → read → timeout → error → !found intact. Before :887 and only in D/surface_verb.go:109 case asJSON after admission, length, read, errors and !found, assign `rep.Review, rep.ReviewLocal = episodeReviewURL(d.cfg.SurfaceOrigins, r, episode)`. Keep world/episode-report/v1, builder, text and compact JSON+LF (D/episode_report.go:48,905–924, handlers.go:131–135, surface_verb.go:105–117). In D/surface_verb_test.go:179 add only `"cfg": true` to exact selector map, preserve import and route checks.
- D/episode_report_test.go `TestEpisodeReportRESTRoute` keep :302–342 including no-port DeepEqual. Add recorder GET ep-a with Host 127.0.0.1:7123 and nil config then public config. Require 200, exact http://localhost:7123/surface#review/ep-a and true or https://one.ts.net:8453/surface#review/ep-a and absent flag, delete just the two checked keys and DeepEqual to wantAny. Require omission by membership in original, reset config before other arms. In C/verb_report_e2e_test.go:86 set `SurfaceOrigins: []string{"https://one.ts.net:8453"}`. `TestVerbRouteReportIsTheCLIs` require literal public review tail for w1 and w2 and absent review_local, preserve byte equality, text and stderr. In D/surface_verb_outcomes_test.go:72 `TestSurfaceVerbOutcomes` pin inner suffix `,"review":"http://localhost:7644/surface#review/w1","review_local":true}\n`. Run G once, inspect N/testdata/verb-route.golden.json:11 only (nested json string for episode report w1 --json), then D without update. Replay `TestSurfaceAppVerbs`, all three pin tests and both operator parity controls (N/app_verb_test.go:29,99–104, N/app_pins_test.go:33,73,92,112).

**AC8** Create `cmd/ailang-worldd/testdata/episode-report-no-calls.txt` as exactly this line plus LF. In C/episode_report_test.go add `TestEpisodeReportPanelDiagnostic(t *testing.T)` with comment naming world-panel. Read testdata file, use memoryDaemon (C/episode_finish_test.go:29–37), require GET /v1/episodes/ep20/report and return 404 `{"error":{"class":"NotFound"}}`. Call reportOnce(t.Context(), c, reportOpts{episode:"ep20", json:true}, &out, &errw), assert exitUsage, zero stdout, exact file bytes on stderr. Repeat with HTTP 500 requiring same exit, empty stdout and distinct nonempty diagnostic. Add after C/episode_report.go:38 in help `                Includes review when available and review_local for local links.` and pin via `TestEpisodeReportUsage` (:71–84 of test). Correct :46 to `Exit 1 for a missing report (without --follow).`
```text
ailang-worldd episode report: episode ep20 has no committed calls
```

**AC9** H/bin/world-panel and H/test/run.sh are /bin/sh with set -u (:1–13 and :1–10). Stay POSIX including macOS Bash 3.2 (S), no arrays, process substitution, PIPESTATUS, readarray or pipefail. Replace panel :57–58 comment to describe supplied review and bare fallback, retain SURFACE. At start of frame() set `S_URL=$SURFACE S_MARK= S_REASON=`. In report() after CALLS=- and LOWEST=- replace :126 with this block. Capture stdout only on success, compare failure stderr with LF via cmp, discard both failure streams. If mktemp fails still call once and use generic failure on nonzero. Keep :127–132. Never feed an error stream to jq.
```sh
  REVIEW= LOCAL_MARK= REASON='review link unavailable: report failed'
  _err=$(mktemp "${TMPDIR:-/tmp}/world-report.XXXXXX") || _err=/dev/null
  if _rep=$("$WORLDD" --addr "$WORLD_ADDR" episode report "$1" --json </dev/null 2>"$_err"); then
    REVIEW=$(printf '%s' "$_rep" | jq -r '.review // ""' 2>/dev/null)
    if [ -n "$REVIEW" ]; then
      REASON=
      if printf '%s' "$_rep" | jq -e '.review_local == true' >/dev/null 2>&1; then
        LOCAL_MARK=' (opens on the World machine only; no public --surface-origin is configured)'
      fi
    else
      REASON='review link unavailable: daemon supplied no link (it may be too old)'
    fi
  else
    if printf 'ailang-worldd episode report: episode %s has no committed calls\n' "$1" | cmp -s - "$_err"; then
      REASON='review link unavailable: no recorded calls yet'
    fi
    _rep=
  fi
  [ "$_err" = /dev/null ] || rm -f "$_err"
  [ -n "$_rep" ] || return 0
```
Keep :174 the only call, in the here-doc loop including exited rows. Immediately after it use
```sh
      if [ "$_i" -eq "$SEL" ]; then
        S_URL=${REVIEW:-$SURFACE} S_MARK=$LOCAL_MARK S_REASON=$REASON
      fi
```
At :194 print `printf 'surface: %s%s\n' "$S_URL" "$S_MARK"` and `[ -z "$S_REASON" ] || printf '%s\n' "$S_REASON"`. Preserve plain/fallback and empty frame text. In open_url() :217–229 pass just `"$S_URL"` to open and xdg-open. Use `surface: $S_URL$S_MARK (not opened: no terminal)`, `Opened $S_URL$S_MARK` and `surface: $S_URL$S_MARK (no open or xdg-open here: open it in a browser)`. Change only `o open surface` to `o open review or surface` in :201 and H/test/run.sh:808. Keep f and every key binding (:245–265,294–319).
- H/test/run.sh:60–65,116–120 export `FAKE_NO_CALLS="$HERE/../../../../cmd/ailang-worldd/testdata/episode-report-no-calls.txt"` before fake heredoc. Switch on `${FAKE_REPORT:-ok}`. Keep :118 counts/budgets by appending a %s member suffix before final brace. Pass the quoted suffix as the second printf value. Default ep20 public https://one.ts.net:8453/surface#review/ep20, ep21 local http://localhost:7123/surface#review/ep21 true. Emit stderr warning on success. Modes missing/null/empty omit review or set null/"" (include true on empty). For 404 and error emit misleading `{"review":"https://two.ts.net/surface#review/wrong","total_calls":999}` on stdout, exit 1. Cat diagnostic file to stderr for 404 ep20, use same line with ep20 changed to other for error. Use generic failure for ep21 in the two failure modes. Treat wrong-episode stderr as report failed. Unset modes after cases.
- `Herdr20` (existing case 20 :778–815) pin exact public line, footer, one report per episode via worldd.log, two total, 42 calls and 9 Ailang.Check despite warning. `Herdr21Selection` (:818–851) use panel_keys 'o\nj\no\nj\no\nj\no\nq\n' and compare ordered surface lines including no-terminal suffix. Eight frames (initial plus seven non-q), each episode eight reports, sixteen total. Frame URLs public twice, marked local twice, then no confined line. Four o results public, marked local, bare, bare. Bare is http://127.0.0.1:47330/surface. Keep revoke, why, f ep20, no token in output/argv/state. Check empty selection o bare with empty temporary ledgers after other checks.
- `Herdr21Degraded` for each exported mode missing/null/empty/404/error use panel_keys 'o\nq\n'. Compare all surface/reason lines exactly to bare, corresponding literal reason from block, bare with no-terminal suffix, bare, same reason. Check two frames, four calls (two each), failure counters stay dashes, successful old counters retained, no #review/, null, 999, diagnostic, warning or token in output. Use check/same with unique case labels, no secrets in diff (H/test/run.sh:35–45). `Herdr21Open` in case 21 must check both fake openers as detailed in JSON. Give the check labels these literal Herdr names.

**AC7–9 docs** Update H/README.md:117–126 and W/guides/agents-through-world.md:140–143 for selected link, o, local marker, f and three reasons. In W/reference/http-api.md:205–225 append local ep1 pair as in self, explain omission and correct 404. Sync W/reference/cli.md:729–755 to report help including --markdown. Use H/README.md:125 and docs/QUICKSTART.md:1064–1066 as runnable examples, test via Herdr20/21 and TestVerbRouteReportIsTheCLIs with scratch address. No live upgrade.

Allocation (additions/deletions) · host/daemon/episode_report.go +3/-0, host/daemon/episode_report_test.go +24/-0, surface_verb.go +1/-0, surface_verb_test.go +1/-1, surface_verb_outcomes_test.go +2/-1, verb-route.golden.json +1/-1, verb_report_e2e_test.go +6/-1, cmd/ailang-worldd/episode_report.go +2/-1, cmd/ailang-worldd/episode_report_test.go +19/-1, episode-report-no-calls.txt +1/-0, world-panel +38/-10, run.sh +67/-5, README.md +5/-4, cli.md +4/-2, http-api.md +4/-2, agents-through-world.md +3/-1.

Run A B C D E F H I J K L M N O P Q R S U V, controller T W Z. Run G first.

|Mutant|Exact edit in indicated file|Single killing test and assertion|
|---|---|---|
|report-omits-review|episode_report.go · Set rep.Review="" before writeJSON|TestEpisodeReportRESTRoute · public field|
|report-omits-local|episode_report.go · Set rep.ReviewLocal=false before writeJSON|TestEpisodeReportRESTRoute · local true|
|bar-omits-review|surface_verb.go · Set rep.Review="" before Encode|TestVerbRouteReportIsTheCLIs · public equality|
|bar-omits-local|surface_verb.go · Set rep.ReviewLocal=false before Encode|TestSurfaceVerbOutcomes · inner tail|
|selector-drift|surface_verb.go · Insert _ = d.workspace in asJSON|TestSurfaceVerbIsReadOnly · exact selector set|
|cli-diagnostic-reworded|episode_report.go · Replace "has no committed calls" by "has no calls" at :127|TestEpisodeReportPanelDiagnostic · stderr bytes|
|stale-row|world-panel · Change selected copy condition to _i equals 1|Herdr21Selection · j then o|
|open-bare|world-panel · Use $SURFACE in no-terminal say|Herdr21Selection · public o|
|opener-marked|world-panel · Pass "$S_URL$S_MARK" to open|Herdr21Open · single raw argv|
|panel-local-unmarked|world-panel · Set S_MARK= on selected copy|Herdr21Selection · local o|
|panel-synthesises-on-404|world-panel · Set REVIEW=$SURFACE#review/$1 inside cmp match|Herdr21Degraded · 404 bare|
|panel-synthesises-on-error|world-panel · Set REVIEW=$SURFACE#review/$1 in added cmp else|Herdr21Degraded · error bare|
|panel-old-daemon-synthesised|world-panel · Set REVIEW=$SURFACE#review/$1 in no-link branch|Herdr21Degraded · missing bare|
|panel-no-reason|world-panel · Clear S_REASON on selected copy|Herdr21Degraded · reason line|
|panel-404-as-error|world-panel · Replace no recorded calls yet with report failed|Herdr21Degraded · 404 reason|
|panel-error-as-404|world-panel · Initialize REASON to "review link unavailable: no recorded calls yet"|Herdr21Degraded · error reason|
|null-report|world-panel · Replace jq .review // "" by .review|Herdr21Degraded · null bare|
|extra-report|world-panel · Repeat report "$ep" at :174|Herdr20 · two calls|
|mixed-streams|world-panel · Replace 2>"$_err" with 2>&1|Herdr20 · warning spoils public link|
|failed-stdout|world-panel · Delete _rep= in failure arm|Herdr21Degraded · 999 rejected|

## Commands and untouched baseline

Use the environment below in a fresh subshell per leg, zsh or bash. Unset WORLD_UPDATE_VERB_GOLDEN in every fresh shell before starting. Run independent legs side by side, require named PASS with no skips, jq, Node and Python 3.11+. G writes only the golden, run it once in M2 before readers. Never leave WORLD_UPDATE_VERB_GOLDEN set. V covers test compilation. F must be silent. Controller owns full gates (CLAUDE.md:14–20).
For each row apply only the stated edit, run its kill_test, record that assertion and nonzero exit, reverse only the edit and rerun green. Build errors, wrong failures, skips, timeouts and static counts do not kill mutants. Keep fixtures and tests independent from production strings. Controller handles socket legs and their mutants on a capable runner. Hard limit 250 additions plus deletions including new files, tests, docs and formatting per milestone. No Git writes or attended actions.

```sh
export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN" GOPATH="$HOME/go" WORLD_EXEC_NODE="$(command -v node)" PYTHONDONTWRITEBYTECODE=1
iso=$(mktemp -d "$TMPDIR/plan598.XXXXXXXX") || exit 1
export AILANG_STATE_DIR="$iso/state" AILANG_CACHE_DIR="$iso/cache" HOME="$iso"
go test -count=1 -timeout 60s -v -run '^(TestSessionSelf|TestWhyHandlersReadNoMiddlewareState|TestEpisodeReportRESTRoute|TestSurfaceVerbOutcomes|TestSurfaceVerbIsReadOnly|TestSurfaceVerbRouteRegistered|TestSurfaceVerbBoundsAndErrors)$' ./host/daemon # D
go test -count=1 -timeout 60s -v -run '^(TestWhoami|TestWorldContextAndStatusline|TestHostsAwarenessCallsTheInitBinary|TestHostsAwarenessOfflineBoundary|TestHostAwarenessHooks|TestHostsInitWritesEveryFile|TestLaunchSharedVectors|TestLaunchArgvFloorGoldens|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartServiceSectionMatchesTheCLIHelp|TestEpisodeReportUsage|TestEpisodeReportTablePrintsEveryClass)$' ./cmd/ailang-worldd # C
go vet ./... # V
python3 -B -m unittest -v scripts.trial.test_trial.Argv.test_world_context_text_matches_hosts_init scripts.trial.test_trial.Argv.test_world_context_reaches_codex_and_claude scripts.trial.test_trial.Argv.test_floor_argv_is_unchanged # P
sh integrations/herdr/ailang-world/test/run.sh # H
go test -count=1 -timeout 60s -v -run '^(TestVerbRouteReportIsTheCLIs|TestEpisodeReportJSONAndTableLoopback|TestEpisodeReportFollowReprintsOnChangeLoopback)$' ./cmd/ailang-worldd # W
python3 -B -m unittest -v scripts.trial.test_trial.Argv.test_launch_shared_vectors scripts.trial.test_trial.Argv.test_world_context_from_session_self_and_without_it # T
WORLD_UPDATE_VERB_GOLDEN=1 go test -count=1 -timeout 60s -v -run '^TestSurfaceVerbOutcomes$' ./host/daemon # G
```
Execute one ID at a time per isolated leg, e.g. `jq -er .commands.J design_docs/planned/sprint_w-agent-episode-review-link.json | bash`. The block shows selected commands only. All IDs are in JSON. I replays trial offline. X and Y probe the proposed snippets alone.

Untouched 16d44f98, git --no-optional-locks status --short → empty. With the JSON environment and fresh isolation per leg, Go ok seconds A 0.271, B 0.568, C 6.996, D 1.372, E 0.802, J 0.623, K 0.356, L 0.404, N 1.013, O 0.302, Q 0.544, R 0.395. V and F silent exit 0. S exit 0, Bash 3.2.57. H printed 283 passed, 0 failed. P printed Ran 3 tests, OK with ResourceWarning at Y/test_trial.py:287. I printed 5 offline contexts + developer OK. Proposed snippets only, X printed 6 context cases OK and Y printed 7 panel cases OK. Isolated selectors on base also printed PASS for TestWhoami, TestHostAwarenessHooks, TestSurfaceVerbOutcomes, TestSurfaceAppPure, TestWorldContextAndStatusline, TestLaunchSharedVectors, TestSurfaceVerbIsReadOnly, TestSessionSelf, TestHostsAwarenessOfflineBoundary and TestEpisodeReportRESTRoute (commands in mutants).
UNINFORMATIVE UNDER SANDBOX, excluded T, W, Z (Y/test_trial.py:268,306, C/verb_report_e2e_test.go:90, C/episode_report_test.go:192,219, D/surface_operator_test.go:59–63), any socket, Chrome or sandbox-exec leg. No baseline for new U/M or update G. No Git-writing fixtures (D/session_git_test.go:20–46). Implementation, mutations, full CI, attended browser and rollout remain unverified.
