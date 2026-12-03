# w-agent-generated-projections (queue row 151: the agent's view) — r3

**Status:** **r3, iteration 481 loop-pick designer, measured at `c3a61895`** (queue row 151,
charter `design_docs/world-mission.md:6287`; D-WORLD-136 = A placed it on the loop track right
after row 274 M2: "launch (274 M2) → renderer (151) → app mode (276)"). It supersedes row 151's
parts of [`w-world-live-surface.md`](w-world-live-surface.md): D9, §4 row 151 and §6 151(a)–(e).
D1 (AG-UI carries events and A2UI is the payload, `D-WORLD-64`) still stands. This is not
quorum-reviewed: the controller runs the quorum on this revision. Nothing here waives a gate.

**Revisions.** r1, direction approved by Mark attended 2026-10-26 (*"yes lets update it"*),
recorded as **D-WORLD-92**. r2 (attended 2026-10-26, **D-WORLD-93**): §2a named agents,
thumbnails, acceptance 11–14, a separate build row. **r3 (this revision, unattended designer
iteration):** reconciles r2 with what merged since (PR #780 `447e1245`, #781 `6021fa32`, #782
`9add1191`, #785 `1fa399aa`, #797 `0e001301`, #798 `7a5f7efe`, #799 `f2149af6`), rules where
enforcement lives (§6), cuts row 151 into sprint-sized slices S1–S4 with a planner-ready S1,
answers §9 with defaults, pins A2UI v1.0 (stable since 2026-11-11, §8), renumbers §7 per slice
with killing mutations, and adds §10 Verification Log and §11 Quorum log.

## §0 What it is for (Mark, attended 2026-10-26)

> *"The purpose is really to give the AI agent a way to communicate what it's doing in a better
> way than just text, if it needs to."*

Three things follow from that sentence. Each is a rule in this design.

1. **It is communication.** A view tells the human what the agent is doing, has done or needs:
   its plan and where it is in it, a comparison, a number that matters, a result to look at, a
   question with options. It is not an app the agent builds, and it is not decoration.
2. **It is about the agent's work.** Every view belongs to one episode, and it is read in the
   front card of that episode's states, beside the inputs, what happened and the outputs that
   it describes.
3. **It is optional ("if it needs to").** Text stays the default. Most episodes will make no
   view, and that is quiet, not a gap: the front card shows one line, not an empty box.

## §1 What changes from D9 — and what landed since r2

| | D9 (2026-10-06) | r1/r2 | r3: what exists at `c3a61895` |
|---|---|---|---|
| purpose | "agents can build the view a human needs" | an agent explains its work when text isn't enough (§0) | unchanged |
| where it shows | the workbench, `/workbench?view=<ref>` | the front card; `/surface/static` for no-script | front card + in-card output tabs EXIST (N4a, PR #780/#781); a view row in Outputs is OWED (S4); static view render is OWED (S4) |
| catalog | 8 components | 15, grouped by purpose (§3) | the 15 + 4 App Mode input primitives are enforced CLIENT-side (`a2ui.js:12–40`, tests `a2ui_test.go:55–75`); the SERVER law is OWED (S1) |
| media | none | `media` via the outputs-only blob route | blob route EXISTS: `GET /surface/blob` (`daemon.go:1185`, PR #780); same-state check stays a verify-time law (S1/S2) |
| numbers | none | `chart`, bound or CLAIMED | client caps enforced (`a2ui.js:143–160`); server law OWED (S1) |
| updates | one committed view | versioned views, time navigation | UNBUILT: `propose_view` = 0 hits in code, `world/view/a2ui` = 0 hits outside design_docs (§10 V2/V3); S2 |
| A2UI version | v1.0 RC, "whatever is stable at pick time" | same rule; v0.9.1 production / v1.0 candidate on 2026-10-26 | **v1.0 is STABLE since 2026-11-11** (§10 V16): pin moves to v1.0 (§8) |
| renderer | — (stock) | r2 §6: the app renders a **server-verified render model** | `window.WorldA2UI` EXISTS client-side (PR #781; 1,289 lines + 1,509 css + 458 test) and enforces render rules in the browser; the server validator, the typed object, the render model and `propose_view` are OWED. Enforcement ruling: §6 |

## §2 When an agent should make a view

This guidance ships in World's own plugin (`plugins/ailang-world/`), where agents read it.
Unchanged from r2; nothing that landed since changes it.

**Make one when the text would be worse:** a plan with live state; a comparison; numbers that
matter; a result to look at; a question with options. **Don't make one** to restate the
summary, the files list or the checks, to decorate, or to report progress the steps already
show. **One view per purpose** (`plan`, `perf`): updating replaces what it shows; it never makes
a second copy.

## §2a Named agents: a set output, and a view that comes with the agent (r2; unchanged)

A named agent declares beside its prompt an **output schema** and a **view template** from §3's
catalog. The agent writes the record, World draws it; a custom UI is a composition, never code;
scores are attributed, never grades (a line is TESTED only when a recorded re-run backs it);
the header is World's; absent stays absent; templates are versioned with the agent and the
episode records their hash. The first templates are the mission loop's five roles (designer,
planner, executor, evaluator, quorum), from the files they already write; adapters over the
fleet-owned driver's outputs are **proposed** to the fleet, never applied from this repo.
Where they show: Outputs as Role reports. **§2a remains a separate build row** (r2 §8), filed
when Mark places it, off the 1.0 path; row 151 builds the catalog, validator and renderer that
§2a reuses (§6 slices), so §2a adds only the schema/template layer and install-time checks.

## §3 The catalog

World's catalog is a **closed, World-defined catalog over the A2UI v1.0 mechanism**: A2UI v1.0
says "The Basic Catalog is an optional, styleable reference catalog included for convenience …
Applications can style these components to match their own design system or **define custom
domain-specific catalogs**" (§10 V17). World uses exactly that mechanism, and closes it: a view
that uses anything outside the catalog is refused at verify time and never committed. Where a
World component shares the Basic Catalog's name and shape (`text`, `row`, `column`, `list`,
`table`, `card`, `chart`) it keeps the stock meaning; the rest are World domain components. The
mapping is therefore **not 1:1** with the stock Basic Catalog, by design.

| group | component | what it shows | World's rule |
|---|---|---|---|
| say | `text` | a sentence or paragraph | grounded prose (HUMAN-SURFACE P2): spans bound to objects are links; unbound text renders **CLAIMED** |
| arrange | `row`, `column` | layout only | no `modal` and no `tabs`: the card already has tabs, and a view never takes over the screen |
| structure | `list`, `table`, `card` | items, rows, a titled group | cells follow the `text` rule |
| progress | `checklist` | a plan: steps with a state (done, working, waiting, blocked) | a state bound to a real object shows that object's state; unbound states render CLAIMED |
| progress | `timeline` | events in order | each event is bound to a log entry, or is CLAIMED |
| numbers | `chart` | bar or line, at most 2 series and 200 points | data bound to objects or rendered CLAIMED; no free-form styling |
| results | `media` | an image, video or audio output | must name an output **of the same state**; served by the blob route (`daemon.go:1185`, PR #780); never a URL, never inline bytes |
| results | `output-link` | opens an output's tab (its diff or viewer) | must name an output of the same state |
| link | `object-link` | a link to any world object | must resolve at verify time (the `checkedEdge` contract) |
| link | `grade-badge` | an object's grade | renders the object's **real** grade; a grade value in the payload is unrepresentable |
| ask | `choice` | a question with options | becomes a decision packet; the answer goes through the decision path with its own authority check |
| ask | `action-button` | one proposed action | yields a transition proposal, never an effect |

**Not in the catalog, by design:** HTML, markdown with raw HTML, scripts, styles, external URLs,
`data:` URIs, images by URL; a `state-graph` (the timeline is World's own).

**App Mode's four input primitives** (`text-input`, `number-input`, `toggle`, `file-picker`)
are implemented and enforced client-side (`a2ui.js:29–34`, app-mode-only `a2ui.js:62–66`) and
belong to row 276's app faces; **an agent's view refuses them** (S1 law `agentComponentOk`;
`a2ui_test.go` asserts the refusal).

**Limits** (S1 laws; the client already carries the same numbers, `a2ui.js:36–42`): 64 KB of
payload and 200 components per view, nesting depth 16, at most 2 chart series and 200 chart
points, 8 named views per episode, one update per view per 5 s (coalescing is S4).

## §4 Lifecycle: a view moves with the work (unchanged; still unbuilt)

- **Propose:** the agent calls `propose_view(name, a2ui_messages)` on World's MCP projection.
  The view is a typed world object, `world/view/a2ui/<episode>/<name>`, committed through the
  normal propose → verify → commit path. A step with a trace, attributed to the agent's
  session, inside the session's budget.
- **Update:** `propose_view` with the same name commits a new version; the whole view is
  verified again. The front card at a state shows the view as it was at that state.
- **Live:** each commit emits AG-UI `CUSTOM world.view.a2ui` on the existing stream (row 148),
  and the app redraws the open tab without a reload.
- **Remove:** `deleteSurface` commits a tombstone; earlier versions stay in history.

Measured at `c3a61895`: none of this exists in code — `propose_view` and `world/view/a2ui` have
0 hits outside design_docs (§10 V2/V3). S2 builds it.

## §5 Where it shows (reconciled with N4a and row 207's landing)

- **No view** (the normal case): one quiet line at the top of Outputs, "From the agent · no
  view" (S4).
- **A view:** a row at the top of Outputs with title, kind and "updated hh:mm"; opens a tab
  (the in-card tab machinery exists, PR #780/#781: `app.js` `onOutputOpen` at `app.js:3800`);
  `f` maximises; URL `open=view:<name>` (S4).
- **A question** (`choice`): the row is marked "needs you", and the decision also appears
  wherever decisions do. Row 207's typed agent states have LANDED (PR #782, merge `9add1191`),
  so the "blocked until answered" wiring is now buildable, not blocked.
- **A thumbnail** (r2): drawn from the view's own data; the template says which component the
  thumbnail summarises; an ad-hoc view's thumbnail is its first component (S4).
- **No script:** `/surface/static` renders the same view server-side from the same verified
  model, `choice`/`action-button` disabled with "answer in the app". The route exists
  (`daemon.go:1174`) but renders the timeline/stack, not views — the view render is S4.

## §6 Build shape — reconciled, and the enforcement ruling

### §6.1 What #780/#781/#797–#799 already deliver

- **The renderer exists, client-side.** `window.WorldA2UI` (`host/surfacepage/app/a2ui.js`,
  1,289 lines; CSS 1,509; node-driven tests in `a2ui_test.go`, 458 lines) renders all 15
  catalog components plus the 4 App Mode input primitives, is wired into `app.js`
  (`app.js:3348, 3357, 3744`), and carries the App Mode World strip (name/version, live state
  from a 9-state set `a2ui.js:50`, Needs-you, Quit without stopping the episode).
- **The blob route exists.** `GET /surface/blob` (`daemon.go:1185`, PR #780) with a strict test
  suite (`surface_blob_test.go`); the client only accepts `/surface/blob` URLs
  (`a2ui.js:77–86, 124–141`).
- **Launch targets exist.** `GET /surface/apps.json` (`daemon.go:1210`, PR #797), the episode
  report carries `app` and `outputs[]` (`EpisodeReportV1 = "world/episode-report/v1"`,
  `episode_report.go:50`, `Outputs []ReportOutput` at `:57`, PR #798), and an episode-backed App
  Workspace opens from them (PR #799).
- **Rows 206/207 landed:** the Live tab (PR #785 `1fa399aa`) and typed agent states (PR #782
  `9add1191`).

### §6.2 What the browser renderer already enforces — and what it cannot

Read from `a2ui.js` and `a2ui_test.go` (lines in §10 V5/V6/V7):

**Already enforced in the browser:** the closed catalog and app-mode-only inputs
(`a2ui.js:12–40, 62–66`, refusal `:562`); the caps — 65,536 B payload, 200 components, depth 16,
2 series, 200 points (`:36–42, 175–189, 143–160`); `grade-badge` refuses a payload-supplied
grade/value and renders only host-supplied verified grades, else UNVERIFIED (`:199–201, 474–487`);
`object-link` renders REFUSED when `resolved === false` or absent from the supplied resolved set
(`:202–206, 471–473`); `media`/`output-link` only through safe worktree paths and the blob route
(`:68–86, 124–141, 445–465`); chart kind bar|line (`:143–160`); CLAIMED badges on unbound text,
checklist states, timeline events and chart data (`:94–96, 231–260, 422–442`); `esc()` on every
interpolation — no raw HTML, scripts, styles or URLs reach the DOM; `choice`/`action-button`
emit structured proposal/decision payloads (never effects), collecting App Mode inputs
(`:497–533, 639–672, 724–786`); the World strip is World-owned, not payload-owned (`:587–638`).

**What it cannot enforce (only the server can):**

1. **Whether an `object-link` actually resolves.** `resolveObjectCheck` returns `true` when the
   host supplies no resolved set (`a2ui.js:114–118`); the client has no store, so its answer is
   only as good as the `hostContext` it was handed — and that context is assembled client-side
   in `app.js` (`openAppWorkspace`, `app.js:3744` onward) from already-fetched JSON.
2. **What an object's real grade is.** `host.grades` is client-assembled; the anti-spoofing badge
   verifies against data, not against the world graph.
3. **Whether an output belongs to the same state.** `hostContext.outputs` is client-assembled.
4. **Admission.** `renderViewHTML`/`mountView` never refuse a view wholesale: an invalid
   component degrades to an inline REFUSED notice (`a2ui.js:98–104, 566–583, 694–713`), so a
   rule-breaking view still mounts as a wall of refusal notices. Only the server can refuse the
   **commit**, so the rule-breaking object never exists.
5. **Provenance.** The client mounts whatever JSON it is handed; it cannot know that the view
   was verified at commit time. That is the channel's job (S3: `view.json` served from the
   committed object).

### §6.3 Where enforcement lives (the r2 §6 ruling, revised)

r2 §6 said the app renders a *server-verified render model* "so World's rules are enforced
before anything reaches the page". #781 moved part of that enforcement into the browser. r3
rules: **the pure `.ail` law, mirrored in Go and applied at propose → verify → commit, is the
authority; the browser renderer is defence in depth.** Evidence: the browser's binding checks
are answers over client-supplied context (§6.2.1–§6.2.3), so they can only degrade a display,
never govern a transaction; and the browser's admission is degradation, not refusal (§6.2.4).
DESIGN §1's defining move — every subsystem is a projection over the typed world graph — puts
admission in the transaction, not in any projection. Defence in depth stays and stays
load-bearing: even if a page mounts a hand-built view, `esc()`, the blob-only media path, the
grade badge and the REFUSED notices contain the damage; the refusal-reason strings are shared
so the agent's retry and the human's screen read the same words. The render model (S3) remains
the product path precisely so the browser stops *assembling* bindings and starts *receiving*
verified ones.

### §6.4 The slices (dependency order; each ≤ ~1,500 changed lines incl. tests)

**S1 — the view law: `.ail` sketch + Go mirror + drift test (the pure validator).**
Laws (checked this iteration on the pinned v0.64.1: 13/13 contracts verified, 71 tests passed,
§10 V15): `agentComponentOk` (the 15; refuses App Mode inputs and everything else),
`payloadBytesOk` (0–65,536), `componentCountOk` (1–200), `chartKindOk`, `chartSeriesOk` (1–2),
`chartPointsOk` (0–200), `viewCountOk` (0–8 per episode), `nameLenOk` (1–32) + `nameByteOk`
(the appmanifest name-law shape: lowercase/digit, hyphen non-first), `gradeBadgeOk` (a grade
value in the payload is unrepresentable), `outputRefResolves(ref, outputs)` and
`objectRefResolves(ref, resolved)` — pure checks over SUPPLIED output/resolved-ref sets — and
`spanClaimed(bound, objectRef, resolved)` (CLAIMED marking). Landing shape (copying
`sketches/appmanifest.ail` + `host/appmanifest` + its drift test, §10 V11):
1. `design_docs/sketches/viewlaw.ail` (NEW): the 13 laws as exported pure functions with
   `requires`/`ensures` contracts and inline `tests [(in, exp)]` rows — non-recursive,
   first-order, per-element; the tree walk is Go's. ~155 lines.
2. `scripts/verify_ail.sh`: add `design_docs/sketches/viewlaw.ail` to `LEG1_MODULES`
   (`scripts/verify_ail.sh:178–193`), add its by-name contract entry to the per-module
   required-set table (the `appmanifest.ail` pattern at `:363–366`), and add the bounded
   `ailang test` leg for the sketch (the `:530–538` pattern).
3. `host/viewlaw/law.go` (NEW): Go mirrors of each law, same names and bounds, plus the pure
   walker `Validate(view, outputs []string, resolved []string) (problems []Problem,
   claimed map[string]bool, ok bool)` over already-decoded facts — per-component dispatch,
   count/depth caps, reason strings identical to the client's (`grade value in payload is
   unrepresentable`, `component "x" is not in World's closed catalog`, …) so S2's MCP refusals
   and the page render the same words. No effects, no store (S2).
4. `host/viewlaw/drift_test.go` (NEW): `sketchtest.Load` + `sketchtest.Replay` over every
   inline row through the same-named Go mirror, plus a catalog set-equality test
   (the `TestAllowedEffectsAreTheSketchList` pattern, `host/appmanifest/drift_test.go:91`).
5. `host/viewlaw/law_test.go` (NEW): walker unit tests with golden views and killing mutants.
Budget ≈ 750 changed lines. The law ratchet (`host/lawratchet`) is satisfied by construction:
the exported pure functions land in the same commit as their bound drift test (§10 V12).
Helpers: `std/list (contains)` exists in the pin (§10 V14); `ailang pkg search` was attempted
and the registry fetch failed (Forbidden, §10 V14) — **none**, because every helper the laws
need is stdlib (`std/list contains`, `std/string` lengths) and the laws are first-order
decisions over decoded facts; decoders stay Go (S2).

**S2 — the typed world object + propose → verify → commit + MCP `propose_view`.** The view
object `world/view/a2ui/<episode>/<name>` (typed like `world/episode-report/v1`, but committed
and versioned, not read-only); verify applies S1's `Validate` with the daemon-supplied output
set (the episode's resolved outputs, PR #798's `outputs[]`) and resolved-ref set (the store);
refusals return the validator's problems; `propose_view(name, a2ui_messages)` on the MCP
projection; update = new version of the same object; `deleteSurface` tombstone; the §2 plugin
guidance with two worked examples. Episode-scoped, inside the session's budget and trace.

**S3 — the render model + `GET /surface/view.json` + wiring #781's renderer to it.** The daemon
resolves bindings (object links, real grades, check/run states, outputs, CLAIMED flags —
`spanClaimed`) into a verified render model; `view.json?brane=&at=&name=` serves it from the
committed object; `app.js` stops assembling `hostContext` client-side for agent views and mounts
`WorldA2UI` from the served model (App Mode keeps its client context until row 276's own law
lands); the stock-A2UI interoperability fixture (acceptance A8) pins the Basic-Catalog subset
rendering in a stock v1.0 renderer.

**S4 — live, versions, static, thumbnails, quiet.** AG-UI `CUSTOM world.view.a2ui` per commit
and redraw of the open tab; the front card shows the version current at each state (time
navigation, P4); `/surface/static` renders the same view server-side, `choice`/`action-button`
disabled with "answer in the app"; the Outputs view row, thumbnail, "needs you" marking and
the one quiet line when there is no view; the 5 s update coalescing.

**Named agents (§2a) stay a separate row.**

## §7 Acceptance (renumbered; each item names the slice that closes it and the mutation that kills its test)

**S1** (the laws and mirrors are load-bearing; per coding-standards S6 each claim dies by mutation):

- **A1.** Every S1 law's `ensures` verifies on the pinned binary. *Mutant:* delete the
  `ensures` from `nameLenOk` — the by-name contract gate leg reds (a skipped obligation).
- **A2.** The Go catalog equals the sketch's catalog and the client's catalog. *Mutant:* add
  `"modal"` to the Go set — the set-equality drift test reds; *mutant:* remove `"text-input"`
  from the client's refusal list — the node harness reds (`a2ui_test.go` agent-mode row).
- **A3.** Every inline sketch row replays green through the same-named Go mirror. *Mutant:*
  change Go `nameLenOk`'s bound to 33 — `Replay` reds on the `(32, true)` row.
- **A4.** The walker refuses each §6.4 rule with the shared reason string: unknown component,
  each cap, grade in payload, `media`/`output-link` naming a non-output of the supplied set,
  unresolvable `object-link`. *Mutant:* delete the grade-refusal check in `Validate` — the
  payload-grade golden test reds.

**S2:**

- **A5.** A view with a dangling `object-link` is REFUSED AT COMMIT with the validator's
  reason. *Mutant:* pass an empty resolved set into verify — the refusal test reds.
- **A6.** A payload carrying a grade value is refused at commit (S1 law; *mutant as A4*).
- **A7.** `action-button` produces a proposal and `choice` a decision packet; neither produces
  an effect; exact budget/effect deltas are asserted. *Mutant:* make `propose_view` call a
  transition directly — the effect-delta test reds.
- **A8 (part).** `propose_view` refusals return the validator's problems verbatim. *Mutant:*
  swallow problems into a generic "invalid view" — the reason-equality test reds.

**S3:**

- **A9.** Unbound text, an unbound checklist state and unbound chart data each render CLAIMED
  from the served render model (flags from `spanClaimed`). *Mutant:* drop the claimed flags
  from `view.json` — the render test reds on the missing badge.
- **A10.** `media` naming a path that is not an output of the same state never renders (refused
  at commit in S2; here, `view.json` carries only blob URLs for resolved outputs and the page
  plays it under the strict CSP). *Mutant:* allow an absolute URL through the model — the
  blob-only assertion reds.
- **A11.** The same view renders in the app's tab and parses in a stock A2UI v1.0 renderer for
  the Basic-Catalog subset (a pinned fixture). *Mutant:* rename `text` to `paragraph` in the
  fixture — the stock renderer fixture reds.

**S4:**

- **A12.** A view updated three times has three versions; the front card at each state shows
  the version current at that state. *Mutant:* serve latest-instead-of-at-state — the
  per-state render test reds.
- **A13.** The same view renders in the app's tab and in `/surface/static` from the same
  verified model, with `choice`/`action-button` disabled. *Mutant:* enable the buttons in the
  static path — the static test reds.
- **A14.** An episode with no view shows the one quiet line and no empty box. *Mutant:*
  render an empty placeholder — the quiet-line test reds.
- **A15.** **An attended episode:** a real agent, given §2's guidance, makes a plan view on a
  task with several steps and keeps it current, and makes no view on a one-line fix.

**§2a (separate row; unchanged from r2):** A16 — a record failing its schema shows "no
report" with the validator's reason; A17 — an out-of-catalog template is refused at install;
A18 — an old state renders with its recorded template version; A19 — a role's score is
attributed and no object's grade changes.

## §8 Order and dependencies (updated)

- **The r2 needs are MET:** the blob route (row 188 N2d, PR #780, `daemon.go:1185`) and the
  tabbed front card (N4a, PR #780/#781) exist; row 274 M2 launch (`/surface/apps.json`,
  PR #797) and M3 (episode report with `outputs[]`, PR #798) exist; rows 206/207 landed (PR
  #785/#782). Row 151 S1 has no unmet dependency; S2 needs only S1; S3 needs S2 and the blob
  route; S4 needs S3.
- **Row 276 (App Mode) needs row 151**: its row text says "Needs: row 274 M2 (launch), row 151
  (renderer and validator)" (`world-mission.md:6287` block). S1+S2 close that need; S3/S4
  follow.
- **A2UI version: pin v1.0** (stable since 2026-11-11, §10 V16; r2's "v0.9.1 production /
  v1.0 candidate" datum was measured 2026-10-26 and is superseded). The catalog uses the v1.0
  custom-catalog mechanism (§3); the Basic-Catalog-named components keep stock semantics so a
  version bump is a mapping, and S3's fixture pins the exact stock subset (the full Basic
  Catalog enumeration is UNMEASURED here — the spec fetch elided it, §10 V17 — so S3 pins it
  as a fixture before the interoperability test is written).
- **Named agents (§2a) are a separate build row** (r2 §8 unchanged): right after row 151, off
  the 1.0 path.
- **Row 150's demo seed** may gain one agent view, unchanged.

## §9 Open questions — answered with defaults (the loop proceeds on the default; authority questions default NARROW)

1. **The caps (§3):** start with the measured numbers, now mirrored in the client
   (`a2ui.js:36–42`) and encoded as S1 laws. **Default: keep 64 KB / 200 / 16 / 2 / 200 / 8.**
   Revisit only with evidence from attended episodes (A15), not speculatively.
2. **Who may see a view:** **default: exactly those who can see the episode** (the narrower
   option — narrower than any surface-wide visibility; a view is about that episode's work and
   inherits only its audience). Enforcement rides the existing per-route approval gate that
   already fronts `/surface/*` reads (`daemon.go:1210`'s `approvalRoute`), plus S3's
   `view.json` being episode-scoped. A narrower-than-episode option is not recommended: it
   would hide the agent's communication from the very front card that explains the episode.
3. **`choice` with free text:** **default: options only — no "other" field.** Free text is an
   authority surface (the answer enters a decision packet with its own authority check); an
   open field widens what an agent can elicit. The human who needs to say something else says
   it the way they always do. Revisit with attended evidence.
4. **Old versions:** **default: keep every version** (they are small, capped, and P4 — "time
   is navigation" — requires the view as it stood at each state; pruning versions at states
   someone opened would make history depend on who looked). r2's default stands.
5. **Where a template lives (r2):** **default: beside the agent definition in its plugin.**
   r2 §2a rule 8 (the episode records the template hash so an old state renders with the
   template it ran with) requires template and agent to version together; a World registry
   would create a second install path and a second versioning story. Agents name their own
   plugin; World never needs a template namespace.
6. **Who may install a named agent with a template (r2):** **default: an approval like a
   grant's — the narrower option.** Installing a template installs UI a human will read and
   trust; the anti-spoofing stance (§3, P3) and D-WORLD-133's precedent (growing the catalog is
   a reviewed decision) both say template installation is approval-class, not mint-class.

## §10 Verification Log

Measured by the r3 designer at `c3a61895`, 2026-12-03. Commands trimmed to the load-bearing
lines; negative results carry a positive control from the same run.

| # | Claim | Command (cwd = repo root) | Observed (trimmed) |
|---|---|---|---|
| V1 | Worktree at the stated commit | `git rev-parse HEAD` | `c3a61895baf165f1f901eb96b192e6d30c53f4e6` |
| V2 | `propose_view` unbuilt in code | `git grep -n "propose_view" \| wc -l` + `git grep -l "propose_view"` | 9 hits, all in design_docs (`mockups/world-os-surface.dc.html`, this doc, `w-world-live-surface.md`, `w-world-os-surface.md`, `world-mission.md`). Positive control same run: `git grep -c "WorldA2UI" \| wc -l` → 3 files. |
| V3 | `world/view/a2ui` type unbuilt in code | `git grep -n "world/view/a2ui"` | 3 hits, all in design_docs (this doc, `w-world-live-surface.md`, `world-mission.md`) |
| V4 | Renderer locations | `git grep -l "WorldA2UI"` | `host/surfacepage/a2ui_test.go`, `host/surfacepage/app/a2ui.js`, `host/surfacepage/app/app.js` |
| V5 | Renderer/test/app sizes | `wc -l host/surfacepage/app/a2ui.js host/surfacepage/app/a2ui.css host/surfacepage/a2ui_test.go host/surfacepage/app/app.js` | 1289 / 1509 / 458 / 6322 |
| V6 | a2ui.js enforces the render rules (lines cited in §6.2) | `grep -n "function \|CLAIMED\|refus" host/surfacepage/app/a2ui.js` (then targeted reads) | catalog `:12–40`; LIMITS `:36–42`; VALID_LIVE_STATES `:50`; `esc :53`; `isAllowedType :62–66`; `isSafeWorktreePath :68`; `isSafeBlobURL :77`; CLAIMED badge `:94–96`; `refusedHTML :98–104`; **`resolveObjectCheck` returns true when the resolved set is absent `:114–118`**; `resolveOutputBlob :124–141`; `validateChartData :143–160`; `validateView :162–229`; text spans `:231–260`; `renderViewHTML :566–583`; strip `:587–638`; `buildProposal :639–672`; `mountView :694–786`; `mountAppMode :787`; refusals at `:327, 331, 334, 342, 438, 447, 463, 471, 479, 510, 562, 574, 577` |
| V7 | Client tests assert the rules | `read host/surfacepage/a2ui_test.go` | embed checks `:12–29`; node harness `:33–53`; 15+4 catalog asserts `:55–75`; refused-notice + no-script asserts `:78–88`; CLAIMED/escaping asserts `:90–105`; grade-spoof refusal `:107–113` |
| V8 | app.js assembles hostContext client-side | `grep -n "WorldA2UI" host/surfacepage/app/app.js` + read around `:3744` | hits `:3348, :3357, :3744`; `openAppWorkspace` builds `stripOpts`/`hostContext` from fetched data (`appWorkspaceRunsOf`, `recentPreviewWorktreeFiles`) |
| V9 | Blob/apps/static/report routes exist | `git grep -n '"/surface/blob\|/surface/apps.json\|/surface/static\|episode-report' -- 'host/*.go'` | `daemon.go:1174` (`GET /surface/static`), `daemon.go:1185` (`GET /surface/blob`), `daemon.go:1210` (`GET /surface/apps.json`, behind `approvalRoute`); `episode_report.go:50` `EpisodeReportV1 = "world/episode-report/v1"`, `:57` `Outputs []ReportOutput` |
| V10 | `view.json` absent from code | `git grep -l "view.json" -- 'host/**' 'world/**' 'cmd/**' 'packages/**' \| wc -l` | `count: 0`. Positive control same run: `git grep -c "apps.json" -- 'host/**'` → 4 files (`daemon.go:3`, `surface_apps.go:2`, `surface_apps_test.go:5`) |
| V11 | Law sketch + drift-test pattern | `ls design_docs/sketches/ host/appmanifest/`; read `host/appmanifest/drift_test.go`; `wc -l design_docs/sketches/appmanifest.ail` | `appmanifest.ail` 247 lines; `drift_test.go` mirrors map + `sketchtest.Load(t, sketchPath(), "sketches/appmanifest")` + `sketchtest.Replay(..., 122)` + `TestAllowedEffectsAreTheSketchList` (sketch↔Go set equality); helper `host/sketchtest/sketchtest.go` (`Load :39`, `Replay :107`) |
| V12 | Law ratchet exists | `ls host/lawratchet/` | `lawratchet.go`, `lawratchet_test.go` |
| V13 | Pinned binary | `~/.pinned-ailang/v0.64.1/ailang --version` | `AILANG v0.64.1`, `Commit: f43d12e`. Its `ailang prompt` was read before writing any `.ail` (the prompt file's own header prints "v0.16.20"; the binary is v0.64.1) |
| V14 | Helpers: stdlib vs registry | `ailang docs std/list` (pinned); `ailang pkg search json` / `pkg search set` | `contains[a](list[a], a) -> bool` exists in std/list (used by the binding laws). `pkg search` FAILED: `Error: search failed: failed to fetch registry index: Get "https://storage.googleapis.com/ailang-registry/index.json": Forbidden` — recorded; no registry helper is needed (S1 laws are first-order over stdlib) |
| V15 | The S1 sketch compiles, verifies and tests green on the pin | written to `design_docs/sketches/viewlaw.ail` (see deviation note), then: `ailang check sketches/viewlaw.ail` → `✓ No errors found!` rc=0; `ailang ai-check -strict sketches/viewlaw.ail` → `outcome: verified`, `errors: 0`, 13/13 contracts `verified` (`agentComponentOk, chartKindOk, chartPointsOk, chartSeriesOk, componentCountOk, gradeBadgeOk, nameByteOk, nameLenOk, objectRefResolves, outputRefResolves, payloadBytesOk, spanClaimed, viewCountOk`) — including the `contains`-over-lists binding laws; `ailang test sketches/viewlaw.ail` → `71 tests: 71 passed, 0 failed, 0 skipped`; file removed, `git status --porcelain` empty. **Deviation:** the mission's sanctioned scratch path `/tmp/w481-design/` was denied (`mkdir: Operation not permitted`, `touch: Operation not permitted`; the write tool fences writes to the worktree), so the scratch was created at the module-correct path inside the worktree, checked, and removed in the same session, leaving the tree clean. The full S1 sketch is reproducible from §6.4's law list; the executor writes it under its own branch, not from this log's transient file |
| V16 | A2UI 1.0 is stable | `web_fetch` google developers blog (A2UI 1.0 announcement) | "NOV. 11, 2026 … Today, we're releasing A2UI 1.0, the first stable version of our open protocol for generative UI … open-source renderer SDKs for the web, Android, and iOS" |
| V17 | v1.0 custom-catalog mechanism; mapping not 1:1 | `web_fetch` a2ui.org v1.0 basic catalog guide | "The Basic Catalog is an optional, styleable reference catalog included for convenience. Applications can style these components to match their own design system or **define custom domain-specific catalogs**"; UAX #31 identifier rule; renderer SDK `@a2ui/web_core` exists. **UNMEASURED:** the full stock Basic Catalog component enumeration (the 58 KB fetch was elided by this session's output monitor before the component list; no negative control applies) — S3 pins it as a fixture |
| V18 | Row 151 charter text and D-WORLD-136 ordering | `grep -n "^151\. " design_docs/world-mission.md` | `world-mission.md:6287`: "[NEXT after row 274 M2 — moved ahead of rows 272/273 by D-WORLD-136 = A (attended 2026-11-28): A2UI is the UI layer for every World app (w-world-app-model §10); order launch (274 M2) → renderer (151) → app mode (row 276)]"; the item names the typed object, the closed catalog, `propose_view`, the `.ail` validator with contracts |
| V19 | w-world-app-model §10 makes A2UI the UI layer for every World app | read `design_docs/planned/w-world-app-model.md:185–199` | "A2UI becomes the UI layer for every World app, not only an agent's optional explainer. That is why row 151 (the renderer and validator) moves up (D-WORLD-136, §8). Its flexibility is composition, a closed catalog plus named templates … It deliberately cannot run code, which is what lets World validate, version, replay and protect every face." |
| V20 | HUMAN-SURFACE P2/P3 bind this row | read `design_docs/HUMAN-SURFACE.md:60–78` | P2: "every load-bearing noun MUST be a link to a typed world object … rendered distinctly"; P3: the PROVEN > TESTED > ATTESTED > CLAIMED gradient; "render an unavailable grade as UNSUPPORTED, not as a guessed grade" |
| V21 | PR merges for the landed work | `git log --oneline --all --grep="Merge pull request #<n>"` per PR | #780 `447e1245` (feat/surface-outputs-blob), #781 `6021fa32` (feat/a2ui-renderer-and-apps), #782 `9add1191` (feat/row207-agent-states), #785 `1fa399aa` (feat/row206-live-agent-tab), #797 `0e001301` (feat/row274-m2-app-launch), #798 `7a5f7efe` (feat/row274-m3-real-outputs), #799 `f2149af6` (feat/live-app-mode-workspace) |
| V22 | Gate wiring for a new sketch | `grep -n "LAW_SKETCHES\|LEG1_MODULES\|appmanifest" scripts/verify_ail.sh`; `sed -n '150–200p;530–538p'` | sketches are excluded from the world/ total; 8 law sketches carry by-name required sets (`:156–162`); `LEG1_MODULES` lists every sketch (`:178–193`); per-module entry pattern `:363–366`; bounded sketch-test leg pattern `:530–538`. S1 touches all three |
| V23 | Standards read before designing S1 | read `design_docs/coding-standards.md` (all), `DESIGN.md:27–49` (§1), `DESIGN.md:610–642` (§14) | S1–S8 as applied in §6/§7 (contracts-first, effects at the boundary, sketch-or-package answer, checked docs, fluency protocol, mutation discipline, honest gates); §1 "every other subsystem … is a projection over the same world graph" grounds §6.3's ruling |
| V24 | Row 207/206 status | `grep -n "^207\.\|^206\. " design_docs/world-mission.md` + V21 | both rows un-parked under D-WORLD-95 and their feature PRs merged (#782 typed states, #785 Live tab), so §5's "blocked until answered" wiring is buildable |

## §11 Quorum log

| seat | round | verdict | blocking findings | date |
|---|---|---|---|---|
| | | | | |

## Sources

- [google/A2UI](https://github.com/google/A2UI) and [A2UI 1.0 announcement](https://developers.googleblog.com/en/a2ui-10-build-delightful-fast-reliable-agentic-experiences/)
  (fetched 2026-12-03: **v1.0 stable, released 2026-11-11**; r2's 2026-10-26 datum — v0.9.1
  production / v1.0 candidate — is superseded)
- [A2UI v1.0 basic catalog implementation guide](https://a2ui.org/specification/v1.0-basic-catalog-implementation-guide/)
  (fetched 2026-12-03: optional Basic Catalog; custom domain-specific catalogs sanctioned)
- D9 and D1 in [`w-world-live-surface.md`](w-world-live-surface.md); P2 and P3 in
  [HUMAN-SURFACE.md](../HUMAN-SURFACE.md); §10–§14 in
  [`w-world-app-model.md`](w-world-app-model.md)
