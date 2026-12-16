# The website as a roadmap: every hedge becomes a row

**Status:** PLANNED r0, 2026-12-16 (attended). Rows 323–336. **D-WORLD-149 = A.**
**Asked:** Mark, 2026-12-16: *"we are looking to update the ailang world website with
screenshots, features and proof of value"*, then *"this will also serve as a roadmap on what we
need to do before the website copy has to do hedging. so if pi and agy are supported but not
measured, then they need to be"*, *"we also support ACP - thats any agent that supports it"* and
*"can you help add to the mission roadmap what features we should include"*.

## §0 Answer first

The public site (`website/`, served at `www.sunholo.com/ailang-world/`) is being rewritten around
World's thesis: trust for AI work through **observability, replay, rollback and self-repair**,
**explicit authority without containers**, **any agent through open protocols (ACP, MCP, A2A,
AG-UI)**, and the climb from language to kernel to agents to **World Apps**. The site is public
but not launched, so its first cut states the aspirations.

The rule for launch: **a claim appears at the grade its evidence earns** (the decision packet's
four grades: PROVEN, TESTED, ATTESTED, CLAIMED). Every place the copy would have to hedge is a
row below. When the row lands, the claim moves up a grade and the hedge comes off the page.

## §1 The claims, what hedges them today, and the row that removes the hedge

| Row | Claim the site wants | Hedge today (measured 2026-12-16) | Done when |
|---|---|---|---|
| 323 | Every claim on the site carries its evidence | Copy is hand-written; numbers drift (the homepage still said "ten coding tools" and rc.1) | §2's claims manifest exists, the homepage renders from it, and CI refuses an ungraded claim or a grade above its evidence |
| 324 | **Any ACP agent works with World** | `host/acp` (#948) and the launcher (#951) are tested against an in-process mock ACP server only. No recorded run of a real ACP agent. The `claude`/`codex` ACP defaults may need adapter binaries. **2026-12-16 self-heal A/B:** agy 1.5.32 over `acp --stdio` made zero World tool calls in both arms. `w-agent-client-protocol.md` still says "Slices 2–3 planned" | A conformance run with at least 3 real ACP agents, one of them with no World adapter; the confinement probe (the agent's own fs/terminal off, non-World permission requests refused) with a positive control outside World; a website ACP page; the design doc's status corrected |
| 325 | **Claude Code, Codex, pi, Antigravity and ACP agents do no worse than a shell** | Only Claude Code and Codex measured (2026-10-15 floor, 414 cells). All 23 tasks passed in both arms, so pass rate cannot discriminate. One model per agent, pre-v1.0.0 pins | The pre-registered floor run for pi, agy and one ACP-launched agent; a discriminating task set (the shell arm fails some tasks); a v1.0.0 re-run with a second model per agent. Failures published as the 10-09 and 10-14 runs were |
| 326 | **World answers "why" questions a shell cannot** | Row 114 qualified 3 of 7 walks (25–55 s vs 67–117 s) and the grep baseline answered all of them, so it shows speed, not unique answers (F-8) | A pre-registered unseeded set that includes questions with no shell answer (what the agent saw; which effect was denied and why), run unattended; most walks qualify |
| 327 | **Every episode replays bit for bit** | Pinned by goldens and epoch tests; no campaign number | A replay campaign over every committed episode in a window of the live store; "N of N byte-identical" with every failure listed |
| 328 | **Roll back anything; agents repair their own mistakes** | Checkpoint/restore/diff landed 2026-12-15 (#1024) and is unexercised in real episodes; roll-forward to a prior state root has no end-to-end demo; no self-repair metric. **2026-12-16 A/B** (`design_docs/verification/world-self-heal-ab-2026-12-16`, one run per cell): with checkpoint tools and the recipe in the prompt, Claude Code, Codex and pi restored in one call with 56–71% fewer workspace calls; unprompted use and repeats remain | A count of real restores; a scripted demo (commit a bad change, roll forward, the state root equals the earlier one); a recovery-rate metric: of episodes that hit a refusal or failed verification, the share that recovered without a human |
| 329 | **Agents choose World** | One testimony (`AN-AGENTS-CASE.md`, Claude, 2026-07-23), written before World was usable | The same question put to Claude Code, Codex, pi, agy and Gemini *after* each finishes a World episode; every answer published verbatim, negative ones included |
| 330 | **Safe authority without Docker** | `website/docs/security/residuals.md` lists "no memory or CPU limits, and no containers or VMs"; only `workspace-exec` runs under srt; the escape probe covers Codex only, n=3 | A cross-agent escape red-team (all row-324 agents, adversarial prompts, positive controls); a decision on wall/CPU/memory caps (build them, or state plainly that budgets bound cost and not resources); the security pages and site wording agree. Secrets: row 294 |
| 331 | **Agents build apps; apps run without agents** | One measured run (docparse: 22 s through an agent vs 0.17 s as an app action); AI actions do not run in World (row 286); registry publish is attended only | At least 3 apps timed app-vs-agent; one app built on another app; row 286's AI actions landed |
| 332 | **Live proof numbers** | The dogfood ledger stops 2026-10-30; "200 laws" mixes Z3-proved and test-bound laws | The site's numbers are generated from World's store and the law inventory at build time (`episode report`, `semantic_share.sh`): episodes, PRs from inside World, laws proved vs tested |
| 333 | **Screenshots of the real product** | Row 150's six shots cover only `/workbench` and were never captured; `/surface`, World.app, the herdr panel and the CLI have no marketing capture | A seeded demo store captured on `/surface` (desktop light and dark, composer, review/approve, Applications, phone Needs-you), World.app, the herdr panel and terminal shots of `why` and `episode report`, with captions in the row-150 style |

Existing rows the site also waits on: **196** (the mission loop's executors run as World
episodes, which earns "World is built in World"), **150** (release capture), **151** (A2UI;
v1.0.0), **269** (passkey approvals without a terminal) and **294** (credential egress proxy).

**Found while capturing (2026-12-16).** The first row-333 capture, from an isolated demo World with three real episodes, is live on the site: the captures are release assets fetched by `website/scripts/fetch-media.sh`, since `img/v1/` holds only the six attended shots. It found three Surface defects, filed as rows 334 (a terminal-started episode never shows a live lane), 335 (the phone toolbar wraps and clips) and 336 (`--apps-dir` cannot read the repo's own `apps/` layout). Row 333 stays open for World.app, the herdr panel and the phone view once 335 lands.

## §2 The claims manifest (row 323)

`website/claims.json`, one entry per sentence the site states as fact:

```json
{"id": "floor-claude", "text": "Claude Code did no worse inside World than with a shell",
 "grade": "TESTED", "evidence": "design_docs/verification/world-floor-final-2026-10-15/verdict.json",
 "row": 325, "aspiration": "Every supported agent does no worse than a shell"}
```

- `grade` is one of PROVEN, TESTED, ATTESTED, CLAIMED, plus ASPIRATION for a claim with no
  evidence yet (allowed only while the site is unlaunched).
- The homepage renders claim text and its grade badge from the manifest, so copy and evidence
  cannot drift apart.
- A `marketingcheck claims` subcommand (beside `marketingcheck docs`) refuses: a claim with no
  evidence path; an evidence path that does not exist; a grade above CLAIMED whose evidence file
  does not carry the cited number; any ASPIRATION once `launched: true` is set.
- Launch is the moment the last ASPIRATION is either earned or removed.

## §3 Non-goals

- No claim is softened to fit the evidence by rewording alone; the row exists so it can be earned.
- The site never shows a live view of a real store; every screenshot is from a seeded demo store.
- This doc does not reorder the queue; the tranche's position is recorded in the charter.
