# w-agent-generated-projections (queue row 151: the agent's view) — r6

> **Status (controller, iteration 502): PARKED needs-human-review on D-WORLD-146.** r6 was
> BLOCKED at its single re-quorum, so nothing here is plannable yet. The body below is r6 as
> reviewed: S4 and A17–A20 are still in it. The loop's recommendation to Mark is a SPLIT (§11, last
> rows): the S4 agent write path would move to its own design doc, and this doc would keep S1–S3 and
> S5 and take fable's r6 fixes. Nothing is split until Mark answers.

**r6, iteration 502 designer, measured at `cba0bd4c`** (queue row 151, charter
`design_docs/world-mission.md:6313`). It applies Mark's ruling **D-WORLD-143 = A** (attended
2026-12-08, `world-mission.md:1123`, V65). r6 is r5 with every fix the r5 quorum asked for
(§11). It still supersedes row 151's parts of
[`w-world-live-surface.md`](w-world-live-surface.md): D9, §4 row 151 and §6 151(a)–(e). It is
not quorum-reviewed: the controller runs the quorum on this revision. Nothing here waives a
gate. Every sentence that says the code does or lacks something has a row in §10.

**Read this first.** Appendix A's sketch is gated but is **not in the tree** (V47, V61), the
committed shape of §3.1 is **not what the store holds today** (§3.2), and **S4 does not start its
write path until the probe of §4.1 has answered one question** (question 2 of §9).

### r6 changes

One paragraph, each fix with the reviewer who asked for it. **The write path (kimi).** §9.2 is
no longer an open question with a direct-store default. It is a rule that blocks S4:
`propose_view` and `delete_view` are admitted through the MCP/coordinator propose → verify →
commit path, view verification runs the S1/S2 validator and the S2.4 resolution,
`persistEpisodeView` is only the storage adapter after verification, and no MCP handler writes
the view store (§4.1, S4.1). The three existing write paths are traced in one table over six
concerns (§4.1; V72, V73, V77), and A17–A20 prove the five properties kimi named. **Conformance
(fable, astra).** r5's claim that one unchanged list satisfies both World's catalog and the stock
catalog is withdrawn. §3.4 separates (a) the World-catalog conformance of the stored list from
(b) an explicit, lossy stock projection, with a fixture and mutants for each (A16a, A16b). The
message that carries `components` is named (V68). Question 8 is resolved with no new dependency,
and the tree no longer claims schema validation (§9). **Smaller defects (fable).** The §3.1
example no longer shows a chart with no series (V41b). One rule covers a bound reference with a
missing target at all five binding sites (A10, A14). `blobUrl` is an output reference checked at
commit (§9 question 4, S2.4). The client, Go and the law are shown to name the same 15 (V69).
`nameByteOk` and `purposeLenOk` are replayed on #824's purpose cases (V70). The `app.js` fetch
sites are measured (V71). S3.2 cites V63. The gated sketch is identified by a sha256 (V47).
**Found while measuring; no reviewer asked for it.** r5 §3.3 told the catalog document to close
each component with `additionalProperties: false`. Under the reference validator that refuses
every entry, so §3.3 and A1 now follow the pinned Basic Catalog (V74, V75). The Basic Catalog's
path in Sources is corrected.

### r5 changes

Not carried forward: r5 was blocked (§11). D-WORLD-64 stands as written. Its ruling is in the header and §3, what it found built
is in §6.1, what it found missing is in §6.2, and the r4 text it superseded stays superseded.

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

## §1 What changes from D9 — and what exists at `cba0bd4c`

| | D9 (2026-10-06) | r1/r2 | r5: what exists at `cba0bd4c` |
|---|---|---|---|
| purpose | "agents can build the view a human needs" | an agent explains its work when text isn't enough (§0) | unchanged |
| where it shows | the workbench, `/workbench?view=<ref>` | the front card; `/surface/static` for no-script | the front card fetches stored views (`app.js:4233`, `:5249`) but cannot draw them yet (V43, V71); the rest is OWED (S5) |
| catalog | 8 components | 15, grouped by purpose (§3) | the 15 are enforced by the server (#824) and the client (`a2ui.js:16`); the client's set, the Go catalog and the law's `viewOk` name the same 15 (V69); the catalog DOCUMENT and the `.ail` law are OWED (S1) |
| committed shape | — | (r4: the nested tree) | **the flat v1.0 component list (ruled)**; the store holds a different entry shape today (§3.2); conformance is OWED (S2, S3.4) |
| numbers | none | `chart`, bound or CLAIMED | chart caps are enforced by the server (DONE); binding and CLAIMED marking are OWED (S2.4, S3.3) |
| agent's route | `propose_view` | `propose_view`, versioned views | only World's own two producers commit views today; `propose_view` has 0 hits in code (V2); S4, behind the rule of §4.1 |
| A2UI version | "whatever is stable at pick time" | v1.0 | v1.0, pinned by content at google/A2UI `238bc7c2` (V50) |
| renderer | — (stock) | a server-verified render model | `window.WorldA2UI` exists (`a2ui.js`, 1,296 lines) and reads a nested form; the converter is OWED (S3) |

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

## §3 The catalog and the committed object

World's catalog is a **custom A2UI v1.0 catalog**: closed, with its own `catalogId`. A view
that uses anything outside it is refused and never committed.

### §3.1 What World commits (ruled: option A)

The committed, versioned and verified object is a **flat list of A2UI v1.0 components**. Each
entry has exactly this shape (V48):

- `id` — required; a string.
- `component` — the name of a component in World's catalog document. Every catalog definition
  requires it (the stock `Text` does: `required: ["component", "text"]`).
- The component's own properties, **inline**, beside `component`.
- `children` (or `child`) — other entries' `id` values. v1.0: "Children cannot be defined
  inline, they must be referred to by ID" (V51).
- The entry with `id: "root"` is the root of the list (V51).

World's revision record wraps the list: `schema`, `episode`, `purpose`, `title`, `revision`,
`recordedAt`, `digest`, `previous`, `actor` and the view. The view keeps `schema`, `version`
(`"1.0"`), `catalogId` and `components`. `catalogId` and `components` are the conformant part.
Two messages of the v1.0 agent-to-renderer schema carry `components`: `createSurface`, which also
carries `catalogId`, and `updateComponents` (V68). `catalogId` and `components` go **unchanged**
into one message only: the one that names World's catalog (§3.4 a). The message that names the
stock catalog holds a projection of them, never a copy (§3.4 b). The example is illustrative
only; S1.1 fixes the property names. Its chart has one series, because #824 refuses a chart with
none (V41b):

```json
{ "schema": "world/a2ui-view/v2", "version": "1.0", "catalogId": "world/a2ui-catalog/v1",
  "components": [
    { "id": "root", "component": "column", "children": ["t1", "c1"] },
    { "id": "t1", "component": "text", "text": "Changed 3 files" },
    { "id": "c1", "component": "chart", "kind": "bar",
      "series": [ { "name": "Files changed", "points": [ { "x": "1", "y": 3 } ] } ] } ] }
```

**The nested tree is the renderer's form only.** `a2ui.js` reads a node's properties inline
(`node.kind`, `node.items`, `node.steps`; `node.props` appears 0 times) and its children as
nested objects (V43). It differs from the v1.0 entry in two ways: `type` instead of
`component`, and nested children instead of ids. S3.1 adds the converter from the list to that
form. Nothing is committed in it.

### §3.2 The delta between the v1.0 entry and what #824 stores

Not papered over. #824's entry is `{id, type, children, props}` (`host/surface/views.go:107`)
and it is closed to those four keys (V40). Field by field:

| v1.0 `Component` entry (V48) | #824 entry | Delta and r5's rule |
|---|---|---|
| `id`, required, any string | `id`, required, `^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,63}$`, duplicates refused | No conflict: #824's ids are a subset. The rule stays. |
| The root is the entry with `id: "root"` | a view-level `root` field naming any id, defaulting to `components[0].id` | **Delta.** The `root` field is dropped; law `rootIdOk`. |
| `component` names the catalog component | `type` | **Delta: the key.** #824 refuses the key `component` today (V41). |
| Properties inline | Properties nested under `props` | **Delta: placement.** |
| `children`: an array of ids, or a template object for data-model lists | `children`: an array of ids | Same for static lists. The template form is refused: children decode as ids only. |
| Optional `@catalogId`, `@accessibility`, `@metadata` | Refused | v2 keeps refusing them (§9). |
| A value is a literal, a data binding `{"@path": …}` or a function call `{"@call": …}` | Any JSON value | **Delta.** #824 accepts `@path`, `@call` and a stock `action` object (V41). Law `propKeyOk` refuses every key starting with `@`. |
| A component's properties are those its catalog definition declares | Any property except a banned key | **Delta.** v2 checks every property against the catalog document. |

Two more measured gaps in #824's validator: it resolves nothing (an `object-link` with any
reference, a `media` path that is not an output, and a bound reference with a missing target all
pass, V41), and it never names a resolved set or an output set (V42). It also accepts an entry
nothing reaches from the root; v2 refuses one.

Chart series are not a gap. #824 refuses a chart with no series (`chart requires at least 1
series`) and `chartSeriesOk` requires one or two, so the two agree (V41b). r5's §3.1 example
showed none; the example was wrong, not the law.

### §3.3 The World catalog document

- **Path:** `host/surface/a2ui-catalog.json`, embedded by the package that enforces it. It is
  data the host's validator reads. It becomes a package only when a second host or an external
  renderer must install it on its own; until then a checked-in document is the smaller thing.
- **`catalogId`: keep `world/a2ui-catalog/v1`.** (1) It is already stored in every revision and
  hashed into its digest (V57). (2) v1.0 requires a unique string and only *recommends* a domain
  prefix (V51); a URI would name an address where World publishes nothing. (3) World's
  `world/…/v1` naming already gives a namespace and a version. The document carries the same
  string. World does not follow the domain-prefix recommendation; §9 says when to revisit it.
- **What it carries:** a property schema for each of the 15 components, each naming itself
  through `component`. It also states `protocolVersion: "1.0"` (the schema's default is `0.9`,
  V49) and carries `$defs.anyComponent` and `$defs.anyFunction`, both required. It declares no
  functions and no `@` properties.
- **How a component is closed (corrected in r6).** Each component definition lists its
  properties and sets no `additionalProperties`, which is how all 18 stock components are
  written (V74). The v1.0 message schema closes each entry (`unevaluatedProperties: false` on
  `Component`, V48), so a property the catalog does not declare is still refused (V75). r5 told
  the document to set `additionalProperties: false` on each component. Measured under the
  reference validator, that refuses every entry, because the envelope's required `id` then counts
  as a property the component does not declare (V75). At commit, World's own validator refuses an
  undeclared property without reading `additionalProperties` (A7).
- **Its shape is the measured v1.0 catalog definition (V49):** `catalogId` is the one required
  key; top-level keys are closed; no component may be named `Surface`.
- **Its names:** the 15 kebab-case names the client already uses (`a2ui.js:16`). The client's set,
  the Go catalog and the law's `viewOk` name the same 15 (V69).

### §3.4 Conformance to v1.0: World's catalog, and the stock projection

r5 made one claim: that the stored list, unchanged, satisfies both World's catalog and the stock
Basic Catalog. One list cannot satisfy both. The pinned message schema ties each entry to
whichever catalog the validator is given as `catalog.json`, and a stock component fixes its own
name (`Text` is `component: {const: "Text"}`, V50). Measured under the reference validator, a
list with `component: "text"` is refused under the stock catalog, and a list with
`component: "Text"` is refused under a catalog of World's shape (V75). So there are two claims.
Each has its own fixture and its own mutants. Neither message is stored.

**(a) World-catalog conformance: the ruled deliverable.** The stored `components` list, placed
unchanged as `createSurface.components` of a `createSurface` message whose `catalogId` is
`world/a2ui-catalog/v1`, conforms to the pinned v1.0 message schema with
`host/surface/a2ui-catalog.json` given as the catalog. Entries keep World's names
(`component: "text"`), because that is what World's catalog declares.

**(b) The stock projection: explicit and lossy.** It applies only to a view built from the five
mapped components. It renames them, sets `catalogId` to the Basic Catalog's own id, and carries
a World property only when the stock definition declares it (V74). A view that uses any of the
other ten is refused by the projection, with a named reason. Nothing is substituted for a
component that has no stock counterpart.

| World | Stock | The stock definition declares | Carried | Dropped: presentation only | Refused: meaning would be lost |
|---|---|---|---|---|---|
| `text` | `Text` | `component`, `text` (required), `variant` (`caption`, `body`), `weight` | `text`, when it is one literal string | `emphasis` | an entry whose content is `spans`: a bound reference has no stock property |
| `row` | `Row` | `component`, `children` (required), `align`, `justify`, `weight` | `children` | none | none |
| `column` | `Column` | the same five as `Row` | `children` | none | none |
| `list` | `List` | `component`, `children` (required), `align`, `direction`, `weight` | `children` | none | none |
| `card` | `Card` | `component`, `child` (required: one id), `weight` | the children, in order, under one `Column` made for the purpose and named as the `child` | `title`, `tone` | none |

*Dropped* means left out of the projected entry and listed in the projection's record of what it
lost. *Refused* means the projection stops and names the entry, so a stock renderer is shown
nothing for that view instead of something that means less.

Stock `Text` declares nothing beyond `component`, `text`, `variant` and `weight` (V74), and the
client reads `spans` and `emphasis` on a text node (`a2ui.js:236`, `:350`). So the projection carries
a `text` entry only when its content is one literal string.

**The rules the fixtures are checked by** (question 8 of §9): R1 a message is an object with
`version: "1.0"` and one message key, and `createSurface` has no key beyond `surfaceId` (required),
`catalogId`, `components`, `sendDataModel`, `dataModel` and `metadata` (V68). R2 `components` is
an array with at least one entry (V74). R3 every entry has a string `id` (V48). R4 one entry has
`id: "root"` (V51). R5, fixture (a): every entry's `component` is one of the 15 names, its other
keys are only what the catalog document declares for it, and `catalogId` is `world/a2ui-catalog/v1`
(V69). R6, fixture (b): every entry's `component` is one of the 18 stock names (V74). R7,
fixture (b): an entry's keys other than `id` are only what its stock component declares,
including each one it requires (V74). R8, fixture (b): `catalogId` is the Basic Catalog's id
(V74).

**The stock counterpart of each World component.** Measured at `238bc7c2` (V50): 18 stock
components in PascalCase and no stock `Table`, `Chart`, `Timeline` or `Checklist`. `choice` and
`action-button` are shaped like `ChoicePicker` and `Button`, but the action is World's (S4.3).

So **five components map to the stock catalog**: `text`, whose rule is grounded prose
(HUMAN-SURFACE P2, `HUMAN-SURFACE.md:61`), and `row`, `column`, `list` and `card`, which are layout
and grouping only. Only those five can be drawn by a stock renderer. The other ten need World's
renderer, and their rules are World's own (A14, A15, S2.4).

### §3.5 Not in the catalog, by design

HTML, scripts, styles, external URLs, `data:` URIs, images by URL, App Mode's four input
primitives (`text-input`, `number-input`, `toggle`, `file-picker`), data bindings, function
calls, and a `state-graph`. #824 already refuses the inputs and the HTML, script, URL and CSS
forms (DONE, §6.1). The law adds the `@` keys.

### §3.6 Limits

64 KiB of payload, 1–200 entries per view, a path of at most 17 entries (root at depth 0, to
depth 16), at most 2 chart series and 200 chart points, 8 named views per episode. #824 enforces
all of them (DONE). The 5 s coalescing is a redraw behaviour (S4.2), not a law.

## §4 Lifecycle: a view moves with the work

- **Propose — what exists.** A view reaches the store by two routes: `POST /surface/episode-views.json?episode=<ep>`
  (`daemon.go:1288`), which checks the episode's session credential and records the actor as
  the fixed string `"agent"`, and the scheduler's own in-process call with actor `"scheduler"`
  (V54). The only callers in the code are World's CLI (`ailang-worldd episode present`, #879) and
  the scheduler (#902); whether anything else has used the route is UNMEASURED. **An agent has no route:** `propose_view` has 0 hits in code (V2). Neither route is
  idempotent: the same body sent twice records revision 1, then revision 2 (V73).
- **Propose — what is owed.** `propose_view(name, view)` and `delete_view(name)` on World's MCP
  projection: admitted, verified and committed on the path of §4.1, attributed to the session
  that proposed, inside its budget, with refusals returned verbatim (S4.1).
- **Update — exists.** The same purpose commits the next revision, with a sha256 digest and the
  previous digest (#824). A revision is never changed.
- **Live — owed.** Each commit should emit AG-UI `CUSTOM world.view.a2ui`. It has 0 hits in code,
  and World's CUSTOM names are a closed table with one entry today (V30). No existing write path
  emits an event when it commits (V77). S4.2.
- **Remove — owed.** `delete_view(name)` records a tombstone revision; earlier revisions stay.
  Nothing records a tombstone today. A tombstone takes the same path as a proposal (§4.1). S4.1.
- **The envelope — owed.** Nothing emits `createSurface` or `updateComponents` (V52). Each is a
  message S3 builds for a renderer, never a stored object. The two fixtures of §3.4 are
  `createSurface` messages.

### §4.1 The write path for an agent's view: a rule that blocks S4

The charter's row 151 has an agent propose a view "as a typed world object
(`world/view/a2ui/<name>`) through propose → verify → commit" (`world-mission.md:6313`, V72). r5 left
open whether #824's store commit is that commit, and defaulted to a direct store write from the
MCP dispatch. That default is withdrawn. The rule:

- `propose_view` and `delete_view` are admitted through the existing MCP/coordinator
  propose → verify → commit path.
- View verification runs the S1/S2 validator and the S2.4 resolution.
- `persistEpisodeView` is only the storage adapter after verification.
- MCP handlers do not write the view store directly.
- If that path cannot express an episode-local revision or a tombstone, S4 stops, and this design
  asks the charter for an explicit ruling on the exception. It does not proceed on a default.

**What the three write paths do today.** One trace, with the same six concerns on each path (V72
has the line of each fact, V73 the store column's behaviour on a live daemon, V77 the events):

| Concern | `POST /v1/commit` | MCP `coord.Dispatch` | `persistEpisodeView` |
|---|---|---|---|
| Credential | A session binding is required and is read from the request; without one, 401 | The session must be a `SessionBinding`; the descriptors are admitted for it; its caps are the grants | None inside. The HTTP handler resolves the session's credential (401 when there is none) and refuses one bound to another episode; the scheduler calls in process with none |
| Actor attributed | None added by the daemon: the request has no actor field, and authority is the binding in the request | The invocation id `mcp:<episode>:<task>`; the task id is new and random on every call | A fixed string from the caller: `"agent"` or `"scheduler"` |
| Validation | Shape only: body size, closed decoding, every reference parsed | R1 `validateCall`; R2 to R4 `Bind`; R5 `Check`; R12, the output parse | `ValidateA2UIView` before the store routine, then `NextA2UIViewRevision` inside it. A refused view leaves the store unchanged |
| Idempotency | An optional `invocationId`: a resend appends the same intent bytes | R15: a resent task id is answered from the journal and never committed again. A resent MCP call has a new task id, so R15 does not know it for a resend | None: the same body sent twice records revision 1, then revision 2 |
| Digest and revision | References parsed at the boundary; the kernel commits against a head | A committed record and its world reference | A sha256 digest, the revision number plus one, `previous`, and two compare-and-set writes |
| Event emitted at commit | None | None; an `OnCommitted` callback runs afterwards | None |

**Which checks S4 reuses.** Every check the coordinator makes: the descriptor admitted for the
session, the session's grants and budget, R1, R2 to R5, R12, R15 and R17. The store path has a
credential check and a validator. It has no idempotency, and it records one fixed actor for
every agent.

**What is not measured, and blocks S4.** Whether that path can express an episode-local revision
or a tombstone (V78). One measured fact bears on it: the view store holds each revision's pointer
as a registry head, and no file under `host/coordinator` writes a registry head (V77). So only
the storage adapter can move the pointer, and it runs after the coordinator's commit. Whether
that can be done with A17 to A20 intact is what S4.0 measures, before any `propose_view` code.
S4.0 measures a second thing on the same probe: how a resend is recognised, since R15 cannot
recognise one on this path. A19 states what must hold whichever way it is done.

## §5 Where it shows

- **No view** (the normal case): one quiet line, "From the agent · no view" (S5.2).
- **A view:** a row at the top of Outputs with title, kind and "updated hh:mm"; it opens a tab;
  `f` maximises; URL `open=view:<name>` (S5.1).
- **A question** (`choice`): the row is marked "needs you" (S5.1).
- **A thumbnail:** drawn from the view's own data; an ad-hoc view's thumbnail is its root
  component (S5.1).
- **No script:** `/surface/static` renders the same view server-side, with `choice` and
  `action-button` disabled (S5.2).

## §6 Build shape

### §6.1 What #824, #879, #902 and `9ffb1198` deliver (DONE, with the commit)

PR #824 (`3cc1ba3c`, route moved by `1acc7584`; V36):

- **A server validator** (`host/surface/views.go`, 574 lines; V38) that refuses: a component
  outside the 15; App Mode's four inputs; a grade or `value` on `grade-badge`; more than 64 KiB,
  more than 200 entries, a path deeper than 16 below the root, a cycle, a dangling child; more
  than 2 chart series or 200 points; and in every string and property key the HTML, script,
  external URL and CSS forms.
- **A store** (`host/daemon/surface_views.go`, 404 lines) holding one revision per (episode,
  purpose), each validated again before it is served, with at most 8 purposes per episode (V55).
- **Two routes:** the commit route above, and `GET /surface/episode-views.json`, which is behind
  `approvalRoute` (`daemon.go:1287`).
- **Tests** in both packages, green at `cba0bd4c` (V62).

#879 and #902 add the two producers; `9ffb1198` adds the front end's fetch.

### §6.2 What that does not yet do

1. It stores a different entry shape from v1.0's (§3.2).
2. It resolves no reference and marks nothing CLAIMED (V41, V42).
3. It is law-shaped Go with no `.ail` law, and the law ratchet never asks about it, because
   `host/surface` is outside the ratchet's scope (V59).
4. The front end mounts a stored view without converting it, so the view does not render
   (V43), and it passes empty resolved sets at both mount sites (V44).
5. The client still fails open when no resolved set is supplied and still labels a missing
   grade `UNVERIFIED` (V63).
6. A `media` property carries a relative blob URL inside the committed view (V64).

### §6.3 Where enforcement lives

**The ruling, unchanged:** the pure `.ail` law, mirrored in Go and applied at commit, is the
authority. The browser renderer is defence in depth.

**What moves into the `.ail` law (S1).** The per-element decisions: `design_docs/sketches/viewlaw.ail`
(Appendix A: 14 laws) plus three laws that already exist in `appmanifest.ail` and are not written
again: `viewOk` (the 15 names), `viewCountOk` (at most 8 views) and `nameByteOk` (V46).

**What stays in Go, and why:**

- **Decoding:** strict JSON, closed keys, UTF-8 and control-character checks. Decoders stay Go.
- **The string bans by regular expression** (HTML tags, event handlers, URL schemes, CSS
  functions). The pinned verifier cannot express a regular expression.
- **The rules over the whole list:** duplicate ids, child references, cycles, reachability from
  `root`. They are graph properties of an unbounded list; the pinned verifier unrolls recursion
  to a fixed depth, so it cannot prove them for every list. Go's walk applies the laws to each
  entry.
- **The sha256 digest and the revision record:** a crypto codec.
- **Effects:** the store, the routes and the credential check.

**How the two are kept in agreement (the row 275 pattern, `0c7142b9`, V60):**

1. **The law ratchet.** S1.3 adds the validator's files to `ratchet.scope` in
   `design_docs/semantic-laws.json`. From then on a new exported pure function there must be
   named by a bound test or carry a written exemption. The seven functions #824 exported each get
   a row: bound, `go_only` with S2 named as the sprint that binds it, or exempt with a reason.
2. **The drift test.** It parses the sketch with `sketchtest.Load` and replays every inline row
   through the Go mirror of the same name (`sketchtest.Replay`), as
   `host/appmanifest/drift_test.go` does. The two laws whose rows carry lists need the richer
   parser that `host/broker/execargs_drift_test.go` keeps.
3. **The differential test over shared fixtures (S1.3).** Fixtures live in
   `host/surface/testdata/a2ui-view/`: `accept-*.json` and `reject-<law>-*.json`. Three readers
   must agree on every one of them: `ValidateA2UIView` accepts or refuses it with that law's
   reason; the walk hands that law's Go mirror an argument it answers false; and the `.ail` law
   answers the same when the pinned binary runs it on that argument (`AILANG_BIN`, the way
   `cmd/ailang-worldd`'s tests run the pin, V67). Finding no fixture is itself a failure.

### §6.4 The slices: only what is missing

Sizes are estimates. Each milestone fits about 250 changed lines including tests.

**S1 — the catalog document and the law (≈ 725 lines).** No dependency.

- **S1.1 (≈ 250).** `host/surface/a2ui-catalog.json`: the 15 components with property schemas.
  Its test checks the v1.0 catalog rules (V49) and that the document, the Go catalog, the
  `viewOk` rows and the client's `BASE_CATALOG` name the same 15.
- **S1.2 (≈ 250).** The sketch of Appendix A, in the same commit as its three edits to
  `scripts/verify_ail.sh` (the allowlist, the by-name required set and the test leg, V22); the
  Go mirrors in `host/surface`; the drift test.
- **S1.3 (≈ 225).** The differential test; the `semantic-laws.json` rows (bindings, `go_only`,
  `ratchet.scope`); `scripts/semantic_share.sh --check` green.

**S2 — the committed shape (≈ 1,000 lines).** Needs S1.1 and S1.2.

- **S2.1 (≈ 250).** Schema `world/a2ui-view/v2`: the entry of §3.1, the root entry `root`,
  every property checked against the catalog document, no `@` key, no unreachable entry. Commit
  accepts v1 and v2 for now.
- **S2.2 (≈ 250).** The two producers emit v2: `buildReviewBriefView`
  (`cmd/ailang-worldd/episode_present.go:254`) and `buildScheduledReviewBriefView`
  (`host/daemon/scheduler_present.go:95`), with their tests.
- **S2.3 (≈ 250).** The migration, with read compatibility and no rewrite. New commits must be v2.
  A stored `world/a2ui-view/v1` revision is read by #824's validator, kept from here on as the
  read-only decoder for that schema and bound to the same laws by S1's tests. It is served as
  what it is, never as a v1.0 payload, and its revision number continues on the next commit. The
  readers then see both schemas and choose by `view.schema`: `app.js:4234, 5251` and
  `confirm.js:503`.
- **S2.4 (≈ 250).** Resolve at commit. The daemon supplies the sets: every object reference
  through `checkedEdge` (`host/daemon/workbench.go:184`), every output reference against the
  episode's outputs of the same state. Then `objectRefResolves` and `outputRefResolves` refuse. A bound object
  reference sits at one of five sites: a text span, a checklist state, a timeline event, a chart
datum and an `object-link`. A `media` entry's `blobUrl` is an output reference as well: the `path`
  value inside it must equal the entry's `outputRef` and pass `outputRefResolves` (§9, question 4).

**Why read compatibility:** stored views cannot be enumerated across episodes (V56), so they
cannot be rewritten in one pass, and one unreadable revision already fails the whole episode's
read (V55). Whether the operator's store holds any v1 revision is UNMEASURED; the default
assumes it does, because both producers publish on every finish.

**S3 — the renderer (≈ 825 lines).** Needs S2.1.

- **S3.1 (≈ 200).** The converter in `a2ui.js`: the flat list (either stored shape) to the
  renderer's nested form, with node-harness rows.
- **S3.2 (≈ 175).** The client fails closed and labels a missing grade `UNSUPPORTED` (V63);
  both mount sites stop passing empty sets (V44); a JS↔Go binding test on the refusal-reason
  strings.
- **S3.3 (≈ 200).** The context served with the view: the resolved set, real grades and the
  CLAIMED flags, computed by the daemon.
- **S3.4 (≈ 250).** The two fixtures of §3.4 and the stock projection. Fixture (a) is the
  `createSurface` message of §3.4 (a); fixture (b) is the same view after the projection. Each
  is checked by its rules of §3.4, and each rule by its mutants (A16a, A16b). The reference
  validator's run on both is recorded before the pick.

**S4 — the agent's channel (≈ 1,050 lines).** Needs S2.4 and S1.3, and S4.0's answer before S4.1.

- **S4.0 (a probe; no product code).** Measure the question of §4.1 with a command and record
  the answer in the sprint's log: drive `persistEpisodeView` from behind `Coordinator.Dispatch`
  and find whether an episode-local revision and a tombstone can be expressed with A17 to A20
  intact, and how a resend is recognised. A **no** stops S4, and the exception goes to the
  charter.
- **S4.1 (≈ 250).** `propose_view` and `delete_view` as descriptors on the path of §4.1:
  admitted by the coordinator, verified by the S1/S2 validator and S2.4, committed, then recorded
  by the storage adapter. No MCP handler writes the view store.
- **S4.2 (≈ 250).** The live event, with its golden test; redraw of the open view, coalesced to
  one redraw per 5 s.
- **S4.3 (≈ 250).** The human's answer: `choice` becomes a decision packet and `action-button` a
  transition proposal.
- **S4.4 (≈ 250).** §2's guidance in `plugins/ailang-world/`, two worked examples, and a
  `docs/QUICKSTART.md` section that builds a payload.

**S5 — the front card (≈ 500 lines).** Needs S3.

- **S5.1 (≈ 250).** The revision current at each state, tombstones, "needs you" and thumbnails.
- **S5.2 (≈ 250).** The quiet line, and `/surface/static` rendering a view behind `approvalRoute`.

**Named agents (§2a) stay a separate row.**

## §7 Acceptance

Each item names the slice that closes it and the mutation that kills its test (coding-standards S6).

**DONE in #824 (`3cc1ba3c`, `1acc7584`).** The named tests were not re-run one by one here; each
mutant is named so S1.3 confirms the test is load-bearing.

- **D1.** A component outside the 15, and each App Mode input, is refused
  (`TestValidateA2UIViewRejectsUnknownAndAppInputComponents`). *Mutant:* allow `"modal"`.
- **D2.** The caps, a cycle and a dangling child are refused
  (`TestValidateA2UIViewLimitsAndGraph`). *Mutant:* raise the component cap to 201.
- **D3.** HTML, script, an external URL and CSS are refused (`TestValidateA2UIViewSecurityBans`).
  *Mutant:* drop the URL-scheme pattern.
- **D4.** A grade in the payload is refused with the reason `grade value in payload is
  unrepresentable` (measured, V41). *Mutant:* delete the grade check.
- **D5.** A ninth view is refused, and a changed revision fails its digest check
  (`TestEpisodeViewsAuthAndValidationRefusals`, `TestNextA2UIViewRevisionAndTamperDetection`).
  *Mutant:* raise the cap to 9.
- **D6.** The read route is behind `approvalRoute` (`TestSurfaceEpisodeViewsSecurityAndFailClosed`).
  *Mutant:* drop the wrap.

**S1:**

- **A1.** The catalog document satisfies the v1.0 catalog rules and names the same 15 as Go,
  the sketch and the client (V69), and sets no `additionalProperties` in a component definition
  (§3.3). *Mutants:* add `"modal"` to the document — the set-equality test
  reds; delete `$defs.anyFunction` — the shape test reds; add
  `"additionalProperties": false` to one component — the A16a fixture reds.
- **A2.** Every law's `ensures` verifies on the pinned binary: 14 of 14 (V47). *Mutant:*
  delete the `ensures` from `rootIdOk` — the by-name gate leg reds.
- **A3.** Every inline row replays through the Go mirror of the same name: 55 rows in the view
  sketch, plus the reused rows of `viewOk`, `viewCountOk` and `nameByteOk`. *Mutant:* change Go
  `depthOk`'s upper bound to 17 — `Replay` reds on the `(17, false)` row.
- **A4.** The `.ail` law and `ValidateA2UIView` agree on every shared fixture. *Mutant:* as A3 —
  the first and the third reader both red.
- **A5.** The ratchet asks the question for the validator: an exported pure function with neither
  a bound test nor an exemption fails `host/lawratchet`. *Mutant:* add one such function — the
  ratchet reds.

**S2:**

- **A6.** A v1.0-shaped entry commits; an entry with `type`, nested `props`, a `root` field or
  an `@` key is refused once S2.3 lands. *Mutant:* let the v2 decoder accept `props` — the
  refusal test reds.
- **A7.** A property the catalog document does not declare for its component is refused, for
  example `action` on `action-button`. *Mutant:* skip the property check for one component —
  its fixture reds.
- **A8.** A v1 revision written before S2.3 still reads after it, under its own schema, and the
  next commit of that purpose continues its revision numbers. *Mutant:* apply the v2 decoder to
  a v1 revision — the legacy test reds.
- **A9.** Both producers emit v2 and their views commit. *Mutant:* change one producer's
  `component` key back to `type` — its test reds.
- **A10.** A bound reference whose target is missing is refused at commit, at each of the five
  binding sites, with the validator's reason. One fixture per site: a text span, a checklist
  state, a timeline event, a chart datum and an `object-link`. An `object-link` with a dangling
  reference, or a `media` or `output-link` naming a path that is not an output of the same
  state, is refused in the same way. So is a `media` entry whose `blobUrl` names a path other than
  its `outputRef` (§9, question 4). *Mutants:* remove the `objectRefResolves` call from the walk
  — each of the five fixtures reds; remove the `blobUrl` check — the `blobUrl` fixture reds.

**S3:**

- **A11.** A stored v2 view renders in the app's tab. The client accepts a path of 17 entries
  and refuses 18 (measured for the nested form, V43). *Mutant:* count depth from 1 in the
  converter — the 17-entry row reds.
- **A12.** An object-link with no resolved set supplied renders REFUSED, and a missing grade
  renders `UNSUPPORTED`. *Mutants:* revert `a2ui.js:117` to `return true` — the REFUSED row
  reds; revert `:486` to `UNVERIFIED` — the label row reds.
- **A13.** The refusal-reason strings extracted from `a2ui.js` equal `host/surface`'s.
  *Mutant:* change one string in `a2ui.js` — the binding test reds.
- **A14.** Unbound text, an unbound checklist state, an unbound timeline event and unbound chart
  data render CLAIMED from the served context. One rule holds at all five binding sites, as the
  law's comment says. A bound reference whose target is missing **at commit** is refused and never
  becomes a revision (A10). A bound reference whose target was **removed after commit** renders
  UNAVAILABLE, never CLAIMED. *Mutants:* drop the claimed flags from the response — the CLAIMED
  test reds; mark a bound span whose target was removed CLAIMED — the UNAVAILABLE test reds.
- **A15.** `grade-badge` shows the object's real grade from the daemon's context. *Mutant:*
  serve an empty grade map — the real-grade test reds.
- **A16a. World-catalog conformance.** The stored `components` list of fixture (a), placed
  unchanged in a `createSurface` message under `catalogId: world/a2ui-catalog/v1`, passes rules
  R1 to R5, and its entries keep World's names. The check is those rules, read from the pinned
  files; it is not schema validation (§9, question 8). *Mutants:* write `type` instead of
  `component` in one entry; give one entry a property that World's catalog does not declare —
  each turns R5 red.
- **A16b. The stock projection.** The projection of fixture (b) passes rules R6 to R8: every
  entry names a stock component, carries only properties that component declares, and sits
  under the Basic Catalog's id. *Mutants:* emit `text` where `Text` is due — R6 turns red; carry
  `spans` on a projected `Text` — R7 turns red; set World's `catalogId` — R8 turns red. Before
  the pick, the executor runs fixture (a), fixture (b) and every mutant under the reference
  validator, in scratch, and records the run: each fixture valid, each mutant refused (V75 is
  this revision's run, on a stand-in catalog for (a)). Drawing fixture (b) in a live stock
  renderer is UNMEASURED and is attended (§9, question 9).

**S4:**

- **A17.** `propose_view` refusals return the validator's problems verbatim, and a revision
  records the session that proposed it, not a fixed string (today every agent is recorded as
  `"agent"`, V73). **Failed verification leaves the store unchanged:** after a refused proposal
  the episode's heads, its revision count and the world's head are what they were. *Mutants:*
  replace the problems with "invalid view" — the reason-equality test reds; record the actor as
  `"agent"` — the attribution test reds; move a head before verification has finished — the
  store-unchanged test reds.
- **A18.** `action-button` yields a transition proposal and `choice` a decision packet; neither
  produces an effect. *Mutant:* make `propose_view` call a transition directly — the
  effect-delta test reds; add a store write to the MCP handler — a test that the handler
  package names no store routine reds.
- **A19.** A view updated three times has three revisions, and coalescing drops none. **A retry
  creates no duplicate:** a proposal delivered a second time, after the answer to its first
  delivery was lost, leaves the revision count where the first delivery left it. **Every committed
  proposal has exactly one revision**, including one whose recording was interrupted and finished
  by a later delivery. **A tombstone follows the same path** (§4.1): it is verified and refused as a
  proposal is, and it is attributed as a proposal is. *Mutants:* coalesce commits instead of
  redraws — the revision-count test reds; skip the check for a resend — the resend test records a
  second revision and reds; give a tombstone a path that skips verification — the tombstone's
  refused-proposal test reds.
- **A20.** `world.view.a2ui` joins the closed CUSTOM table with a golden test. **Exactly one
  such event is emitted for each committed revision:** none for a refused proposal, none for a
  resend that is answered from the journal. *Mutants:* remove the name from `customNames` —
  `host/agui/agui_test.go` reds; emit the event from the storage adapter as well as from the
  commit — the count test sees two and reds.

**S5:**

- **A21.** `/surface/static` is behind `approvalRoute`: a request whose Host is outside the
  allowed origins is refused 421 before the handler runs. *Mutant:* drop the wrap — the 421
  test reds.
- **A22.** An episode with no view shows the one quiet line and no empty box. *Mutant:*
  render a placeholder — the quiet-line test reds.
- **A23.** The front card at each state shows the revision current at that state. *Mutant:*
  serve the latest revision for every state — the per-state test reds.

**Attended:**

- **A24.** A real agent, given §2's guidance, makes a plan view on a task with several steps and
  keeps it current, and makes no view on a one-line fix.

**§2a (separate row; unchanged from r2):** A25 — a record failing its schema shows "no report"
with the validator's reason; A26 — an out-of-catalog template is refused at install; A27 — an
old state renders with its recorded template version; A28 — a role's score is attributed and no
object's grade changes.

## §8 Order and dependencies

- **S1** has no unmet dependency. **S2** needs S1.1 and S1.2. **S3** needs S2.1. **S4** needs
  S2.4 and S1.3. **S5** needs S3.
- **Row 276 (App Mode)** says it needs "row 151 (renderer and validator)". #781 (`6021fa32`) and
  #824 supply both as built. S1 and S2 make the validator law-bound and conformant.
- **A2UI version:** v1.0, pinned by content at google/A2UI `238bc7c2`. The two files r4 pinned
  have the same digests today (V50).
- **Named agents (§2a) are a separate build row**, right after row 151, off the 1.0 path.
- **Row 150's demo seed** may gain one agent view, unchanged.

## §9 Open questions

Questions 2, 4 and 8 are settled in r6. The others stay open, and the loop proceeds on each
one's narrow default.

1. **Do v1 revisions exist in the operator's store?** UNMEASURED: no command lists revisions
   across episodes (V56). *Default:* assume they do and keep read compatibility (S2.3).
2. **Is #824's store commit the charter's "commit"? Settled in r6, and blocking for S4.** It
   is not a commit route of its own. An agent's proposal is admitted, verified and committed on
   the coordinator path, and the store routine only records the result afterwards (§4.1). There
   is no default to fall back to. If the path cannot express an episode-local revision or a
   tombstone, S4 stops, and the exception goes to Mark as a charter ruling.
3. **Should `catalogId` be a URI?** *Default:* keep `world/a2ui-catalog/v1` (§3.3). Revisit if
   World serves the catalog at an address it owns.
4. **A blob URL in the committed view.** #879 puts a relative `/surface/blob?…` path in `media`
   (V64), built from the same path as the entry's `outputRef`; r4 said never a URL in the payload.
   *Settled in r6:* `blobUrl` is an output reference. At commit its `path` value must equal the
   entry's `outputRef` and pass `outputRefResolves` against the episode's outputs of the same state
   (S2.4, A10). That check lands in S2.4, which S4 already needs. So no agent can commit a
   `blobUrl` before it is checked.
5. **Kebab-case or stock PascalCase names?** *Default:* keep the client's 15 kebab-case names.
6. **`@accessibility` labels?** v1.0 allows them. *Default:* refuse until a component needs one.
7. **Does a tombstone free a slot in the 8-view cap?** *Default:* no. The cap counts purposes
   ever named, which is what #824 counts (V55).
8. **How the S3.4 fixtures are checked.** *Settled in r6: by the rules R1 to R8 of §3.4, with no
   new dependency.* Real schema validation is not free on any of its three roads. World has no
   JSON Schema validator (V58). The one Go validator in the local module cache does not load the
   pinned `common_types.json` (V76). The validator the A2UI spec tests itself with is `ajv`, an npm
   package, and nothing in World's tests pins it (V74). So each rule is a line of test code with
   its expected value written beside it, and a command in §10 read that value from the pinned
   files. **The tree does not perform schema validation, and nothing in it claims to.** Before
   the S3 pick, the executor runs both fixtures and every mutant under the reference validator, in
   scratch, and records the run (V75 is this revision's run of it, on a stand-in for fixture (a)).
   Putting a validator in the tree, in Go or in npm, is a dependency decision for Mark. It is not
   a slice default, and the three facts above are what bear on it.
9. **Will a stock renderer draw the stock-projection fixture?** UNMEASURED (V79): this revision
   validated a message and did not render one. *Default:* fixture (b) passes rules R6 to R8 and
   the reference validator's run (A16b), and a live stock render is attended.
10. **Who may see a view?** The `/surface/*` gate is a Host/Origin allowlist, not an ACL: 26 of
    44 `GET /surface` routes sit behind it and 18 do not, including `/surface/static`,
    `/surface/blob` and `/surface/file.json`; the commit route is not behind it (V29, V54). The
    daemon binds loopback only and ships no override flag (V29). *Default:* a view's audience is whoever reaches the operator's
    loopback surface. Per-episode ACLs are a non-goal.
11. **Free text in `choice`?** *Default:* options only. The answer enters a decision packet.

## §10 Verification Log

Rows to V66 were measured at `cba0bd4c` by the r5 designer. In r6 the same designer ran again
the rows a new sentence leans on (V50, V54, V58, V63, V64 and the lines of V31 and V65 that §4.1
cites) and added V41b and V68 to V79. r4 rows that r5 carried and r6 still cites are kept; the
others (V6–V8, V14–V19, V21, V23, V24, V34) are not carried forward. A negative result carries a
positive control from the same run. A fact this revision could not measure is a row that says
UNMEASURED, with the task that measures it. Scratch files were written outside the repo (under
`/tmp`, with the repo's own files overlaid for the Go tests and never edited) and removed.

| # | Claim | Command (cwd = repo root) | Observed (trimmed) |
|---|---|---|---|
| V1 | Worktree at the stated commit — re-measured | `git rev-parse HEAD origin/dev` | both `cba0bd4cd915f6fa497a6eaf38e027d6f762371d` |
| V2 | `propose_view` unbuilt in code — re-measured | `git grep -l propose_view origin/dev -- '*.go' '*.ail' '*.js' '*.json' '*.sh' \| wc -l` | 0. Control, same run: `git grep -l WorldA2UI origin/dev -- '*.go' '*.js' \| wc -l` → 3 |
| V3 | `world/view/a2ui` absent from code — re-measured | `git grep -l world/view/a2ui origin/dev -- '*.go' '*.ail' '*.js' '*.json' \| wc -l` | 0 (7 files under `design_docs/` name either string) |
| V4 | Renderer files — re-measured | `git grep -l WorldA2UI origin/dev -- '*.go' '*.js'` | `host/surfacepage/a2ui_test.go`, `host/surfacepage/app/a2ui.js`, `host/surfacepage/app/app.js` |
| V5 | Sizes — re-measured | `wc -l host/surfacepage/app/a2ui.js host/surfacepage/app/app.js host/surfacepage/a2ui_test.go` | 1296 / 8358 / 474 |
| V10 | `view.json` absent — re-measured | `git grep -l view.json origin/dev -- 'host/**' 'world/**' 'cmd/**' 'packages/**' \| grep -v _test.go \| wc -l` | 0. Control: the same without the filter, for `apps.json` under `host/**` → 4 |
| V11 | Law sketch and drift-test pattern — re-measured | `wc -l design_docs/sketches/appmanifest.ail`; `jq -c '.bindings[] \| select(.test\|test("appmanifest"))' design_docs/semantic-laws.json` | 247 lines; binding `{"source":"design_docs/sketches/appmanifest.ail","laws":"*","test":"host/appmanifest/drift_test.go","func":"TestAppManifestSketchDrift"}` |
| V12 | Law ratchet exists — re-measured | `ls host/lawratchet/` | `lawratchet.go`, `lawratchet_test.go` |
| V13 | Pinned binary — re-measured | `~/.pinned-ailang/v0.64.1/ailang --version` | `AILANG v0.64.1`, `Commit: f43d12e`. Its prompt was read before any `.ail` was written |
| V20 | HUMAN-SURFACE binds this row — re-measured | `grep -n 'load-bearing noun\|UNSUPPORTED' design_docs/HUMAN-SURFACE.md` | `:61` "every load-bearing noun MUST be a link to a typed world object"; `:78` "render an unavailable grade as `UNSUPPORTED`, not as a guessed grade" |
| V22 | Gate wiring for a new sketch — re-measured | `grep -n 'sketches/appmanifest.ail' scripts/verify_ail.sh` | `:182` (allowlist), `:379` (by-name required set), `:559`, `:562` (test leg). A new sketch edits all three |
| V25 | Stock Basic Catalog — re-measured | see V50 | same file and digest as r4 |
| V26 | v1.0 message envelope — re-measured | see V48, V50 | same file and digest as r4 |
| V28 | Client fail-open and label — re-measured | see V63 | unchanged |
| V29 | The `/surface/*` gate — re-measured | `grep -c 'mux.HandleFunc("GET /surface' host/daemon/daemon.go`; `grep 'mux.HandleFunc("GET /surface' host/daemon/daemon.go \| grep -c approvalRoute`; `grep -n 'func (d \*Daemon) approvalRoute' host/daemon/surface_approve.go`; `grep -n 'func isLoopbackHost' host/daemon/daemon.go` | 44 `GET /surface` registrations, 26 behind `approvalRoute`; `/surface/static` `:1269`, `/surface/file.json` `:1279`, `/surface/blob` `:1280`, none of the three wrapped; `approvalRoute` at `surface_approve.go:76`; `isLoopbackHost` at `daemon.go:214`; `daemon.go:798` "M2 is local-first by construction and ships no override flag" |
| V30 | AG-UI CUSTOM names are a closed table — re-measured | `grep -n 'var customNames' host/agui/agui.go`; `git grep -l 'world\.view\.a2ui' origin/dev -- '*.go' '*.js' '*.json' \| wc -l` | `agui.go:16` `customNames = []string{"world.entry.committed"}`; `world.view.a2ui` → 0. Control: `world.entry.committed` in `*.go` → 3 files; `agui_test.go:62` `closed CUSTOM table changed` |
| V31 | The MCP path — re-measured | `grep -n 'allowedDescriptors(\|coord.Dispatch' host/projection/mcp.go`; `grep -c '"id"' packages/se-tools/transitions.json` | `:80` and `:130` admit through `allowedDescriptors`; `:156` `coord.Dispatch`; 21 tools declared (r4: 17) |
| V32 | `checkedEdge` — re-measured | `grep -n 'func (d \*Daemon) checkedEdge' host/daemon/workbench.go` | `:184` |
| V33 | Decision-packet files — re-measured | `ls host/coordinator/decisionpacket.go design_docs/sketches/decisionpacket.ail host/broker/decision_law.go` | all three exist |
| V36 | #824 landed | `git log origin/dev --oneline --grep='#824'`; `git show --no-patch --format='%h %ad %s' --date=short 3cc1ba3c 1acc7584`; `git diff --stat 831fa67a^1 831fa67a \| tail -1` | merge `831fa67a`; both commits 2026-12-06; 5 files, 1,636 insertions |
| V37 | Later landings | `git show --no-patch --format='%h %ad %s' --date=short 0a584ed5 a40bbd96 9ffb1198`; `git log origin/dev --merges --ancestry-path 9ffb1198..origin/dev --reverse --format='%h %s' \| head -1` | `0a584ed5` 2026-12-07 (#879); `a40bbd96` 2026-12-08 (#902); `9ffb1198` 2026-12-06, in merge `6d9c8d67` (#823) |
| V38 | Validator and store sizes | `wc -l host/surface/views.go host/daemon/surface_views.go host/surface/views_test.go host/daemon/surface_views_test.go` | 574 / 404 / 281 / 390 |
| V39 | Schema names, caps and catalog id | `sed -n '27,45p' host/surface/views.go` | `A2UIViewSchema = "world/a2ui-view/v1"`, `A2UIProtocolVersion = "1.0"`, `A2UICatalogID = "world/a2ui-catalog/v1"`; caps 65536, 200, 16, 2, 200, 8 views, purpose 32 |
| V40 | #824's entry shape and closed keys | `sed -n '107,124p' host/surface/views.go`; `grep -n DisallowUnknownFields host/surface/views.go` | `A2UIComponent{ID, Type, Children []string, Props map[string]any}` at `:107`; `A2UIView{Schema, Version, CatalogID, Purpose, Title, Root, Components}`; `DisallowUnknownFields` at `:176` |
| V41 | What the validator accepts and refuses | a scratch test calling `ValidateA2UIViewStruct` and `ValidateA2UIView`, run with `go test -overlay <file outside the repo> ./host/surface/` | path of 15, 16 or 17 entries → accepted; 18 → `exceeds nesting depth 16`; `object-link` with an unknown reference → accepted; `media` with a non-output path → accepted; a bound text reference that is missing → accepted; an entry nothing reaches → accepted; `{"@path": …}`, `{"@call": …}` and `{"action": {"event": …}}` properties → accepted; purpose `plan` accepted, `Plan`, `-plan`, `plan_2` refused, length 32 accepted and 33 refused; a grade in the payload → `grade value in payload is unrepresentable`; an entry with a `component` key → `json: unknown field "component"` |
| V41b | #824 on a chart with no series | the scratch test of V41, re-run for r6 (`go test -overlay <overlay file under /tmp> ./host/surface/ -run TestR6ScratchSurface`), with a chart as the tested entry | 1 series (control) → accepted; `{"kind":"bar","series":[]}` → `a2ui view: components[1] (ch): chart requires at least 1 series`; no `series` key → the same refusal. `chartSeriesOk` says 1 or 2 (its rows include `(0, false)` and `(1, true)`) |
| V42 | The validator takes no set to resolve against | `grep -c 'resolved\|outputs' host/surface/views.go`; `grep -n '^func ValidateA2UIView' host/surface/views.go` | 0. Control: `grep -c components host/surface/views.go` → 11. Signatures at `:164` and `:201` take only the payload |
| V43 | The renderer's form, and that a stored view does not render | `node <script> host/surfacepage/app/a2ui.js` calling `validateView` and `renderViewHTML`; `grep -c 'node\.props' host/surfacepage/app/a2ui.js`; `sed -n '226p' host/surfacepage/app/a2ui.js` | a three-entry view in #824's shape: `ok=false`, problems `component must be an object` twice, rendered text `REFUSED invalid component must be an object … CLAIMED UNVERIFIED`; a nested path of 17 entries → accepted, of 18 → `nesting depth exceeds 16`; `node.props` → 0; roots are walked at depth 0 (`:226`) |
| V44 | The front end mounts stored views with empty sets | `grep -n 'A2UI.mountView(\|resolvedObjects:' host/surfacepage/app/app.js`; `sed -n '4971p' host/surfacepage/app/app.js` | mounts at `:4134` and `:4971`; `resolvedObjects: new Set()` at `:4139` and `:4976`; mode `'app'` |
| V45 | No catalog document in the tree | `git ls-tree -r origin/dev --name-only \| grep -iE 'catalog.*json\|viewlaw' \| wc -l`; `git grep -n 'A2UICatalogID\|a2ui-catalog' origin/dev -- '*.go' '*.js' '*.json' '*.ail'` | 0. Control: the same listing for `a2ui` → 3 files. The id exists as a constant (`views.go:30`) used at `views.go:188, 208, 503`, `episode_present.go:397` and `scheduler_present.go:249`; no `.json` file |
| V46 | No `.ail` view law; three laws already exist | `ls design_docs/sketches/ \| grep -c viewlaw`; `grep -n '^export func viewOk\|^export func viewCountOk\|^export func nameByteOk\|^export func nameLenOk' design_docs/sketches/appmanifest.ail`; `sed -n '39p;45p;245p' design_docs/sketches/appmanifest.ail` | 0. Control: 16 `.ail` sketches. `appmanifest.ail:221` `viewOk`, `:244` `viewCountOk`, `:44` `nameByteOk`, `:38` `nameLenOk`; `nameLenOk` is 1–51; `viewCountOk` is 0–8; `nameByteOk` is r4's byte rule |
| V47 | The Appendix A sketch passes the pinned gate | the text between Appendix A's two fence lines, written line for line to a scratch file `sketches/viewlaw.ail`; from that scratch copy of `design_docs` (with `appmanifest.ail` copied beside it): `~/.pinned-ailang/v0.64.1/ailang check sketches/viewlaw.ail`; `… ailang ai-check -strict sketches/viewlaw.ail`; `… ailang test sketches/viewlaw.ail`; file removed | r6's text is sha256 `7e7e150e9e9afad9e296b1b5ae26be3faac0c5b55bae413e5934353d2213b2b2`; `✓ No errors found!`; `outcome: verified`, `obligations: 14`, `verified: 14`, `errors: 0`, `skipped: 0`; `69 tests: 69 passed, 0 failed, 0 skipped`; all three exit 0, in r5 and again in r6 on the same results. The gated text: 152 lines, 14 laws, 55 inline rows. r6's text differs from r5's in one comment word (`r5` to `r6`); the two differ on one line. In r5, after removal: 16 sketches, and the design doc was the only changed file. r5 could not explain the line count of one copy (213), so a digest replaces the count |
| V48 | The v1.0 `Component` entry | `curl` the four files under `specification/v1_0/` and `catalogs/basic/` at `238bc7c2`, then `jq -c '.["$defs"].Component \| {allOf: [.allOf[] \| (."$ref" \| tostring)], unevaluatedProperties}' agent_to_renderer.json`; `jq -c '.["$defs"].ComponentCommon \| {properties: (.properties\|keys), required}' common_types.json` | `allOf` = `ComponentCommon`, the catalog's `anyComponent`, and `component` not `Surface`; `unevaluatedProperties: false`; `ComponentCommon` keys `@accessibility`, `@catalogId`, `@metadata`, `id`; `required: ["id"]` |
| V49 | The v1.0 catalog document rules | `jq -c '{required, additionalProperties, defsRequired: .properties["$defs"].required}' catalog_definition.json`; `jq -r '.properties.protocolVersion.default' catalog_definition.json` | `required: ["catalogId"]`, `additionalProperties: false`, `$defs` requires `anyComponent` and `anyFunction`; `protocolVersion` defaults to `0.9` |
| V50 | Pinned stock catalog, and r4's digests unchanged — re-run in r6 | `shasum -a 256` on the fetched `agent_to_renderer.json` and `catalog.json`; `jq -c '{ncomp: (.components\|keys\|length), nfunc: (.functions\|keys\|length)}' catalog.json`; `jq -c '.components.Text \| {props: (.properties\|keys), required}' catalog.json` | `2f575f78…823761d` and `d4ce11f8…cbfa9` (r4's V25 and V26); 18 components, 14 functions; `Text` properties `component, text, variant, weight`, `required: ["component", "text"]`, `component: {const: "Text"}` |
| V51 | v1.0's root, catalog-id and children rules | `jq -r` on the `description` fields of `updateComponents`, `createSurface.catalogId` and `components.Row.properties.children` | "One of the components in one of the components lists MUST have an 'id' of 'root'"; "It is recommended to prefix this with an internet domain that you own"; "Children cannot be defined inline, they must be referred to by ID" |
| V52 | Nothing emits the v1.0 message envelope | `git grep -l 'createSurface\|updateComponents' origin/dev -- '*.go' '*.js' '*.json' '*.ail' \| wc -l` | 0. Control: files naming `episode-views.json` in `*.go` and `*.js` → 11 |
| V53 | The producers and consumers that change | `grep -n 'func buildReviewBriefView\|CatalogID:  surface.A2UICatalogID' cmd/ailang-worldd/episode_present.go`; `grep -n 'func buildScheduledReviewBriefView\|persistEpisodeView(ctx' host/daemon/scheduler_present.go`; `grep -n 'episode-views' host/surfacepage/confirm/confirm.js` | `buildReviewBriefView` at `:254`; `buildScheduledReviewBriefView` at `:95`, which calls `persistEpisodeView` at `:79`; `confirm.js:503`. Both producers build `card, checklist, column, grade-badge, list, row, text` and use `children` |
| V54 | The commit route and who it records | `grep -n 'episode-views.json' host/daemon/daemon.go`; `grep -n 'd.resolver.ResolveContext\|persistEpisodeView(r.Context(), episode, view, "agent")' host/daemon/surface_views.go` | `:1287` the GET, wrapped in `approvalRoute`; `:1288` the POST, not wrapped; the session resolver at `:200`; the actor is the fixed string `agent` at `:242` |
| V55 | Store names, the 8-view cap and the read path | `grep -n 'EpisodeViewRevisionV1  *=\|len(purposes) >= surface.MaxA2UIViewsPerEpisode' host/daemon/surface_views.go`; `sed -n '391,398p' host/daemon/surface_views.go` | `world/a2ui-view-revision/v1`; the cap counts distinct purposes at `:110`; a revision that fails validation at `:397` returns an error for the whole episode |
| V56 | No command lists stored views across episodes | `git grep -l 'ListRegistryHeads\|ForEachRegistryHead\|ListHeads' -- 'host/store/*.go' \| grep -v _test \| wc -l`; `grep -n '^func (s \*Store) Scan' host/store/scan.go` | 0. Control: `GetRegistryHead` → 1 file. Only `ScanUnreadableLog` (`:54`) and `ScanUnreadableWorlds` (`:100`) exist |
| V57 | The catalog id is part of every revision's digest | the scratch test of V41, comparing digests of two views that differ only in `catalogId`; `grep -n 'json.Marshal(view)\|rev.Digest != wantDigest' host/surface/views.go` | digests differ (`false`); the digest is the marshal of the view at `:486`; a stored digest is re-checked at `:570` |
| V58 | No JSON Schema validator is available | `grep -ic 'jsonschema\|santhosh-tekuri\|kaptinlin\|xeipuuv' go.mod` | 0. Control: `grep -c '^module ' go.mod` → 1 |
| V59 | The ratchet does not cover the validator | `jq -r '"\(.ratchet.scope\|length) globs, \(.bindings\|length) bindings, \(.ratchet.exempt\|length) exemptions"' design_docs/semantic-laws.json`; `jq -r '.ratchet.scope[]' design_docs/semantic-laws.json \| grep -c 'host/surface'`; `grep -c 'views.go\|host/surface\|a2ui\|viewlaw' design_docs/semantic-laws.json` | 12 globs, 26 bindings, 91 exemptions; `host/surface` in the scope → 0; the ledger names the validator, the catalog or the law → 0. `grep -c '^func [A-Z]' host/surface/views.go` → 7 exported functions |
| V60 | How row 275 binds a law to Go | `git log origin/dev --oneline --grep lawratchet \| tail -1`; `grep -n '^func Load\|^func Pick\|^func Replay' host/sketchtest/sketchtest.go` | `0c7142b9` "the law ratchet — no new policy function in Go without an .ail law or a written reason"; `Load :39`, `Pick :89`, `Replay :107`; `sketchtest.go:9` "Sketches whose rows hold lists keep their own richer parser" (`host/broker/execargs_drift_test.go`) |
| V61 | A sketch file cannot land alone | `ls design_docs/sketches/*.ail \| wc -l`; `sed -n '181,197p' scripts/verify_ail.sh \| grep -c '\.ail'`; `sed -n '315,319p' scripts/verify_ail.sh` | 16 files, 16 allowlist entries; the gate fails when the two differ and says the allowlist must be edited "in the SAME commit". So Appendix A is gated and removed here; S1.2 lands both |
| V62 | #824's tests are green at this commit | `go test ./host/surface/ ./host/daemon/ ./host/surfacepage/ -run 'A2UI\|EpisodeViews\|SurfaceEpisodeViews\|NextA2UIView'`; `go test ./host/lawratchet/` | `ok` for all three packages; `ok` for the ratchet (1.0 s) |
| V67 | A Go test already runs the pinned binary | `sed -n '45,47p;1153p' cmd/ailang-worldd/demo_test.go` | reads `AILANG_BIN` and fails `required AILANG_BIN absent`; runs `AILANG_BIN check approve.ail` |
| V63 | The client hardenings are still open | `grep -n 'if (!resolved) return true\|UNVERIFIED' host/surfacepage/app/a2ui.js`; `grep -c UNSUPPORTED host/surfacepage/app/a2ui.js` | `:117` and `:486`; 0 |
| V64 | A blob URL is committed inside a view | `grep -n 'blobUrl\|/surface/blob' cmd/ailang-worldd/episode_present.go`; `grep -c blobUrl host/surface/views.go` | `:346` puts `blobUrl` in a `media` component; `:612` builds `"/surface/blob?" + …`; the validator names `blobUrl` 0 times (it refuses `url` and `src`). Control: `grep -c 'media refuses url' host/surface/views.go` → 1; r6: `sed -n '345,346p' cmd/ailang-worldd/episode_present.go` shows `"outputRef": m.Path` and `"blobUrl": buildEpisodeBlobURL(rep.Episode, m.Path)`, one path for both |
| V65 | The charter's ruling and row | `grep -n '^| D-WORLD-143' design_docs/world-mission.md \| cut -c1-40`; `grep -n '^151\. ' design_docs/world-mission.md \| cut -c1-12`; `git log origin/dev --oneline --grep='Merge pull request #781 '` | `:1123` `D-WORLD-143 \| RESOLVED`; its text ends "**ANSWERED — A:** commit a v1.0-conformant flat component list under a real World catalog document"; row 151 at `:6313`; #781 merged as `6021fa32` |
| V66 | The v1.0 files were fetched from the pinned commit | `curl -sS -o <file> -w '%{http_code} %{size_download}' <raw URL>` for each of the four files | `200` and 8968, 13111, 9997 and 41967 bytes. The repository answered as `a2ui-project/a2ui`; the commit and the digests are r4's |
| V68 | Which v1.0 messages carry `components` | on the fetched `agent_to_renderer.json` (V66): `jq -c '.["$defs"] \| {create: .CreateSurfaceMessage.properties.createSurface.properties \| keys, update: .UpdateComponentsMessage.properties.updateComponents.properties \| keys}'`; `jq -c '.["$defs"].CreateSurfaceMessage \| {required, additionalProperties, version: .properties.version}'`; `curl` for `json/server_to_client.json` and for the two files beside it | `create`: `catalogId components dataModel metadata sendDataModel surfaceId`; `update`: `components surfaceId`. `CreateSurfaceMessage` requires `createSurface` and `version`, allows no other key, and fixes `version` to `"1.0"`. `updateComponents` requires `surfaceId` and `components` and says one entry MUST have the id `root`. `server_to_client.json` does not exist at this commit (404); the two files beside it answer 200 |
| V69 | The client, Go and the law name the same 15 | three extracts, sorted into files under `/tmp`: `sed -n '/^  const BASE_CATALOG/,/\]));/p' host/surfacepage/app/a2ui.js \| grep -oE "'[a-z-]+'" \| tr -d "'"`; `sed -n '/^var a2uiClosedCatalog/,/^}/p' host/surface/views.go \| grep -oE '^\s+"[a-z-]+":' \| tr -d ' \t":'`; `sed -n '/^export func viewOk/,/^$/p' design_docs/sketches/appmanifest.ail \| grep 'v == ' \| grep -oE '"[a-z-]+"' \| tr -d '"'`; then `wc -l` and `cmp` on each pair. The Go names were also read from the function itself, in the V41b test | 15, 15 and 15 names; each `cmp` reports no difference. From the function: `action-button card chart checklist choice column grade-badge list media object-link output-link row table text timeline`. Control: `modal` added to a copy of the law's list → `cmp` reports a difference. A first pattern of mine also caught the `v` of `v ==` and gave 16; the pattern above is the corrected one |
| V70 | `nameByteOk` and `purposeLenOk` give #824's answers on the purpose cases of V41 | a scratch driver `sketches/r6replay.ail` importing `nameByteOk` from a copy of `appmanifest.ail` and `purposeLenOk` from the extracted Appendix A. One law per case; its row passes the case's bytes, and its body applies `nameByteOk` to each argument and `purposeLenOk` to the length. `~/.pinned-ailang/v0.64.1/ailang check`, `ai-check -strict` and `test` on it | `✓ No errors found!`; `outcome: verified`, `obligations: 4`, `verified: 4`, `counterexample: 0`; `8 tests: 8 passed, 0 failed`. `plan` → true; `Plan`, `-plan` and `plan_2` → false. Control: the `plan` row's answer changed to false → `7 passed, 1 failed`. The length half is `purposeLenOk`'s own rows, `(32, true)` and `(33, false)`. #824's answers on the same strings: `plan` and a name of 32 letters accepted; `Plan`, `-plan`, `plan_2` and 33 letters refused |
| V71 | Where the front end fetches stored views | `grep -n 'episodeViewsPath\ \|getJSON(viewsURL\ \|getJSON(viewsPath\ \|episode-views\.json' host/surfacepage/app/app.js`; `grep -c 'episode-views\.json' host/surfacepage/confirm/confirm.js` | `:1967` defines `episodeViewsPath`, and `:1970` holds the path. The first fetch is `:4233` (`:4226` builds its URL); the second is `:5249` (`:5230`). r5's `:4234` and `:5251` are the lines that check the response's schema, not the fetches. Control: `confirm.js` → 1 |
| V72 | The three write paths, by line, and the charter's words | `grep -n 'authority.FromContext(r.Context())\|decodeCommit(request)\|d.commits.AppendIntent(ctx\|d.commits.Commit(ctx' host/daemon/handlers.go`; `grep -n 'mintTask()\|coord.Dispatch' host/projection/mcp.go`; `grep -n 'OnCommitted(call.EpisodeID)\|validateCall(call)\|GetReceipt(ctx, id)\|transitionreg.Bind(\|bound.Check(p)\|parseOutput(res.Stdout)\|appendAndCommit(ctx' host/coordinator/coordinator.go`; `grep -n 'ResolveContext(lctx\|writeAPIError(w, "Forbidden"\|ValidateA2UIView(raw)\|NextA2UIViewRevision(\|CompareAndSetRegistryHead' host/daemon/surface_views.go`; `sed -n '6313p' design_docs/world-mission.md \| grep -oE 'proposes an A2UI surface as a typed world object \([^)]*\) through propose → verify → commit'` | `/v1/commit`: `:775` the binding is required, `:806` every reference is parsed, `:823` the intent is appended, `:828` the commit. MCP: `:152` the task id is minted, `:156` `Dispatch`. Coordinator: `:316` `OnCommitted`, `:322` R1, `:347` the receipt (R15), `:370` `Bind`, `:384` `Check`, `:411` R12, `:416` the commit. Store: `:131` the revision, `:149` and `:175` the two compare-and-set writes, `:200` the credential, `:222` the refusal of a credential bound to another episode, `:237` the validator. Charter row 151: "an agent proposes an A2UI surface as a typed world object (`world/view/a2ui/<name>`) through propose → verify → commit" |
| V73 | Today's store write path, end to end | a scratch test in the daemon package, overlaid as in V41b (`go test -overlay … ./host/daemon/ -run TestR6ScratchWritePath`): posts to `POST /surface/episode-views.json` on a test daemon, reading `GET /surface/episode-views.json` after each step | before: `viewCount=0`. A view with a zero-series chart → 400 `InvalidView`, then `viewCount=0`. A valid view with no credential → 401 `SessionAbsent`, then `viewCount=0`. The valid view with its session's credential → 201, revision 1, actor `"agent"`, no `previous`. The same body again → 201, revision 2, `previous` set. The read then shows one head, at revision 2 |
| V74 | How v1.0 ties an entry to a catalog; what the stock catalog declares; how the spec's suite validates | on the fetched files: `jq -c '.["$defs"].Component \| {allOf: [.allOf[] \| (."$ref" \| tostring)], unevaluatedProperties}' agent_to_renderer.json`; `jq -c '.["$defs"].ComponentsList \| {type, minItems, items}' agent_to_renderer.json`; `jq -c '[.components[] \| has("additionalProperties")] \| {with_addl: (map(select(.)) \| length), total: length}' catalog.json`; `jq -r '.catalogId' catalog.json`; `jq -c '.components \| to_entries \| map({k: .key, props: (.value.properties \| keys), req: .value.required})' catalog.json`; `jq -c '.components.Text.properties \| {variant: .variant.enum}' catalog.json`; from `specification/v1_0/test/`: `grep -n 'BASIC_CATALOG_FILE =\|catalog\["\$id"\]' run_tests.py` and `jq -c '.dependencies' package.json` | `Component` is `allOf` of `common_types.json#/$defs/ComponentCommon`, `catalog.json#/$defs/anyComponent` and `component` not `Surface`, with `unevaluatedProperties: false`. `ComponentsList` is an array of `Component` with `minItems: 1`. 0 of 18 stock components set `additionalProperties`. The stock `catalogId` is `https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json`. `Text` declares `component, text, variant, weight` and requires `component, text`; `variant` is `caption` or `body`. `Row` and `Column` declare `align, children, component, justify, weight`; `List` declares `align, children, component, direction, weight`; the three require `component, children`. `Card` declares `child, component, weight` and requires `component, child`. The suite names the catalog at `catalogs/basic/v1/catalog.json` (`run_tests.py:33`), rewrites its `$id` (`:110`) and depends on `ajv-cli ^5.0.0` and `ajv-formats ^3.0.1`; it validates with `ajv validate --spec=draft2020 --strict=false` |
| V75 | Conformance and the mutants under the reference validator | in scratch under `/tmp`: `npm install ajv@8 ajv-formats@3` (the cache kept under `/tmp`; nothing installed globally); then a script that mirrors the suite's call (`ajv/dist/2020`, `strict: false`, `ajv-formats`, `agent_to_renderer.json` and `common_types.json` added as references, one catalog aliased as `catalog.json`). Twelve `createSurface` messages | `ajv 8.20.0`. Stock catalog aliased: `Column` + `Text` valid; `Text` changed to `text` → refused at `/createSurface/components/1/component` (`must be equal to constant`); `spans` added to `Text` → refused (`must NOT have unevaluated properties`). A stand-in catalog written for this run (two components, `text` and `column`; it is not World's document): `column` + `text` under `world/a2ui-catalog/v1` is valid when its components set no `additionalProperties`; the same stand-in with `additionalProperties: false` on each component, as r5 §3.3 specified → refused (`must NOT have additional properties`); an undeclared property → refused; an entry without `id` → refused. World names under the stock alias → refused; stock names under the stand-in → refused |
| V76 | A Go validator was tried, and did not load the pinned schema | in a scratch module outside the repo: `go get`, then `go run`, of a probe importing `github.com/santhosh-tekuri/jsonschema/v6@v6.0.2`, the one validator in the local module cache. The probe adds `agent_to_renderer.json` and `common_types.json` as resources | `go get` from the proxy failed on the proxy's certificate (`x509: OSStatus -26276`; this sandbox). From the local cache the probe loaded `agent_to_renderer.json` and then stopped at `common_types.json`: `invalid propertyName '^[\p{XID_Start}_][\p{XID_Continue}]*$'` is `not valid regex`. So this candidate cannot load the pinned file as it is. No other Go validator could be tried: UNMEASURED |
| V77 | No write path emits an event when it commits; the coordinator writes no registry head | `grep -ci 'emit\|agui\|publish\|event'` on `host/coordinator/coordinator.go`, `host/daemon/surface_views.go` and `host/agui/agui.go`; `sed -n '757,831p' host/daemon/handlers.go \| grep -ci 'emit\|agui\|publish\|event'`; `git grep -l 'SetRegistryHead(' -- 'host/coordinator/*.go' \| grep -v _test \| wc -l` | 0, 0 and 8 (`agui.go` is the control); 0 in `handleCommit`; 0 files. Control for the last: the same command on `host/daemon/*.go` → 2 (`surface_episode_live.go`, `surface_views.go`). The coordinator package reads a registry head (`decisionpacket_validate.go:17`) and writes none |
| V78 | UNMEASURED: whether the coordinator path can express an episode-local revision or a tombstone with A17 to A20 intact, and how a resend is recognised on it | no command yet. It needs the probe that drives `persistEpisodeView` from behind `Coordinator.Dispatch` | —. V72 and V77 give the line-level facts and do not answer it. S4.0 runs this first, and a no stops S4 (§4.1; §9, question 2) |
| V79 | UNMEASURED: the conformance of the real World catalog document, and a live render by a stock renderer | none in this revision. `host/surface/a2ui-catalog.json` does not exist (V45), and no renderer was run | —. V75 used a stand-in for fixture (a), and it validated a message without drawing it. S1.1 writes the document, and S3.4 measures fixture (a) on it; a stock render is attended (§9, question 9) |

## §11 Quorum log

| seat | round | verdict | strongest objection (one line) | surface | answer | date |
|---|---|---|---|---|---|---|
| oc-kimi-k3, claude-fable-5-2, gemini-4-carbon | r3 pick | REJECT (3 of 3) | premises asserted, not measured | — | r4 measured them | 2026-12-03 |
| codex:gpt-6.2-astra | r3 pick | ABSENT (quota) | — | — | recorded | 2026-12-03 |
| oc-kimi-k3 | r4 re-quorum | REJECT | inline rows said two different numbers; `/surface/static` ungated | — | both counts stated (V47); static wrapped in S5.2 (A21) | 2026-12-03 |
| claude-fable-5-2 | r4 re-quorum | REJECT | r4 made the nested tree the committed object without a ruling | — | put to Mark: **D-WORLD-143 = A**, applied here | 2026-12-03 |
| gemini-4-carbon | r4 re-quorum | REJECT | `spanClaimed` hid a dangling binding behind CLAIMED | — | fixed: unbound spans only (A14) | 2026-12-03 |
| codex:gpt-6.2-astra | r4 re-quorum | ABSENT (quota) | — | — | recorded | 2026-12-03 |
| — | **r5 (iteration 502)** | written; answers **D-WORLD-143 = A** and reconciles the design with #824, #879, #902 and `9ffb1198` | — | — | revised as r6 after the round below | 2026-12-09 |
| oc-kimi-k3-1-pro | r5 | REJECT | S4.1 opened a new MCP-to-store write path while §9.2 still left the charter's commit path an open question with a direct-write default | S4.1, the write path | §4.1 traces the three paths and reuses the coordinator's checks; question 2 of §9 is settled and blocks S4; S4.0; A17 to A20 (V72, V73, V77, V78) | 2026-12-09 |
| claude-fable-5-2@claude-p | r5 | REJECT | the ruled deliverable had no verified conformance check, and its one acceptance item contradicted the doc's own log | S3.4, A16 | §3.4 (a) and (b); A16a, A16b; V68 to V76; questions 4 and 8 of §9 | 2026-12-09 |
| codex:gpt-6.2-astra | r5 | REJECT | `component: "text"` under World's catalog cannot satisfy a stock catalog that requires `Text`, so A16 could not pass as §3.1 wrote it | S3.4, A16 | §3.4 (b): the stock projection, with its own fixture and with the `text` for `Text` mutant (V74, V75) | 2026-12-09 |
| — | r5 outcome | BLOCKED, 3 of 3 present | the author's vendor, Z-AI, sat out; no reviewer disputed D-WORLD-143 = A or the slice order | — | artifact `w-agent-generated-projections-2026-12-09T06-28-44Z.json`; every fix applied in r6 | 2026-12-09 |
| oc-kimi-k3-1-pro | r6 re-quorum | ABSENT (unreachable) | — | — | recorded; gemini-4-neon took the reserve seat | 2026-12-09 |
| claude-fable-5-2@claude-p | r6 re-quorum | REJECT | §3.2/§3.5 and `propKeyOk` rest on an unmeasured binding spelling, and the doc never applies the key rule inside property values | S1/S2, the value rule | controller measured the spelling (below): `@path` and `@call` are right; the value-depth rule, A7b, V81, the A20 wording and read-path resolution in S2.4 are owed | 2026-12-09 |
| codex:gpt-6.2-astra | r6 re-quorum | REJECT | §4.1 routes agent proposals through the coordinator but leaves the authenticated HTTP POST able to write directly | S4, the write path | owed: the HTTP route becomes an adapter onto the same coordinator path, traced in S4.0 and covered by A17–A20 | 2026-12-09 |
| gemini-4-neon (reserve) | r6 re-quorum | REJECT | S4's write path rests on V78 (UNMEASURED); `appendAndCommit` then `persistEpisodeView` is two-phase, and `propose_view` has no idempotency key; also, §3.1/§3.2 do not say whether `world/a2ui-view/v2` keeps `purpose` and `title` | S4, the write path; §3.1/§3.2 | owed: run the `Coordinator.Dispatch` feasibility probe now, specify atomicity and the idempotency contract, say whether #879/#902 join the path, and settle `purpose`/`title` in v2 | 2026-12-09 |
| — | r6 outcome | BLOCKED, 3 of 3 present (kimi absent, gemini reserve seated); no reviewer passed | the fourth blocked round (r3, r4, r5, r6). No r6 objection names S3.4, but kimi was absent, so "S3.4 cleared" is inferred from silence. The objections span S1/S2 (fable), S4 (astra, gemini, and part of fable's list) and §3.1/§3.2 (gemini) | — | artifact `w-agent-generated-projections-2026-12-09T06-52-31Z.json`. This was the single re-quorum after a revision, so the disposition is **PARKED needs-human-review (D-WORLD-146)**. The loop's split rule needs a reviewer to flip to pass, and none did. **Recommendation to Mark: SPLIT.** The S4 agent write path would move to its own design doc, opening with the r5 kimi, r6 astra and r6 gemini objections verbatim and starting with the coordinator probe. This doc would keep S1–S3 and S5, take fable's r6 fixes and gemini's `purpose`/`title` point, and re-quorum once. The iteration's controller first wrote SPLIT as its own routing; the independent evaluator (Agent `sonnet`, round 1) blocked that as unauthorised, and this row is the correction | 2026-12-09 |

**Controller measurement for the r6 round (iteration 502, at google/A2UI `238bc7c2`).**
`jq -c '.["$defs"] | {DataBinding, FunctionCall}' common_types.json` returns `DataBinding` =
`{"@path": string}` (required, additionalProperties false) and `FunctionCall` = `FunctionCommon`
(`{"@call": string, "catalogId"}`, required `@call`) plus the catalog function. The control
`jq -c '.["$defs"] | keys' common_types.json` lists 21 defs, including `DataBinding`, `FunctionCall`
and `DynamicString` (`oneOf` string, `DataBinding`, `FunctionCall`); `FunctionCall` also admits
`IndexSystemFunction` (`@call: "@index"`). So r6's spelling is right, and a binding or call can sit
in any `Dynamic*` property value. That is why the value-depth rule is owed.

**Pin note (controller, iteration 502).** V13, V47 and V70 cite `~/.pinned-ailang/v0.64.1/ailang`.
CI has pinned v1.0.0-rc.5 since 2026-12-07 (`.github/workflows/ci.yml`). The Appendix A text
(sha256 `7e7e150e…b2b2`, 152 lines) was re-run on rc.5 from a scratch `sketches/viewlaw.ail`.
`check` is clean, `ai-check -strict` verified 14 of 14, and `test` passed 69, the same as V47 on
v0.64.1. A future revision should re-cite these rows to rc.5.

## Sources

- A2UI v1.0 at google/A2UI `238bc7c2192cd60fcdbd91f6190196e1cd1aaf1a` (V66, V74):
  `specification/v1_0/json/agent_to_renderer.json`, `common_types.json` and `catalog_definition.json`;
  the Basic Catalog, `catalogs/basic/v1/catalog.json`, which is at the repository root and not under
  `specification/`; and the spec's own suite, `specification/v1_0/test/run_tests.py` and `package.json`.
- [A2UI 1.0 announcement](https://developers.googleblog.com/en/a2ui-10-build-delightful-fast-reliable-agentic-experiences/)
  (v1.0 stable since 2026-11-11; r4's V16).
- D9 and D1 in [`w-world-live-surface.md`](w-world-live-surface.md); P2 and P3 in
  [HUMAN-SURFACE.md](../HUMAN-SURFACE.md).
- The ruling: `design_docs/world-mission.md`, row D-WORLD-143 (`:1123`) and queue row 151 (`:6313`).

## Appendix A — the S1 sketch (`design_docs/sketches/viewlaw.ail`)

The executor's starting point, gated again on the pinned binary for this revision (V47). The text
between the fences is sha256 `7e7e150e9e9afad9e296b1b5ae26be3faac0c5b55bae413e5934353d2213b2b2`:
14 laws, 55 inline rows; `check` → `✓ No errors found!`; `ai-check -strict` → 14 of 14 verified,
0 errors; `test` → 69 passed, 0 failed. It is not in the tree: S1.2 lands it in the same commit as
its `scripts/verify_ail.sh` edits (V61).

```ailang
module sketches/viewlaw

-- The World agent-view law (queue row 151, design_docs/planned/
-- w-agent-generated-projections.md section 3 and section 6.4, r6).
-- A view is a flat A2UI v1.0 component list under World's catalog
-- (catalogId world/a2ui-catalog/v1), committed as a revision per
-- (episode, purpose). This sketch is the semantic source of truth for
-- the per-element laws; the Go mirrors live in host/surface, and the
-- drift test replays every inline test row below through the Go mirror of
-- the same name. A law without a mirror, a mirror without a law, or a
-- row the mirror disagrees with turns that test red.
--
-- Three laws this row needs already exist in sketches/appmanifest.ail
-- and are not written again here: viewOk (the closed 15-component
-- catalog), viewCountOk (at most 8 named views) and nameByteOk (the
-- byte rule of a name). The drift test for host/surface replays those
-- rows from that sketch.
--
-- Every law is pure, non-recursive and first-order, so Z3 proves each
-- `ensures`. The list walk (per-entry dispatch, child references,
-- cycles, depth tracking, counts) is Go's, applying these per-element
-- laws; the 5 s update coalescing is a behaviour, not a law.

import std/string (length as strLength, startsWith)
import std/list (contains)

-- ── The caps ──────────────────────────────────────────────────────────────

-- The whole view payload, UTF-8 bytes, JSON-encoded.
export func payloadBytesOk(n: int) -> bool ! {}
ensures { result == (n >= 0 && n <= 65536) }
tests [(-1, false), (0, true), (65536, true), (65537, false)]
{ n >= 0 && n <= 65536 }

-- A view has at least one component and at most 200.
export func componentCountOk(n: int) -> bool ! {}
ensures { result == (n >= 1 && n <= 200) }
tests [(0, false), (1, true), (200, true), (201, false)]
{ n >= 1 && n <= 200 }

-- The root entry sits at depth 0 and the tree is at most 16 levels
-- below it: a path holds at most 17 entries. This is what the client
-- (a2ui.js walks its roots at depth 0) and the server both enforce.
export func depthOk(n: int) -> bool ! {}
ensures { result == (n >= 0 && n <= 16) }
tests [(-1, false), (0, true), (16, true), (17, false)]
{ n >= 0 && n <= 16 }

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

-- ── Identity ─────────────────────────────────────────────────────────────

-- A view's purpose is 1-32 characters. (An app's name may be 51: that is
-- appmanifest's nameLenOk, a different law.)
export func purposeLenOk(n: int) -> bool ! {}
ensures { result == (n >= 1 && n <= 32) }
tests [(0, false), (1, true), (32, true), (33, false)]
{ n >= 1 && n <= 32 }

-- ── Grounding ────────────────────────────────────────────────────────────

-- A grade-badge never carries a grade: the host renders the object's real
-- grade from its verified context; a grade or value property in the
-- payload is unrepresentable.
export func gradeBadgeOk(hasGrade: bool, hasValue: bool) -> bool ! {}
ensures { result == (not hasGrade && not hasValue) }
tests [
  ((false, false), true),
  ((true, false), false),
  ((false, true), false),
  ((true, true), false)
]
{ not hasGrade && not hasValue }

-- An output reference resolves: non-empty and one of the episode's outputs
-- of the same state, as supplied to the validator (Go owns the set; this
-- law is the per-element decision over it).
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

-- An object reference resolves: non-empty and in the supplied resolved-ref
-- set. Go applies it to EVERY bound reference (text span, checklist state,
-- timeline event, chart datum, object-link); a bound reference whose target
-- is missing is a refusal, never a CLAIMED marking.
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

-- A span is CLAIMED exactly when it is unbound (HUMAN-SURFACE P2/P3: the
-- badge marks what was not proven). Go applies it per binding site.
export func spanClaimed(bound: bool) -> bool ! {}
ensures { result == not bound }
tests [(false, true), (true, false)]
{ not bound }

-- ── A2UI v1.0 conformance ────────────────────────────────────────────────

-- The view names World's catalog and no other.
export func catalogIdOk(id: string) -> bool ! {}
ensures { result == (id == "world/a2ui-catalog/v1") }
tests [
  ("world/a2ui-catalog/v1", true),
  ("https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json", false),
  ("", false)
]
{ id == "world/a2ui-catalog/v1" }

-- A property key is a plain World property. A2UI v1.0 reserves every key
-- that starts with "@" (data bindings, function calls, per-component
-- catalog, accessibility and metadata); World's catalog declares none, so
-- a committed entry carries none.
export func propKeyOk(k: string) -> bool ! {}
ensures { result == not startsWith(k, "@") }
tests [("text", true), ("outputRef", true), ("@path", false), ("@call", false), ("", true)]
{ not startsWith(k, "@") }

-- The root of the list is the entry whose id is "root" (A2UI v1.0).
export func rootIdOk(id: string) -> bool ! {}
ensures { result == (id == "root") }
tests [("root", true), ("c1", false), ("", false)]
{ id == "root" }
```
