# w-agent-generated-projections (queue row 151: the agent's view) — r4

> **PARKED needs-human-review on `D-WORLD-143` (iteration 481).** The r4 re-quorum blocked 3 of 3 present; one objection asks whether World commits a standard A2UI v1.0 payload or its own tree (`D-WORLD-64`). See §11. Nothing in this doc is built until Mark rules.

**Status:** **r4, iteration 481 loop-pick designer, measured at `da9892d6`** (queue row 151, charter
`design_docs/world-mission.md:6287`; D-WORLD-136 = A placed it on the loop track right after row
274 M2: "launch (274 M2) → renderer (151) → app mode (276)"). It supersedes row 151's parts of
[`w-world-live-surface.md`](w-world-live-surface.md): D9, §4 row 151 and §6 151(a)–(e). D1 (AG-UI
carries events and A2UI is the payload, `D-WORLD-64`) is CONTESTED by this revision's §3/§4 (see D-WORLD-143). This is not quorum-reviewed:
the controller runs the quorum on this revision. Nothing here waives a gate. Code claims: r3's
rows were measured at `c3a61895`; `da9892d6` is r3's doc commit (the only commit between), so r4
re-ran every NEW claim at `da9892d6` and left the r3 rows standing (§10).

**Revisions.** r1, direction approved by Mark attended 2026-10-26 (*"yes lets update it"*),
recorded as **D-WORLD-92**. r2 (attended 2026-10-26, **D-WORLD-93**): §2a named agents,
thumbnails, acceptance 11–14, a separate build row. r3 (unattended designer iteration):
reconciled with PRs #780/#781/#782/#785/#797–#799, ruled where enforcement lives (§6), cut S1–S4,
answered §9 with defaults, pinned A2UI v1.0. **r4 (this revision, unattended designer
iteration):** answers the r3 quorum (BLOCKED 3 of 3 present, `codex:gpt-6.2-astra` absent on
quota; §11) by replacing r3's asserted premises with measurements: the A2UI v1.0 Basic Catalog
and message envelope are now measured (§3, §4, §8; V25–V27) — r3's "seven components share the
Basic Catalog's name and shape" was **false as written** (no stock `Table`/`Chart`/`Timeline`/
`Checklist`), replaced by a measured mapping table and the custom-catalog ruling; the canonical
view object is ruled to be **World's nested tree** with the v1.0 envelope as an S3 projection
(§3/§4); §9.2's visibility answer is re-grounded on the measured `/surface/*` gate (a Host/Origin
allowlist, not an ACL; V29) with per-episode ACLs an explicit non-goal; S1 gains `depthOk` as
the 14th law, the client fail-closed fix and label alignment, a JS↔Go binding test, and a
verbatim Appendix A sketch re-verified on the pinned binary (V15); S2–S4 cite their measured
integration points (V30–V33); the A8/A11 renumbering leftover is fixed, unbound `timeline` events
join A10, and §7 is renumbered to match.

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

| | D9 (2026-10-06) | r1/r2 | r3/r4: what exists at `da9892d6` |
|---|---|---|---|
| purpose | "agents can build the view a human needs" | an agent explains its work when text isn't enough (§0) | unchanged |
| where it shows | the workbench, `/workbench?view=<ref>` | the front card; `/surface/static` for no-script | front card + in-card output tabs EXIST (N4a, PR #780/#781); a view row in Outputs is OWED (S4); static view render is OWED (S4) |
| catalog | 8 components | 15, grouped by purpose (§3) | the 15 + 4 App Mode input primitives are enforced CLIENT-side (`a2ui.js:16–34`, tests `a2ui_test.go:55–75`); the SERVER law is OWED (S1) |
| media | none | `media` via the outputs-only blob route | blob route EXISTS: `GET /surface/blob` (`daemon.go:1185`, PR #780); same-state check stays a verify-time law (S1/S2) |
| numbers | none | `chart`, bound or CLAIMED | client caps enforced (`a2ui.js:143–160`); server law OWED (S1) |
| updates | one committed view | versioned views, time navigation | UNBUILT: `propose_view` = 0 hits in code, `world/view/a2ui` = 0 hits outside design_docs (§10 V2/V3); S2 |
| A2UI version | v1.0 RC, "whatever is stable at pick time" | same rule; v0.9.1 production / v1.0 candidate on 2026-10-26 | **v1.0 is STABLE since 2026-11-11** (§10 V16); **v1.0's catalog and envelope are now MEASURED** (V25/V26), so §3's mapping, §4's argument shape and §8's pin no longer rest on an unmeasured premise |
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

World's catalog is a **custom A2UI v1.0 catalog** with its own `catalogId` (S2 mints it, in the
URI shape of the stock one). A2UI v1.0 explicitly sanctions exactly this: the stock Basic
Catalog is "an optional, styleable reference catalog included for convenience … Applications can
style these components to match their own design system or **define custom domain-specific
catalogs**" (V17), the stock catalog identifies itself by `catalogId`
(`https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json`, `protocolVersion: "1.0"`,
V25), and the v1.0 envelope carries the catalog's id in `createSurface.catalogId` (V26) — so a
custom catalog is a first-class v1.0 concept, not a divergence. World's catalog is **closed**: a
view that uses anything outside it is refused at verify time and never committed.

**The mapping to the stock Basic Catalog is now measured** (V25: exactly 18 stock components,
PascalCase — `AudioPlayer, Button, Card, CheckBox, ChoicePicker, Column, DateTimeInput, Divider,
Icon, Image, List, Modal, Row, Slider, Tabs, Text, TextField, Video`; **there is NO stock
`Table`, `Chart`, `Timeline` or `Checklist`** — r3's "seven components share the Basic Catalog's
name and shape" was false as written). Measured mapping:

| group | World component | stock v1.0 counterpart (V25) | what it shows | World's rule |
|---|---|---|---|---|
| say | `text` | **`Text`** (case change; stock props `text,variant,weight`) | a sentence or paragraph | grounded prose (HUMAN-SURFACE P2): spans bound to objects are links; unbound text renders **CLAIMED** |
| arrange | `row`, `column` | **`Row`, `Column`** (case change; stock props `children,align,justify`) | layout only | no `modal` and no `tabs`: the card already has tabs, and a view never takes over the screen |
| structure | `list`, `card` | **`List`, `Card`** (case change; `List{children,direction,align}`, `Card{child}`) | items, a titled group | cells follow the `text` rule |
| structure | `table` | **none — World domain component** (no stock Table) | rows and columns | cells follow the `text` rule |
| progress | `checklist` | **none — World domain component** (no stock Checklist) | a plan: steps with a state (done, working, waiting, blocked) | a state bound to a real object shows that object's state; unbound states render CLAIMED |
| progress | `timeline` | **none — World domain component** (no stock Timeline) | events in order | each event is bound to a log entry, or is CLAIMED |
| numbers | `chart` | **none — World domain component** (no stock Chart) | bar or line, at most 2 series and 200 points | data bound to objects or rendered CLAIMED; no free-form styling |
| results | `media` | **no direct counterpart — World domain component** (stock `Image{url,…}`/`Video{url,posterUrl}`/`AudioPlayer{url,…}` each take a `url`; World's committed object never carries one) | an image, video or audio output | must name an output **of the same state**; served by the blob route (`daemon.go:1185`, PR #780); never a URL in the payload, never inline bytes — the `/surface/blob` URL exists only in S3's render model |
| results | `output-link` | **none — World domain component** | opens an output's tab (its diff or viewer) | must name an output of the same state |
| link | `object-link` | **none — World domain component** | a link to any world object | must resolve at verify time (the `checkedEdge` contract, V32) |
| link | `grade-badge` | **none — World domain component** | an object's grade | renders the object's **real** grade; a grade value in the payload is unrepresentable |
| ask | `choice` | **`ChoicePicker`** (shape-mapped: stock props `label,options,value,variant,…`) | a question with options | becomes a decision packet (V33); the answer goes through the decision path with its own authority check — the stock `value` path is NOT World's |
| ask | `action-button` | **`Button`** (shape-mapped: stock props `action,child,variant`) | one proposed action | yields a transition proposal, never an effect — the stock `action` path is NOT World's |

So the **stock-mapped subset is five components with a case change** (`text`→`Text`, `row`→`Row`,
`column`→`Column`, `list`→`List`, `card`→`Card`); `choice`/`action-button` are shape-mapped to
`ChoicePicker`/`Button` but their action semantics are World's, so a stock renderer would wire
them wrongly — they are excluded from the stock interop fixture; `media` has stock counterparts
but only over the resolved render model (a URL), not the committed object. **The S3 interop
fixture pins exactly the five-component mapped subset** (A12).

**Canonical view object (decided, from V27):** World's canonical view object is **the nested
tree** — the kebab-case, `node.type`-keyed component tree that #781's renderer already walks
(`validateView` `a2ui.js:162`, `walk` at `:177`) and that S1's Go walker validates. The v1.0
envelope's flat `components` list (the `components` property of `createSurface`/`updateComponents`,
`ComponentsList`, V26) is a **projection target owned by S3** (§6.4 S3): the nested tree is what
is committed, versioned and verified; the flat list is how a mapped-subset view is handed to a
stock v1.0 renderer. World keeps its kebab-case names in its own catalog; the projection
case-maps for the fixture.

**Not in the catalog, by design:** HTML, markdown with raw HTML, scripts, styles, external URLs,
`data:` URIs, images by URL; a `state-graph` (the timeline is World's own).

**App Mode's four input primitives** (`text-input`, `number-input`, `toggle`, `file-picker`)
are implemented and enforced client-side (`a2ui.js:34–38`, app-mode-only `a2ui.js:62–66`) and
belong to row 276's app faces; **an agent's view refuses them** (S1 law `agentComponentOk`;
`a2ui_test.go` asserts the refusal).

**Limits** (S1 laws — **14 exported laws**, Appendix A; the client already carries the same
numbers, `a2ui.js:36–46`): 64 KB of payload, 1–200 components per view, nesting depth 1–16
(**`depthOk` is now an exported law** with drift rows, not just a Go-walker constant — the
client's `LIMITS.maxDepth: 16` is at `a2ui.js:46`), at most 2 chart series and 200 chart points,
8 named views per episode. **The 5 s update coalescing is an S4 behavior, not a law** (r3 listed
it under the S1 laws; it moves to S4's update path, where it belongs).

## §4 Lifecycle: a view moves with the work (revised: the argument shape is now exact)

- **Propose:** the agent calls `propose_view(name, view)` on World's MCP projection, where
  `view` is **World's nested component tree** — the canonical object (§3), the same kebab-case
  tree `validateView` walks (`a2ui.js:162`, V27). **It is not the A2UI v1.0 message envelope.**
  The envelope (V26) — `createSurface{surfaceId,catalogId,components,dataModel,metadata}`,
  `updateComponents{components,surfaceId}`, `updateDataModel{path?,value}`,
  `deleteSurface{surfaceId}`, each message carrying `version: "1.0"` — is a **projection target
  S3 owns** for stock-renderer interop; `updateDataModel` has no role for agent views (a new
  version is a new commit through the propose → verify → commit path, not a patch on a live
  surface). The view is a typed world object, `world/view/a2ui/<episode>/<name>`, committed
  through the normal propose → verify → commit path (V32; MCP admission and dispatch: V31). A
  step with a trace, attributed to the agent's session, inside the session's budget.
- **Update:** `propose_view` with the same name commits a new version; the whole view is
  verified again. The front card at a state shows the view as it was at that state.
- **Live:** each commit emits AG-UI `CUSTOM world.view.a2ui` on the existing stream (row 148).
  World's CUSTOM names are a closed table — today exactly `world.entry.committed`
  (`host/agui/agui.go:15–16`) — so `world.view.a2ui` is a new custom name with a new golden
  test (`agui_test.go:61` pins the closed table; V30).
- **Remove:** **`delete_view(name)` is its own small MCP tool** (a delete is an operation, not
  a payload): it commits a tombstone version through the same propose → verify → commit path;
  earlier versions stay in history. The A2UI `DeleteSurfaceMessage` (V26) is projected only in
  S3's interop fixture; a tombstoned view has no current version to project.

Measured at `da9892d6` (r3 §10 V2/V3 at `c3a61895`): none of this exists in code —
`propose_view` and `world/view/a2ui` have 0 hits outside design_docs. S2 builds it.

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

Read from `a2ui.js` and `a2ui_test.go` (r3 §10 V5/V6/V7; the load-bearing lines re-confirmed at
`da9892d6`, V27/V28):

**Already enforced in the browser:** the closed catalog and app-mode-only inputs
(`a2ui.js:16–34, 62–66`, refusal `:562`); the caps — 65,536 B payload, 200 components, depth 16,
2 series, 200 points (`:36–46, 175–189, 143–160`); `grade-badge` refuses a payload-supplied
grade/value and renders only host-supplied verified grades, else **`UNVERIFIED` at `a2ui.js:486`
— S1 aligns this label to `UNSUPPORTED`, per HUMAN-SURFACE P3 (`HUMAN-SURFACE.md:78`), V28**;
`object-link` renders REFUSED when `resolved === false` or absent from the supplied resolved set
(`:202–206, 471–473`); `media`/`output-link` only through safe worktree paths and the blob route
(`:68–86, 124–141, 445–465`); chart kind bar|line (`:143–160`); CLAIMED badges on unbound text,
checklist states, timeline events and chart data (`:94–96, 231–260, 422–442`); `esc()` on every
interpolation — no raw HTML, scripts, styles or URLs reach the DOM; `choice`/`action-button`
emit structured proposal/decision payloads (never effects), collecting App Mode inputs
(`:497–533, 639–672, 724–786`); the World strip is World-owned, not payload-owned (`:587–638`).

**What it cannot enforce (only the server can):**

1. **Whether an `object-link` actually resolves.** `resolveObjectCheck` returns `true` when the
   host supplies no resolved set (`a2ui.js:117`: `if (!resolved) return true;`) — a **fail-open
   fallback**. **S1 closes it in the client**: with no resolved set supplied, an object-link
   renders REFUSED (a refusal default, not a data path; App Mode keeps working by passing its
   client-assembled set explicitly, `app.js:3744` onward). That still does not make the client
   an authority — its answer is only as good as the `hostContext` it was handed, which is
   assembled client-side from already-fetched JSON. Only verify-at-commit is authority.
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

### §6.3 Where enforcement lives (the r2 §6 ruling, revised; unchanged by r4's measurements)

r2 §6 said the app renders a *server-verified render model* "so World's rules are enforced
before anything reaches the page". #781 moved part of that enforcement into the browser. r3
ruled: **the pure `.ail` law, mirrored in Go and applied at propose → verify → commit, is the
authority; the browser renderer is defence in depth.** Evidence: the browser's binding checks
are answers over client-supplied context (§6.2.1–§6.2.3), so they can only degrade a display,
never govern a transaction; and the browser's admission is degradation, not refusal (§6.2.4).
DESIGN §1's defining move — every subsystem is a projection over the typed world graph — puts
admission in the transaction, not in any projection. Defence in depth stays and stays
load-bearing: even if a page mounts a hand-built view, `esc()`, the blob-only media path, the
grade badge, the fail-closed object-link (S1) and the REFUSED notices contain the damage; the
refusal-reason strings are shared — and now **bound by a test** (S1's JS↔Go binding test, A2)
— so the agent's retry and the human's screen read the same words. The render model (S3) remains
the product path precisely so the browser stops *assembling* bindings and starts *receiving*
verified ones.

### §6.4 The slices (dependency order; each ≤ ~1,500 changed lines incl. tests)

**S1 — the view law: `.ail` sketch + Go mirror + drift test + the client's two hardenings
(the pure validator).** Laws (14; checked this iteration on the pinned v0.64.1, Appendix A +
V15: 14/14 contracts verified, 94 tests passed): `agentComponentOk` (the 15; refuses App Mode
inputs and everything else), `payloadBytesOk` (0–65,536), `componentCountOk` (1–200),
`depthOk` (**1–16, NEW as an exported law** — the client's `maxDepth: 16` was already
enforced at `a2ui.js:46, 189–190`; now the sketch states it and Go's walker applies it per
node), `chartKindOk`, `chartSeriesOk` (1–2), `chartPointsOk` (0–200), `viewCountOk` (0–8 per
episode), `nameLenOk` (1–32) + `nameByteOk` (the appmanifest name-law shape: lowercase/digit,
hyphen non-first), `gradeBadgeOk` (a grade value in the payload is unrepresentable),
`outputRefResolves(ref, outputs)` and `objectRefResolves(ref, resolved)` — pure checks over
SUPPLIED output/resolved-ref sets — and `spanClaimed(bound, objectRef, resolved)` (CLAIMED
marking). Landing shape (copying `sketches/appmanifest.ail` + `host/appmanifest` + its drift
test, V11):
1. `design_docs/sketches/viewlaw.ail` (NEW): the 14 laws as exported pure functions with
   `requires`/`ensures` contracts and inline `tests [(in, exp)]` rows — non-recursive,
   first-order, per-element; the tree walk is Go's. **The full sketch is Appendix A, verbatim,
   re-verified on the pin this iteration** (V15). ~185 lines.
2. `scripts/verify_ail.sh`: add `design_docs/sketches/viewlaw.ail` to `LEG1_MODULES`
   (`scripts/verify_ail.sh:177–193`), add its by-name contract entry to the per-module
   required-set table (the `appmanifest.ail` pattern at `:363–366`), and add the bounded
   `ailang test` leg for the sketch (the `:530–538` pattern).
3. `host/viewlaw/law.go` (NEW): Go mirrors of each law, same names and bounds, plus the pure
   walker `Validate(view, outputs []string, resolved []string) (problems []Problem,
   claimed map[string]bool, ok bool)` over already-decoded facts — per-component dispatch,
   count/depth caps (applying `depthOk`), reason strings identical to the client's
   (`grade value in payload is unrepresentable`, `component "x" is not in World's closed
   catalog`, …) so S2's MCP refusals and the page render the same words. No effects, no store
   (S2).
4. `host/viewlaw/drift_test.go` (NEW): `sketchtest.Load` + `sketchtest.Replay` over every
   inline row through the same-named Go mirror (94 rows, Appendix A), plus a catalog
   set-equality test (the `TestAllowedEffectsAreTheSketchList` pattern,
   `host/appmanifest/drift_test.go:91`).
5. `host/viewlaw/law_test.go` (NEW): walker unit tests with golden views and killing mutants.
6. `host/surfacepage/app/a2ui.js`: **fail closed and align the label** — `resolveObjectCheck`
   refuses (REFUSED) when no resolved set is supplied (currently `return true`, `a2ui.js:117`),
   and the missing-grade badge renders `UNSUPPORTED` (currently `UNVERIFIED`, `a2ui.js:486`),
   per HUMAN-SURFACE P3 (`HUMAN-SURFACE.md:78`). App Mode passes its client-assembled set
   explicitly (`app.js:3744` onward), so nothing regresses there.
7. `host/surfacepage/a2ui_test.go`: node-harness rows for the fail-closed REFUSED and the
   `UNSUPPORTED` label. Killing mutants: revert `:117` to `return true` — the REFUSED row
   reds; revert `:486` to `UNVERIFIED` — the label row reds.
8. `host/viewlaw/bind_test.go` (NEW): the **JS↔Go binding test** — extracts the catalog set
   and the refusal-reason strings from `a2ui.js` (node, printing them as JSON, the
   `a2ui_test.go` harness pattern) and asserts equality with `host/viewlaw`'s catalog set and
   reason strings (and therefore with the sketch, via the drift test's set-equality). *Killing
   mutant:* change one reason string in `a2ui.js` — the binding test reds.
Budget ≈ 900 changed lines (r3's ≈ 750, plus the two client hardenings, their harness rows and
the binding test; still ≤ ~1,500). The law ratchet (`host/lawratchet`) is satisfied by
construction: the exported pure functions land in the same commit as their bound drift test
(V12). Helpers: `std/list (contains)` and `std/string (length)` exist in the pin (V14) —
**none needed from the registry**: every helper the laws need is stdlib and the laws are
first-order decisions over decoded facts; decoders stay Go (S2).

**S2 — the typed world object + propose → verify → commit + MCP `propose_view`/`delete_view`.**
The view object `world/view/a2ui/<episode>/<name>` (typed like `world/episode-report/v1`, but
committed and versioned, not read-only); verify applies S1's `Validate` with the
daemon-supplied output set (the episode's resolved outputs, PR #798's `outputs[]`) and
resolved-ref set (the store); refusals return the validator's problems; the committed object is
the nested tree (§3). **Measured integration points** (V31–V33): MCP tools are declared as
transition entries with `id`, `title`, `description`, `transitionFnFile` and `inputSchema`
(the landed row 272/273 pattern: `packages/se-tools/transitions.json`, 17 tools, e.g.
`ailang-read`); the projection serves `tools/list` (`host/projection/mcp.go:66`, refusals at
`:78/:83`) and `tools/call` (`mcp.go:87`, refusals at `:115/:140`) through `allowedDescriptors`
admission against the session binding's grants, then `coord.Dispatch` with
`coordinator.Call{Surface: SurfaceMCP, EpisodeID: binding.EpisodeID, Grants: binding.Caps,
SkillID: id, …}` (`mcp.go:138`) — `propose_view` and `delete_view` ride exactly this path,
inside the session's budget and trace; object references resolve through the store at verify
time (the `checkedEdge` contract, `host/daemon/workbench.go:184`: stored = link, unstored =
UNAVAILABLE with its ref visible, store error = 5xx, never a silent miss); `choice` answers
enter the decision-packet law (row 172: `host/coordinator/decisionpacket.go` — its header names
the binding "C1 — Go mirrors of design_docs/sketches/decisionpacket.ail" and its drift test —
plus `design_docs/sketches/decisionpacket.ail` and `host/broker/decision_law.go`). The §2
plugin guidance with two worked examples. Episode-scoped, inside the session's budget and
trace.

**S3 — the render model + `GET /surface/view.json` behind `approvalRoute` + wiring #781's
renderer to it + the v1.0 projection.** The daemon resolves bindings (object links, real
grades, check/run states, outputs, CLAIMED flags — `spanClaimed`) into a verified render model
(media becomes a `/surface/blob` URL here — never in the committed object); `view.json?brane=&at=&name=`
serves it from the committed object; `app.js` stops assembling `hostContext` client-side for
agent views and mounts `WorldA2UI` from the served model (App Mode keeps its client context
until row 276's own law lands). **`view.json` goes behind `approvalRoute` like its wrapped
siblings** (20 of the 38 `GET /surface` routes are wrapped today, e.g. `apps.json` at
`daemon.go:1210`; the gate is `host/daemon/surface_approve.go:76–87` — a Host/Origin allowlist,
V29) with acceptance A13 and its killing mutant. **S3 owns the A2UI v1.0 projection:** the
nested tree → the v1.0 envelope's flat `components` list (V26: `ComponentsList`, minItems 1),
`createSurface{surfaceId, catalogId}` with World's custom `catalogId` for World's own renderer;
the **stock-A2UI interoperability fixture** (acceptance A12) pins the five-component mapped
subset (§3) rendering in a stock v1.0 renderer, with the stock Basic Catalog pinned as a fixture
file (the measured 18-component copy, V25, sha256 `d4ce11f8…`) and the stock `catalogId` in the
fixture's `createSurface`.

**S4 — live, versions, static, thumbnails, quiet, coalescing.** AG-UI `CUSTOM world.view.a2ui`
per commit — a **new custom name with a new golden test** (World's CUSTOM names are a closed
table, `host/agui/agui.go:15–16`; `EntryFrames` at `agui.go:96–97` frames `CUSTOM` with
`customNames[0]` today; `agui_test.go:61` pins the table — V30) — and redraw of the open tab;
the front card shows the version current at each state (time navigation, P4); `/surface/static`
renders the same view server-side, `choice`/`action-button` disabled with "answer in the app";
the Outputs view row, thumbnail, "needs you" marking and the one quiet line when there is no
view; **the 5 s update coalescing lives here** (S4's update path), not in the laws.

**Named agents (§2a) stay a separate row.**

## §7 Acceptance (renumbered in r4; each item names the slice that closes it and the mutation that kills its test)

**S1** (the laws and mirrors are load-bearing; per coding-standards S6 each claim dies by mutation):

- **A1.** Every S1 law's `ensures` verifies on the pinned binary (14/14, Appendix A, V15).
  *Mutant:* delete the `ensures` from `nameLenOk` — the by-name contract gate leg reds
  (a skipped obligation).
- **A2.** The Go catalog equals the sketch's catalog and the client's catalog, and the
  refusal-reason strings extracted from `a2ui.js` equal `host/viewlaw`'s. *Mutants:* add
  `"modal"` to the Go set — the set-equality drift test reds; remove `"text-input"` from the
  client's refusal list — the node harness reds; change one reason string in `a2ui.js` — the
  JS↔Go binding test reds.
- **A3.** Every inline sketch row (94) replays green through the same-named Go mirror.
  *Mutant:* change Go `nameLenOk`'s bound to 33 — `Replay` reds on the `(32, true)` row.
- **A4.** The walker refuses each §6.4 rule with the shared reason string: unknown component,
  each cap (including `depthOk` at depth 17), grade in payload, `media`/`output-link` naming a
  non-output of the supplied set, unresolvable `object-link`. *Mutant:* delete the
  grade-refusal check in `Validate` — the payload-grade golden test reds.
- **A5.** The client fails closed and speaks P3's word: an object-link with NO resolved set
  supplied renders REFUSED, and a missing grade renders `UNSUPPORTED`. *Mutants:* revert
  `a2ui.js:117` to `return true` — the node-harness REFUSED row reds; revert `:486` to
  `UNVERIFIED` — the label row reds.

**S2:**

- **A6.** A view with a dangling `object-link` is REFUSED AT COMMIT with the validator's
  reason. *Mutant:* pass an empty resolved set into verify — the refusal test reds.
- **A7.** A payload carrying a grade value is refused at commit (S1 law; *mutant as A4*).
- **A8.** `action-button` produces a proposal and `choice` a decision packet; neither produces
  an effect; exact budget/effect deltas are asserted. *Mutant:* make `propose_view` call a
  transition directly — the effect-delta test reds.
- **A9.** `propose_view` refusals return the validator's problems verbatim. *Mutant:* swallow
  problems into a generic "invalid view" — the reason-equality test reds.

**S3:**

- **A10.** Unbound text, an unbound checklist state, an unbound `timeline` event and unbound
  chart data each render CLAIMED from the served render model (flags from `spanClaimed`).
  *Mutant:* drop the claimed flags from `view.json` — the render test reds on the missing badge.
- **A11.** `media` naming a path that is not an output of the same state never renders (refused
  at commit in S2; here, `view.json` carries only blob URLs for resolved outputs and the page
  plays it under the strict CSP). *Mutant:* allow an absolute URL through the model — the
  blob-only assertion reds.
- **A12.** The same five-component mapped view (§3: `text/row/column/list/card`) renders in
  the app's tab from the served render model, and its S3 projection — nested tree → v1.0
  `ComponentsList`, names case-mapped, World-only properties (binding spans) flattened to
  stock-representable content, the stock `catalogId` — parses and renders in a stock A2UI v1.0
  renderer over the pinned stock-catalog fixture (V25). *Mutant:* rename `text` to
  `paragraph` in the fixture — the stock renderer fixture reds. (r3's A11 claimed the
  "Basic-Catalog subset" while asserting the whole 15 could parse; r4 tests only the measured
  mapped subset.)
- **A13.** `GET /surface/view.json` sits behind `approvalRoute` like its wrapped siblings: a
  request whose Host is outside the allowed origins is refused 421 MisdirectedRequest before
  the handler runs, and never reaches the render model. *Mutant:* drop the `approvalRoute`
  wrap — a misdirected-Host request is served; the 421 test reds.

**S4:**

- **A14.** A view updated three times has three versions; the front card at each state shows
  the version current at that state. *Mutant:* serve latest-instead-of-at-state — the
  per-state render test reds.
- **A15.** The same view renders in the app's tab and in `/surface/static` from the same
  verified model, with `choice`/`action-button` disabled. *Mutant:* enable the buttons in the
  static path — the static test reds.
- **A16.** An episode with no view shows the one quiet line and no empty box. *Mutant:*
  render an empty placeholder — the quiet-line test reds.
- **A17.** **An attended episode:** a real agent, given §2's guidance, makes a plan view on a
  task with several steps and keeps it current, and makes no view on a one-line fix.

**§2a (separate row; unchanged from r2):** A18 — a record failing its schema shows "no
report" with the validator's reason; A19 — an out-of-catalog template is refused at install;
A20 — an old state renders with its recorded template version; A21 — a role's score is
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
- **A2UI version: pin v1.0** (stable since 2026-11-11, V16; r2's "v0.9.1 production / v1.0
  candidate" datum was measured 2026-10-26 and is superseded). **The pin is no longer
  unmeasured:** the v1.0 Basic Catalog (18 components, PascalCase, no Table/Chart/Timeline/
  Checklist) and the v1.0 message envelope ($defs measured, V26) are pinned by content at
  google/A2UI `238bc7c2` (V25). World uses the v1.0 custom-catalog mechanism with its own
  `catalogId` (§3); the five stock-mapped components keep the stock display meaning — their
  stock props match (`Text{text,variant,weight}`, `Row/Column{children,align,justify}`,
  `List{children,direction,align}`, `Card{child}`, V25), and World's additions (binding spans
  on `text`) are flattened by the S3 projection for the stock fixture — so a stock-version bump
  is a case-mapped re-projection over a measured mapping. S3 pins the exact mapped subset and
  the stock catalog fixture before the interoperability test is written (A12).
- **Named agents (§2a) are a separate build row** (r2 §8 unchanged): right after row 151, off
  the 1.0 path.
- **Row 150's demo seed** may gain one agent view, unchanged.

## §9 Open questions — answered with defaults (the loop proceeds on the default; authority questions default NARROW)

1. **The caps (§3):** start with the measured numbers, mirrored in the client (`a2ui.js:36–46`)
   and encoded as S1's 14 laws. **Default: keep 64 KB / 200 / 16 / 2 / 200 / 8.** Revisit only
   with evidence from attended episodes (A17), not speculatively.
2. **Who may see a view — measured first (V29), then the default.** What fronts `/surface/*`
   today is **not an ACL**: `approvalRoute` (`host/daemon/surface_approve.go:76–87`) is a
   **Host/Origin allowlist** — a request whose Host is outside the allowed origins is refused
   `421 MisdirectedRequest` before the handler runs, and the handler receives the origin list
   for its own checks. Of the 38 `GET /surface` route registrations, **20 sit behind it and 18
   do not** — including `GET /surface/static` (`daemon.go:1174`), `GET /surface/file.json`
   (`:1184`) and `GET /surface/blob` (`:1185`), the three routes a view's render actually
   reads. And the daemon binds loopback only (`daemon.go:747–752`; `isLoopbackHost` at
   `:211`; allowed `127.0.0.1`, `::1`, `localhost`; **ships no override flag**). **World has no
   per-episode audience model on `/surface` — it is a single-operator loopback surface.** So
   the honest default: **a view's audience is whoever can reach the operator's loopback surface
   — the same audience the episode itself has today.** S3 adds `view.json` behind
   `approvalRoute` like its wrapped siblings (A13, with a killing mutant), so a view's own
   route carries the same gate `apps.json` (`daemon.go:1210`) already carries. **Explicit
   non-goal: per-episode ACLs** (an audience narrower than the loopback operator). No
   multi-user model exists in World; inventing one inside a render row would create a new
   authority system pretending to be a display feature. Revisit only if World grows a real
   multi-operator surface — as a charter decision, not a slice.
3. **`choice` with free text:** **default: options only — no "other" field.** Free text is an
   authority surface (the answer enters a decision packet with its own authority check, V33);
   an open field widens what an agent can elicit. The human who needs to say something else
   says it the way they always do. Revisit with attended evidence.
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

Measured by the r3 designer at `c3a61895` (rows V1–V24; `da9892d6`, the r3 doc commit, is the
only commit since) and by the r4 designer at `da9892d6` (V15 as re-run, V25–V34), 2026-12-03.
Commands trimmed to the load-bearing lines; negative results carry a positive control from the
same run.

| # | Claim | Command (cwd = repo root) | Observed (trimmed) |
|---|---|---|---|
| V1 | Worktree at the stated commit | `git rev-parse HEAD` | r3: `c3a61895baf165f1f901eb96b192e6d30c53f4e6`; r4: `da9892d622ad7243cb2de4a6c89bad6a0ece8f71` |
| V2 | `propose_view` unbuilt in code | `git grep -n "propose_view" \| wc -l` + `git grep -l "propose_view"` | 9 hits, all in design_docs (`mockups/world-os-surface.dc.html`, this doc, `w-world-live-surface.md`, `w-world-os-surface.md`, `world-mission.md`). Positive control same run: `git grep -c "WorldA2UI" \| wc -l` → 3 files. |
| V3 | `world/view/a2ui` type unbuilt in code | `git grep -n "world/view/a2ui"` | 3 hits, all in design_docs (this doc, `w-world-live-surface.md`, `world-mission.md`) |
| V4 | Renderer locations | `git grep -l "WorldA2UI"` | `host/surfacepage/a2ui_test.go`, `host/surfacepage/app/a2ui.js`, `host/surfacepage/app/app.js` |
| V5 | Renderer/test/app sizes | `wc -l host/surfacepage/app/a2ui.js host/surfacepage/app/a2ui.css host/surfacepage/a2ui_test.go host/surfacepage/app/app.js` | 1289 / 1509 / 458 / 6322 |
| V6 | a2ui.js enforces the render rules (lines cited in §6.2) | `grep -n "function \|CLAIMED\|refus" host/surfacepage/app/a2ui.js` (then targeted reads) | catalog `:16–34`; LIMITS `:36–46`; VALID_LIVE_STATES `:50`; `esc :53`; `isAllowedType :62–66`; `isSafeWorktreePath :68`; `isSafeBlobURL :77`; CLAIMED badge `:94–96`; `refusedHTML :98–104`; **`resolveObjectCheck` returns true when the resolved set is absent `:114–118` (`if (!resolved) return true;` at `:117`)**; `resolveOutputBlob :124–141`; `validateChartData :143–160`; `validateView :162–229` (nested `walk` at `:177`, `node.type` dispatch); text spans `:231–260`; `renderViewHTML :566–583`; strip `:587–638`; `buildProposal :639–672`; `mountView :694–786`; `mountAppMode :787`; depth refusal `:189–190, :333–334`; **missing-grade label `UNVERIFIED` at `:486`**; refusals at `:327, 331, 334, 342, 438, 447, 463, 471, 479, 510, 562, 574, 577` |
| V7 | Client tests assert the rules | `read host/surfacepage/a2ui_test.go` | embed checks `:12–29`; node harness `:33–53`; 15+4 catalog asserts `:55–75`; refused-notice + no-script asserts `:78–88`; CLAIMED/escaping asserts `:90–105`; grade-spoof refusal `:107–113` |
| V8 | app.js assembles hostContext client-side | `grep -n "WorldA2UI" host/surfacepage/app/app.js` + read around `:3744` | hits `:3348, :3357, :3744`; `openAppWorkspace` builds `stripOpts`/`hostContext` from fetched data (`appWorkspaceRunsOf`, `recentPreviewWorktreeFiles`) |
| V9 | Blob/apps/static/report routes exist | `git grep -n '"/surface/blob\|/surface/apps.json\|/surface/static\|episode-report' -- 'host/*.go'` | `daemon.go:1174` (`GET /surface/static`), `daemon.go:1185` (`GET /surface/blob`), `daemon.go:1210` (`GET /surface/apps.json`, behind `approvalRoute`); `episode_report.go:50` `EpisodeReportV1 = "world/episode-report/v1"`, `:57` `Outputs []ReportOutput` |
| V10 | `view.json` absent from code | `git grep -l "view.json" -- 'host/**' 'world/**' 'cmd/**' 'packages/**' \| wc -l` | `count: 0`. Positive control same run: `git grep -c "apps.json" -- 'host/**'` → 4 files (`daemon.go:3`, `surface_apps.go:2`, `surface_apps_test.go:5`) |
| V11 | Law sketch + drift-test pattern | `ls design_docs/sketches/ host/appmanifest/`; read `host/appmanifest/drift_test.go`; `wc -l design_docs/sketches/appmanifest.ail` | `appmanifest.ail` 247 lines; `drift_test.go` mirrors map + `sketchtest.Load(t, sketchPath(), "sketches/appmanifest")` + `sketchtest.Replay(..., 122)` + `TestAllowedEffectsAreTheSketchList` (sketch↔Go set equality); helper `host/sketchtest/sketchtest.go` (`Load :39`, `Replay :107`) |
| V12 | Law ratchet exists | `ls host/lawratchet/` | `lawratchet.go`, `lawratchet_test.go` |
| V13 | Pinned binary | `~/.pinned-ailang/v0.64.1/ailang --version` | `AILANG v0.64.1`, `Commit: f43d12e`. Its `ailang prompt` was read before writing any `.ail` (the prompt file's own header prints "v0.16.20"; the binary is v0.64.1); re-read by the r4 designer before Appendix A |
| V14 | Helpers: stdlib vs registry | `ailang docs std/list` (pinned); `ailang pkg search json` / `pkg search set` | `contains[a](list[a], a) -> bool` exists in std/list (used by the binding laws). `pkg search` FAILED: `Error: search failed: failed to fetch registry index: Get "https://storage.googleapis.com/ailang-registry/index.json": Forbidden` — recorded; no registry helper is needed (S1 laws are first-order over stdlib) |
| V15 | **The S1 sketch compiles, verifies and tests green on the pin — r4 re-run, path FIXED (r3 wrote the sketch under `design_docs/sketches/` but checked `sketches/viewlaw.ail`; r3's 71-test/13-law datum is superseded by the 14-law sketch below).** | Appendix A's verbatim text written to `design_docs/sketches/viewlaw.ail`, then (cwd = `design_docs`, so the module `sketches/viewlaw` matches the rel path — the `verify_ail.sh:14–26` base rule): `~/.pinned-ailang/v0.64.1/ailang check sketches/viewlaw.ail` → `✓ No errors found!` rc=0; `…ailang ai-check -strict sketches/viewlaw.ail` → `outcome: verified`, `obligations: 14`, `verified: 14`, `errors: 0` (contracts: agentComponentOk, chartKindOk, chartPointsOk, chartSeriesOk, componentCountOk, **depthOk**, gradeBadgeOk, nameByteOk, nameLenOk, objectRefResolves, outputRefResolves, payloadBytesOk, spanClaimed, viewCountOk); `…ailang test sketches/viewlaw.ail` → `94 tests: 94 passed, 0 failed, 0 skipped` rc=0. File removed again: `git status --porcelain \| wc -l` → 0. **Deviation (unchanged from r3):** scratch outside the worktree is denied by this environment (`touch /tmp/w481-design/x` → `Operation not permitted`), so the sketch was created at its module-correct path inside the worktree, gated, and removed in the same session. **The sketch text is Appendix A, verbatim — the executor starts from it.** |
| V16 | A2UI 1.0 is stable | `web_fetch` google developers blog (A2UI 1.0 announcement) | "NOV. 11, 2026 … Today, we're releasing A2UI 1.0, the first stable version of our open protocol for generative UI … open-source renderer SDKs for the web, Android, and iOS" |
| V17 | v1.0 custom-catalog mechanism | `web_fetch` a2ui.org v1.0 basic catalog guide | "The Basic Catalog is an optional, styleable reference catalog included for convenience. Applications can style these components to match their own design system or **define custom domain-specific catalogs**"; UAX #31 identifier rule; renderer SDK `@a2ui/web_core` exists. **r4: the enumeration UNMEASURED at r3 is now measured — V25; §3's mapping table replaces r3's "shares the Basic Catalog" claim** |
| V18 | Row 151 charter text and D-WORLD-136 ordering | `grep -n "^151\. " design_docs/world-mission.md` | `world-mission.md:6287`: "[NEXT after row 274 M2 — moved ahead of rows 272/273 by D-WORLD-136 = A (attended 2026-11-28): A2UI is the UI layer for every World app (w-world-app-model §10); order launch (274 M2) → renderer (151) → app mode (row 276)]"; the item names the typed object, the closed catalog, `propose_view`, the `.ail` validator with contracts |
| V19 | w-world-app-model §10 makes A2UI the UI layer for every World app | read `design_docs/planned/w-world-app-model.md:185–199` | "A2UI becomes the UI layer for every World app, not only an agent's optional explainer. That is why row 151 (the renderer and validator) moves up (D-WORLD-136, §8). Its flexibility is composition, a closed catalog plus named templates … It deliberately cannot run code, which is what lets World validate, version, replay and protect every face." |
| V20 | HUMAN-SURFACE P2/P3 bind this row | read `design_docs/HUMAN-SURFACE.md:60–78` | P2: "every load-bearing noun MUST be a link to a typed world object … rendered distinctly"; P3: the PROVEN > TESTED > ATTESTED > CLAIMED gradient; "render an unavailable grade as UNSUPPORTED, not as a guessed grade" |
| V21 | PR merges for the landed work | `git log --oneline --all --grep="Merge pull request #<n>"` per PR | #780 `447e1245` (feat/surface-outputs-blob), #781 `6021fa32` (feat/a2ui-renderer-and-apps), #782 `9add1191` (feat/row207-agent-states), #785 `1fa399aa` (feat/row206-live-agent-tab), #797 `0e001301` (feat/row274-m2-app-launch), #798 `7a5f7efe` (feat/row274-m3-real-outputs), #799 `f2149af6` (feat/live-app-mode-workspace) |
| V22 | Gate wiring for a new sketch | `grep -n "LAW_SKETCHES\|LEG1_MODULES\|appmanifest" scripts/verify_ail.sh`; `sed -n '150–200p;530–538p'` | sketches are excluded from the world/ total; 8 law sketches carry by-name required sets (`:156–162`); `LEG1_MODULES` lists every sketch (`:177–193`); per-module entry pattern `:363–366`; bounded sketch-test leg pattern `:530–538`; module-path base rule `:14–26` (`design_docs/sketches/foo.ail` declares `module sketches/foo`, checked from `design_docs`). S1 touches all three |
| V23 | Standards read before designing S1 | read `design_docs/coding-standards.md` (all), `DESIGN.md:27–49` (§1), `DESIGN.md:610–642` (§14) | S1–S8 as applied in §6/§7 (contracts-first, effects at the boundary, sketch-or-package answer, checked docs, fluency protocol, mutation discipline, honest gates); §1 "every other subsystem … is a projection over the same world graph" grounds §6.3's ruling |
| V24 | Row 207/206 status | `grep -n "^207\.\|^206\. " design_docs/world-mission.md` + V21 | both rows un-parked under D-WORLD-95 and their feature PRs merged (#782 typed states, #785 Live tab), so §5's "blocked until answered" wiring is buildable |
| V25 | **A2UI v1.0 Basic Catalog, measured (r4)** — provenance: the controller fetched `gh api "repos/google/A2UI/contents/catalogs/basic/v1/catalog.json?ref=238bc7c2192cd60fcdbd91f6190196e1cd1aaf1a"` (saved 41,967 B at `$HOME/.ailang/state/world-iter481/a2ui/catalog.json`, sha256 `d4ce11f8fff2da8d5fd0b2793db524f6aa7eef541eefb6fe2b71f0efc17cbfa9`); the r4 designer re-measured over the saved copy — the direct re-fetch was refused by this environment (`gh api … : tls: failed to verify certificate: x509: OSStatus -26276`), recorded | `jq -r '.catalogId, .protocolVersion, ([.components\|keys\|join(", ")])' $HOME/.ailang/state/world-iter481/a2ui/catalog.json`; `jq -c '.components\|to_entries[]\|select(.key=="Text" or .key=="Row" or .key=="Column" or .key=="List" or .key=="Card")\|{k:.key, p:([.value.properties\|keys[]])}'` … | `catalogId: https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json`, `protocolVersion: 1.0`; **exactly 18 components, PascalCase**: `AudioPlayer, Button, Card, CheckBox, ChoicePicker, Column, DateTimeInput, Divider, Icon, Image, List, Modal, Row, Slider, Tabs, Text, TextField, Video`; **`contains(["Table","Chart","Timeline","Checklist"])` → false**. Props: `Text{text,variant,weight}`, `Row/Column{align,children,component,justify,weight}`, `List{align,children,component,direction,weight}`, `Card{child,component,weight}`, `Image{component,description,fit,url,variant,weight}`, `Video{component,posterUrl,url,weight}`, `AudioPlayer{component,description,url,weight}`, `Button{action,child,component,variant,weight}` (via `allOf[1].properties`), `ChoicePicker{component,displayStyle,filterable,label,options,value,variant,weight}` |
| V26 | **A2UI v1.0 message envelope, measured (r4)** — same provenance: controller fetch of `specification/v1_0/json/agent_to_renderer.json` (saved 8,968 B at `…/a2ui/a2r.json`, sha256 `2f575f783fdda0e4d175fe5d331661655e4a4901613262322792dae7e823761d`), re-measured over the saved copy | `jq -r '.["$defs"]\|keys\|join(", ")' a2r.json`; `jq -r '.["$defs"]\|to_entries[]\|select(.key\|endswith("Message"))\|.key + ": " + ([.value\|(.properties // {})\|to_entries[]\|select(.key != "version")\|.key + ":(" + ([.value.properties // {}\|keys[]]\|join(",")) + ")"]\|join(" "))'` | `$defs`: `AgentFunctionResponseMessage, CallRendererFunctionMessage, Component, ComponentsList, CreateSurfaceMessage, DeleteSurfaceMessage, UpdateComponentsMessage, UpdateDataModelMessage`; every message carries `version` (const `"1.0"`); wrappers: `createSurface:{catalogId,components,dataModel,metadata,sendDataModel,surfaceId}`, `updateComponents:{components,surfaceId}`, `updateDataModel:{path,value,surfaceId}`, `deleteSurface:{surfaceId}`; `ComponentsList` = array, `minItems: 1`, of `Component` |
| V27 | **World's renderer consumes a kebab-case NESTED tree, not the v1.0 flat list (r4)** | `grep -n "BASE_CATALOG = \|APP_INPUT_CATALOG = \|function validateView\|function walk(\|maxDepth" host/surfacepage/app/a2ui.js`; `sed -n '162,205p'` | `BASE_CATALOG` at `:16` (kebab: `text,row,column,list,table,card,checklist,timeline,chart,media,output-link,object-link,grade-badge,choice,action-button`); `APP_INPUT_CATALOG` at `:34`; `maxDepth: 16` at `:46`; `validateView` at `:162` walks a nested tree (`walk(node,path,depth)` at `:177`) keyed on `node.type` — NOT the v1.0 flat `components` list |
| V28 | **Client fail-open + label conflict (r4)** | `grep -n "if (!resolved) return true\|UNVERIFIED" host/surfacepage/app/a2ui.js`; `grep -n "UNSUPPORTED" design_docs/HUMAN-SURFACE.md` | `resolveObjectCheck` fail-opens at `:117` (`if (!resolved) return true;`); missing grade renders `UNVERIFIED` at `:486`; HUMAN-SURFACE.md:78 requires `render an unavailable grade as UNSUPPORTED, not as a guessed grade` (also `:203`, `:307`, `:329`). S1 closes both (§6.4 S1 items 6–7, A5) |
| V29 | **The `/surface/*` gate, measured (r4): a Host/Origin allowlist, not an ACL** | `grep -n "func (d \*Daemon) approvalRoute\|allowedApprovalHost" host/daemon/surface_approve.go`; `grep -c 'mux.HandleFunc("GET /surface' host/daemon/daemon.go`; `grep 'mux.HandleFunc("GET /surface' host/daemon/daemon.go \| grep -c approvalRoute`; `grep -n 'mux.HandleFunc("GET /surface' host/daemon/daemon.go \| grep -v approvalRoute \| head`; `sed -n '742,752p' host/daemon/daemon.go`; `grep -n "func isLoopbackHost" host/daemon/daemon.go` | `approvalRoute` at `surface_approve.go:76–87`: `if !allowedApprovalHost(r.Host, o) { … 421 MisdirectedRequest … }` — comment "a Host outside O is 421 before anything else"; **38** `GET /surface` registrations, **20** wrapped, **18** NOT (including `:1174` static, `:1184` file.json, `:1185` blob, `:1182` model.json, `:1186` trajectory.json, `:1187` episode-files.json); `approvalRoute(` used 24× total (the other 4 are `POST /surface` writes: `:1191/:1195/:1199/:1203`); loopback-only bind: `isLoopbackHost(cfg.BindHost)` rejects at `StageBindPolicy` ("allowed: 127.0.0.1, ::1, localhost … ships no override flag"), `isLoopbackHost` at `daemon.go:211`. **No per-episode audience/ACL concept exists on `/surface`** |
| V30 | **AG-UI CUSTOM names are a closed table (r4)** | `grep -n "customNames\|closed table\|EntryFrames\|CUSTOM" host/agui/agui.go`; `grep -n "world.entry.committed\|closed CUSTOM table changed" host/agui/agui_test.go` | `agui.go:15` "World CUSTOM names are a closed table; extensions require a new golden test."; `agui.go:16` `var customNames = []string{"world.entry.committed"}`; `EntryFrames` (`:96–97`) frames `CUSTOM` with `customNames[0]`; `agui_test.go:61` asserts `reflect.DeepEqual(customNames, []string{"world.entry.committed"})` → t.Fatal("protocol/schema/closed CUSTOM table changed"). **`world.view.a2ui` is therefore a new custom name + a new golden test (S4)** |
| V31 | **The MCP projection path S2 rides (r4)** | `sed -n '66,141p' host/projection/mcp.go`; `grep -n '"id"' packages/se-tools/transitions.json \| wc -l`; `head -c 700 packages/se-tools/transitions.json`; `grep -rn "Workspace.Read router" host/daemon/episode_context.go` | `tools/list`: `mcpAdapter.Tools` (`mcp.go:66`, refusals `:78/:83`); `tools/call`: `mcpAdapter.Invoke` (`:87`, refusals `:115/:140`); admission by `allowedDescriptors` against the session binding, then `coord.Dispatch(coordinator.Call{Surface: SurfaceMCP, EpisodeID: binding.EpisodeID, Grants: binding.Caps, SkillID: id, TaskID: task, Input: input})` (`:138`); tool declarations are transition entries (`id, title, description, transitionFnFile, inputSchema`) — `packages/se-tools/transitions.json` declares **17** tools (e.g. `ailang-read` → `packages/se-tools/se_tools/read.ail`), and the effect router is real (`episode_context.go:38` "scope is outside the Workspace.Read router"). `propose_view`/`delete_view` declare and route exactly this way |
| V32 | **`checkedEdge` — the resolve-at-verify contract (r4)** | `grep -n "func (d \*Daemon) checkedEdge" host/daemon/workbench.go`; `sed -n '180,194p'` | `workbench.go:184`: "checkedEdge checks one edge target once. A stored target is a link; an unstored one is UNAVAILABLE with its ref visible; a store error is returned so the caller answers 5xx rather than 'not stored'" — the contract §3's `object-link` rule cites |
| V33 | **Decision packets — the `choice` answer path (r4)** | `ls host/coordinator/decisionpacket.go design_docs/sketches/decisionpacket.ail host/broker/decision_law.go`; `sed -n '1,20p' host/coordinator/decisionpacket.go`; `grep -n "decisionpacket" scripts/verify_ail.sh` | all three exist: `decisionpacket.go` (header: "C1 — Go mirrors of design_docs/sketches/decisionpacket.ail (row 172). Each law below is bound by name to its sketch law by decisionpacket_drift_test.go, which evaluates every inline sketch row through the mirror of the same name"), `design_docs/sketches/decisionpacket.ail` (in `LEG1_MODULES`, `verify_ail.sh:181`), `host/broker/decision_law.go`. `choice`'s answer enters this path (§3, A8) |
| V34 | **The r3 quorum artifact (r4)** | `jq -r '.reviewers[] \|.model + ": " + (.result.verdict // "ABSENT (quota)")' $HOME/.ailang/state/world-iter481/quorum-r3.json` | artifact `w-agent-generated-projections-2026-12-03T21-24-15Z` (iso_ts `2026-12-03T21:24:15Z`): `oc-kimi-k3: reject`, `claude-fable-5-2@claude-p: reject`, `codex:gpt-6.2-astra: ABSENT (quota)`, `gemini-4-carbon: reject` — **BLOCKED 3 of 3 present**; §11 records each strongest objection and r4's answer |

## §11 Quorum log

| seat | round | verdict | strongest objection (one line) | r4's answer | date |
|---|---|---|---|---|---|
| oc-kimi-k3 | r3 pick | **REJECT** | §9.2 hard-answers visibility on an unverified premise — it claims `approvalRoute` "already fronts `/surface/*` reads" from a one-route sample, and if blob/static are ungated the default silently exposes episode outputs; plus the §6.4/A8 renumbering leftover | The gate is now measured and stated honestly (V29): a Host/Origin allowlist, not an ACL; blob/static/file.json unwrapped; loopback-only; the audience default is the operator's own loopback surface; `view.json` gains an `approvalRoute` item (A13) with a killing mutant; per-episode ACLs are an explicit non-goal; the A8/A11 leftover is fixed (§6.4 S3 now cites the fixture as A12; r3's "A8 (part)" is A9, untagged) | 2026-12-03 |
| claude-fable-5-2 | r3 pick | **REJECT** | §3 asserts "seven components share the Basic Catalog's name and shape" as fact while V17 marks the enumeration UNMEASURED (stock names are expected PascalCase with no Table/Chart); V15 is not reproducible (sketch deleted, path inconsistent); depth and the 5 s rate sit outside the 13 laws; the client's `resolveObjectCheck` fail-open is never closed; no JS↔Go binding test | The catalog and envelope are measured (V25/V26): the sentence was **false as written** — replaced by the §3 mapping table (five stock-mapped, two shape-mapped, the rest World domain; custom `catalogId`); Appendix A carries the sketch verbatim with re-run gates and a fixed path (V15); `depthOk` is the 14th law, the 5 s coalescing moves to S4; S1 closes the fail-open and aligns `UNSUPPORTED` (A5) and adds the JS↔Go binding test (A2) | 2026-12-03 |
| gemini-4-carbon | r3 pick | **REJECT** | Gate 1/2 fail on the frozen wire premise (v1.0 catalog/envelope and `validateView`'s input never reconciled — is stock compatibility direct or via S3?) and on zero codebase verification for the four subsystems S2–S4 claim to integrate with (MCP tools, propose-verify-commit + `checkedEdge`, decision packets/transition proposals, the AG-UI emitter); also `depthOk`, unbound `timeline` in A9, and the UNVERIFIED/UNSUPPORTED conflict | §3/§4 now reconcile the wire premise (nested tree canonical; the v1.0 envelope is S3's projection; `propose_view`'s argument and `delete_view` stated exactly); V31/V32/V33 cite the measured MCP, `checkedEdge` and decision-packet paths, V30 the closed AG-UI table (new custom name + golden test); `depthOk` added, unbound `timeline` events joined A10, the label conflict is fixed in S1 (A5) | 2026-12-03 |
| codex:gpt-6.2-astra | r3 pick | ABSENT (quota) | — | No objection to answer; r4 records the absence and proceeds on the three present REJECTs (artifact V34) | 2026-12-03 |

| oc-kimi-k3 | r4 re-quorum | **REJECT** | V15/§6.4/A3 claim 94 tests while Appendix A "contains exactly 80 inline rows"; and `/surface/static` serving view content is not gated like `view.json` | **Count objection REFUTED by the controller's measurement**: Appendix A extracted verbatim and run on the pinned v0.64.1 gives `94 tests: 94 passed, 0 failed, 0 skipped` and `ai-check -strict` `verified: 14, errors: 0` (the reviewer counted inline rows only; the runner adds contract-derived property rows). The drift test must replay the INLINE row count, not 94 — r5 states both numbers. The static-route gate is a real narrow gap for r5 (S4 applies the same `approvalRoute` check, with a misdirected-Host mutant) | 2026-12-03 |
| claude-fable-5-2 | r4 re-quorum | **REJECT** | r4 makes the committed object and the `propose_view` argument World's nested kebab tree, "not the A2UI v1.0 message envelope", while saying D1 (`D-WORLD-64`: A2UI is the payload) "still stands"; only 5 of 15 components project to v1.0, the custom `catalogId` names a catalog with no schema and no consumer, and `CUSTOM world.view.a2ui`'s payload is unstated — an attended ruling narrowed without a ruling | **Direction question → Mark, `D-WORLD-143`** (controller-verified: r4 lines 124 and 151–152 vs 6–7). Not a carve-out case: it disputes which payload World commits. Fable's other items (A6 mutant, the three `app.js` call sites' resolved set, coalescing never drops a version, tombstones and `viewCountOk`) are narrow and go into r5 verbatim | 2026-12-03 |
| gemini-4-carbon | r4 re-quorum | **REJECT** | `spanClaimed` turns a BOUND reference whose target is missing from `resolved` into CLAIMED, silently masking a dangling binding instead of refusing it; plus the 94-vs-75 count | `spanClaimed` is a real narrow defect for r5 (restrict it to unbound spans; `Validate` applies `objectRefResolves` to every bound span/checklist/timeline/chart ref; historical unstored edges render UNAVAILABLE per `checkedEdge`); the count part is refuted as above | 2026-12-03 |
| codex:gpt-6.2-astra | r4 re-quorum | ABSENT (quota) | — | codex bucket over its daily ration this fire | 2026-12-03 |

**Disposition (controller, iteration 481):** one revision and one re-quorum are spent, and one remaining objection disputes the design's direction (fable: which payload World commits, against `D-WORLD-64`), so the narrow-refinement carve-out does not apply. **Row 151 is PARKED needs-human-review on `D-WORLD-143`.** When Mark rules, r5 applies the ruling plus the narrow fixes above verbatim and re-quorums once. Artifacts: `w-agent-generated-projections-2026-12-03T21-24-15Z.json` (r3), `…-21-35-22Z.json` (r4) in the mission quorum dir.

## Sources

- [google/A2UI](https://github.com/google/A2UI) — measured at commit
  `238bc7c2192cd60fcdbd91f6190196e1cd1aaf1a`: `catalogs/basic/v1/catalog.json` (V25) and
  `specification/v1_0/json/agent_to_renderer.json` (V26); saved copies under
  `$HOME/.ailang/state/world-iter481/a2ui/` (digests in V25/V26)
- [A2UI 1.0 announcement](https://developers.googleblog.com/en/a2ui-10-build-delightful-fast-reliable-agentic-experiences/)
  (fetched 2026-12-03: **v1.0 stable, released 2026-11-11**; r2's 2026-10-26 datum — v0.9.1
  production / v1.0 candidate — is superseded)
- [A2UI v1.0 basic catalog implementation guide](https://a2ui.org/specification/v1.0-basic-catalog-implementation-guide/)
  (fetched 2026-12-03: optional Basic Catalog; custom domain-specific catalogs sanctioned)
- D9 and D1 in [`w-world-live-surface.md`](w-world-live-surface.md); P2 and P3 in
  [HUMAN-SURFACE.md](../HUMAN-SURFACE.md); §10–§14 in
  [`w-world-app-model.md`](w-world-app-model.md)

## Appendix A — the S1 sketch, verbatim (`design_docs/sketches/viewlaw.ail`)

This is the executor's starting point, exactly as gated on the pinned binary (V15):
`check` → `✓ No errors found!` rc=0; `ai-check -strict` → `outcome: verified`, 14/14
contracts, 0 errors; `test` → `94 tests: 94 passed, 0 failed, 0 skipped` — all run from
`design_docs` with `~/.pinned-ailang/v0.64.1/ailang` on this text, then removed from the tree.

```ailang
module sketches/viewlaw

-- The World agent-view law (queue row 151, design_docs/planned/
-- w-agent-generated-projections.md §3 and §6.4, r4). An agent view is a nested
-- tree of catalog components committed as the typed object
-- world/view/a2ui/<episode>/<name>. This sketch is the semantic source of truth
-- for the per-element laws; the Go mirrors live in host/viewlaw/law.go, and
-- host/viewlaw/drift_test.go replays every inline test row below through the Go
-- mirror of the same name. A law without a mirror, a mirror without a law, or a
-- row the mirror disagrees with turns that test red. World's catalog is a custom
-- A2UI v1.0 catalog (w-agent-generated-projections r4 §3); these laws close it.
--
-- Every law is pure, non-recursive and first-order, so Z3 proves each `ensures`.
-- The tree walk (per-node dispatch, depth tracking, counts) is Go's, applying
-- these per-element laws; the 5 s update coalescing is an S4 behavior, not a law.

import std/string (length as strLength)
import std/list (contains)

-- ── The closed catalog ────────────────────────────────────────────────────

-- An agent view names only these 15 components. App Mode's four input
-- primitives (text-input, number-input, toggle, file-picker) and everything
-- else (modal, tabs, html, state-graph, …) are refused. The client refuses the
-- same set (a2ui.js BASE_CATALOG, agent mode); Go's catalog-set equality test
-- binds the three.
export func agentComponentOk(s: string) -> bool ! {}
ensures { result == (s == "text" || s == "row" || s == "column" || s == "list"
  || s == "table" || s == "card" || s == "checklist" || s == "timeline"
  || s == "chart" || s == "media" || s == "output-link" || s == "object-link"
  || s == "grade-badge" || s == "choice" || s == "action-button") }
tests [
  ("text", true),
  ("row", true),
  ("column", true),
  ("list", true),
  ("table", true),
  ("card", true),
  ("checklist", true),
  ("timeline", true),
  ("chart", true),
  ("media", true),
  ("output-link", true),
  ("object-link", true),
  ("grade-badge", true),
  ("choice", true),
  ("action-button", true),
  ("text-input", false),
  ("toggle", false),
  ("modal", false),
  ("html", false),
  ("", false)
]
{
  s == "text" || s == "row" || s == "column" || s == "list" || s == "table"
    || s == "card" || s == "checklist" || s == "timeline" || s == "chart"
    || s == "media" || s == "output-link" || s == "object-link" || s == "grade-badge"
    || s == "choice" || s == "action-button"
}

-- ── The caps ──────────────────────────────────────────────────────────────

-- The whole view payload, UTF-8 bytes, JSON-encoded (the client's utf8ByteLength).
export func payloadBytesOk(n: int) -> bool ! {}
ensures { result == (n >= 0 && n <= 65536) }
tests [(-1, false), (0, true), (65536, true), (65537, false)]
{ n >= 0 && n <= 65536 }

-- A view has at least one component and at most 200.
export func componentCountOk(n: int) -> bool ! {}
ensures { result == (n >= 1 && n <= 200) }
tests [(0, false), (1, true), (200, true), (201, false)]
{ n >= 1 && n <= 200 }

-- A node at the root sits at depth 1; the tree is at most 16 deep (the client's
-- LIMITS.maxDepth; the Go walker counts depth and applies this law per node).
export func depthOk(n: int) -> bool ! {}
ensures { result == (n >= 1 && n <= 16) }
tests [(0, false), (1, true), (16, true), (17, false)]
{ n >= 1 && n <= 16 }

-- A chart is a bar or a line, never a scatter or a pie.
export func chartKindOk(s: string) -> bool ! {}
ensures { result == (s == "bar" || s == "line") }
tests [("bar", true), ("line", true), ("scatter", false), ("", false)]
{ s == "bar" || s == "line" }

-- At most 2 series per chart.
export func chartSeriesOk(n: int) -> bool ! {}
ensures { result == (n >= 1 && n <= 2) }
tests [(0, false), (1, true), (2, true), (3, false)]
{ n >= 1 && n <= 2 }

-- At most 200 points per chart.
export func chartPointsOk(n: int) -> bool ! {}
ensures { result == (n >= 0 && n <= 200) }
tests [(-1, false), (0, true), (200, true), (201, false)]
{ n >= 0 && n <= 200 }

-- At most 8 named views per episode.
export func viewCountOk(n: int) -> bool ! {}
ensures { result == (n >= 0 && n <= 8) }
tests [(-1, false), (0, true), (8, true), (9, false)]
{ n >= 0 && n <= 8 }

-- ── Identity ─────────────────────────────────────────────────────────────

-- A view name is 1–32 characters (the appmanifest name-law shape).
export func nameLenOk(n: int) -> bool ! {}
ensures { result == (n >= 1 && n <= 32) }
tests [(0, false), (1, true), (32, true), (33, false)]
{ n >= 1 && n <= 32 }

-- The byte half: a lowercase letter or digit anywhere, a hyphen anywhere but first.
export func nameByteOk(b: int, first: bool) -> bool ! {}
ensures { result == ((b >= 97 && b <= 122) || (b >= 48 && b <= 57) || (not first && b == 45)) }
tests [
  ((97, true), true),
  ((122, false), true),
  ((48, true), true),
  ((57, false), true),
  ((45, false), true),
  ((45, true), false),
  ((65, false), false),
  ((95, false), false),
  ((46, false), false)
]
{ (b >= 97 && b <= 122) || (b >= 48 && b <= 57) || (not first && b == 45) }

-- ── Grounding ────────────────────────────────────────────────────────────

-- A grade-badge never carries a grade: the host renders the object's real grade
-- from the verified render model; a grade or value property in the payload is
-- unrepresentable.
export func gradeBadgeOk(hasGrade: bool, hasValue: bool) -> bool ! {}
ensures { result == (not hasGrade && not hasValue) }
tests [
  ((false, false), true),
  ((true, false), false),
  ((false, true), false),
  ((true, true), false)
]
{ not hasGrade && not hasValue }

-- An output reference resolves: non-empty and one of the episode's outputs of
-- the same state, as supplied to the validator (Go owns the set; this law is
-- the per-element decision over it).
export func outputRefResolves(ref: string, outputs: list[string]) -> bool ! {}
ensures { result == (strLength(ref) >= 1 && contains(outputs, ref)) }
tests [
  (("out/report.md", ["out/report.md", "out/x.md"]), true),
  (("out/report.md", ["out/x.md"]), false),
  (("", ["out/report.md"]), false),
  (("out/report.md", []), false),
  (("plots/a.png", ["plots/a.png"]), true)
]
{ strLength(ref) >= 1 && contains(outputs, ref) }

-- An object reference resolves: non-empty and in the supplied resolved-ref set.
export func objectRefResolves(ref: string, resolved: list[string]) -> bool ! {}
ensures { result == (strLength(ref) >= 1 && contains(resolved, ref)) }
tests [
  (("obj/1", ["obj/1", "obj/2"]), true),
  (("obj/3", ["obj/1", "obj/2"]), false),
  (("", ["obj/1"]), false),
  (("obj/1", []), false),
  (("edge/7", ["edge/7"]), true)
]
{ strLength(ref) >= 1 && contains(resolved, ref) }

-- A text span is CLAIMED when it is unbound, or bound to an object the supplied
-- resolved set does not carry (HUMAN-SURFACE P2/P3: the badge marks what was not
-- proven). The same law marks unbound checklist states, timeline events and
-- chart data; Go applies it per binding site.
export func spanClaimed(bound: bool, objectRef: string, resolved: list[string]) -> bool ! {}
ensures { result == (not bound || not contains(resolved, objectRef)) }
tests [
  ((true, "obj/1", ["obj/1"]), false),
  ((false, "obj/1", ["obj/1"]), true),
  ((true, "obj/2", ["obj/1"]), true),
  ((false, "obj/1", []), true),
  ((true, "obj/1", ["obj/1", "obj/2"]), false)
]
{ not bound || not contains(resolved, objectRef) }
```
