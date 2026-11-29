# w-world-app-model (queue row 276): how applications work in World OS — r1

**Status:** r1, **ADOPTED attended 2026-11-28** (Mark: *"a on all"*: D-WORLD-132, 133, 134, 135 and 137 = A; 136 = A earlier). r1 adds §10–§13 (agents as app users, chaining, ports, native Mac apps, MCP/A2A apps) after Mark reviewed the mockup ([World OS — how applications work](https://claude.ai/artifact/RHC927gEEgqjFcfz4vaMKU), private to Mark until shared), and records D-WORLD-136 (row 151 moves up). It is the model that ties rows 274 (apps), 151 (agent
views), 188 (the surface and World.app) and 215/216 (native programs) together, and it asks
four rulings (§8). It is not quorum-reviewed. The loop's pick-time designer re-measures §2 and
runs the quorum as usual. Nothing here waives a gate.

## §0 What Mark asked (2026-11-28)

> *"what we are tryin to get to is how applications work in ailang world os. what extras we have
> and how we work witha pplications - I guess we make a2ui applicaitons that can also fullscrene
> and take over the page? then when we quit out we can see the underlying and any ai traces it
> may have also used"*

Earlier the same day, on why World.app exists: native programs can't be launched from a browser
(§5). After the mockup:

> *"I assume agents will also be able to work with the applicaitons and chain together actions,
> work with mutltple both native and made for ailang world - I can see ports of traitonal apps
> being made that better suppor tailang world. and I see the A2UI suddently gets a lot more
> important in the episodes"* … *"so as I hear it we will be abel to run apps Im using now on my
> mac - like terminals/herdr? word, ableton, blender, firefox? … I guess a lot of them will be
> offering mcp or a2a in future and we can just slot right in?"*

## §1 The model in one picture

```
 clients      browser · World.app (Tauri, row 188 N3) · phone over the tailnet
                │  one page: /surface (row 188), one renderer for every view
 shell        the World surface: timeline → episode cards → APP MODE (§3)
                │  the World strip is always on top (§3.2); quit returns to the card
 apps         package = transitions + launch preset + views   (row 274 app.json)
                │  launch = an episode; the view is A2UI over World's catalog (row 151)
 episodes     a confined agent and/or a person, in a worktree, under typed grants (rows 217/243)
                │  every call, effect, decision and view update is a log entry
 kernel       content-addressed world store · append-only log · effect broker · replay · why
```

**An application is an episode with a face.** The face is an A2UI view drawn by World. The
episode underneath does the work and records everything. Quitting the face shows the episode
(§4).

## §2 What exists (2026-11-28, `origin/dev`)

| Layer | Exists | Missing |
|---|---|---|
| Kernel | store, log, broker, receipts, replay, `why` (1.0 bar met) | — |
| Episodes | start/finish from the CLI and herdr; browser start/finish in row 243 V4 | browser finish lands with V4 |
| Apps | `app.json` law, registry, `world-publish apps`, `app list/show`, `/surface/apps.json` (row 274 M1, M1b); first app `docparse-convert` published | **launch from the surface** (274 M2), report v1 with outputs (M3) |
| Views | A2UI chosen as the payload and AG-UI as the transport (D-WORLD-64); the catalog, rules and named-agent templates designed (row 151, D-WORLD-92/93) | **the renderer and validator** (row 151 is unbuilt) |
| Shell | `/surface` app, live over AG-UI (188 N2a–N2c); World.app window (188 N3) | the front card (N4a), outputs (N2d), **app mode** (this doc) |
| Native programs | — | rows 215/216 (parked) |

## §3 App mode: an app takes over the page

### §3.1 What it is

Launching an app (274 M2) opens its view in **app mode**: the A2UI view fills the surface (the
whole window in World.app, the whole page in a browser, the whole screen with `--fullscreen`).
The timeline and cards are behind it, not gone. An app's view is the same object row 151
designs. It is a typed world object, versioned on each update and validated against the catalog
before it renders, so an app's UI can never be code, a script, a style sheet or a URL.

### §3.2 The World strip: the one thing an app cannot cover

A thin bar across the top, owned by World and drawn outside the app's view, shows:
- the app's name and version (`docparse-convert v1`) and whose episode it is;
- the episode's live state (working, waiting on you, done), from World's records and not the app;
- **Needs you**, when anything anywhere is waiting on a decision;
- **Quit** (and `Esc`, held) back to World.

It is the app-mode version of row 151 rule 6 ("the header is World's, not the agent's"). Its
purpose is the OS's oldest safety rule: an application must not be able to fake the system or
trap you. An app cannot draw an approval prompt that looks like World's, hide that it is
running, or hide that something needs you. Approvals stay World's own pages and cards (row
201), never part of an app's view.

### §3.3 What an app can do from its view

The catalog's interaction rules hold. `action-button` and `choice` **propose** (a transition
proposal or a decision packet). They never run an effect directly. App mode adds **inputs**
(§8, D-WORLD-133): a text field, a number, a toggle, and a picker over the episode's own
worktree files. Their values are carried only into the proposal the button submits. So a form
in an app is a typed command to its episode, checked like any other, and recorded.

## §4 Quit: the underlying world and the AI's traces

**Quit closes the face, not the work** (D-WORLD-134). You land on the app's **episode card**,
opened at What happened:

- every step in order: who did it (the agent, you, or World), the tool or transition, the
  effect and its receipt, the decision and who made it, the cost;
- the **AI traces**: each model call the episode made (from the effect records, as `why`
  walks them), with its prompt and answer behind a fold, plus the agent's own summaries;
- **Outputs**, with the app's declared outputs and their checks first (274 M3), and the app's
  view itself as an output (`From the agent`);
- **`why`** on anything: click a number in the view, or a file, or a decision, and walk it back
  to its cause;
- **time**: the view as it was at any earlier step (row 151 §4), and **change from here** to
  branch from that point (row 188 S5).

If the episode is still working, the card says so, and reopening the app returns to the live
view. **Stop app** is a separate, explicit action that finishes or abandons the episode.

## §5 Three kinds of application, one model

| Kind | Example | Runs as | Face | Needs |
|---|---|---|---|---|
| **World app** | `docparse-convert` | its **actions**, typed transitions run in an episode from a published `app.json`. An agent joins only when the app asks for one (§15) | its A2UI view in app mode | 274 M2, 151, this doc |
| **Agent view** | a sprint plan with live steps | part of any episode | a tab in the card (row 151) | 151 |
| **Native program** | open an output in Blender or an editor | your Mac, outside World | the program's own window; your save becomes a recorded step | World.app (done), 215, 216 |

Programs an *agent* drives with the GPU (Blender rendering) wait for the Linux path (rows
210/214, D-WORLD-123).

## §6 What World OS gives an application that an ordinary OS doesn't

1. **Every action is recorded and replayable.** The app's history is the episode log, not
   something the app chooses to write.
2. **`why` works on anything** the app shows or makes.
3. **Authority is granted, not ambient.** An app gets only the effects its manifest declares,
   narrowed at launch, inside its worktree.
4. **The UI cannot lie about the system.** The World strip and World-drawn approvals (§3.2).
5. **Time is navigable.** See the app as it was, and branch from any point.
6. **Agents and people share the app.** The same view is driven by an agent's work and your
   input, and each step is attributed.
7. **Cost is visible.** Tokens, time and effects per app run, from World's records.
8. **Install is a signed act.** Publishing pins exact bytes under a version (`world-publish
   apps`), and only published apps launch (D-WORLD-129).

## §6a Is it the AILANG way?

The apps' rules are AILANG laws (`sketches/appmanifest.ail`, `sketches/appregistry.ail`). The
view validator is designed as a pure `.ail` validator with Z3 contracts (row 151 §6). App mode's
new rules follow the same pattern: which components may appear in app mode, the strip's
reserved area, input values flowing only into proposals, and quit's landing state. Each gets an
`.ail` law and a drift test (row 275, D-WORLD-127).

## §7 Sequence

| Step | What | Row |
|---|---|---|
| 1 | Launch a published app from the surface start flow | 274 M2 (after 243 V4) |
| 2 | The renderer, catalog validator and view objects | 151 (designed; first build) |
| 3 | **App mode**: full surface, the World strip, Quit to the card at What happened; inputs into proposals | **276** (this doc) |
| 4 | `docparse-convert`'s face: pick files from its worktree, convert, a table of outputs with their checks | 276, the first app |
| 5 | The card's outputs and traces (N2d, N4a), so quit lands somewhere complete | 188 attended track |
| 6 | Native programs: open in program, and your edits as steps | 215, 216 (D-WORLD-135) |

Daily OS v1 (D-WORLD-130) needs only step 1. Steps 2–4 make apps feel like applications.

## §8 Rulings for Mark

- **D-WORLD-132 (app mode):** a launched app's A2UI view may take over the surface (window,
  page or screen), with the World strip (§3.2) always on top and uncoverable. This amends row
  151's "a view never takes over the screen" **for launched apps only**. Agent views in cards are
  unchanged, and `modal` and `tabs` stay out of the catalog. **A:** yes. **B:** no, apps open as
  a card tab like agent views. **Recommendation:** A. **Default:** B until ruled.
- **D-WORLD-133 (inputs):** add input components to World's catalog for app mode: a text field,
  a number, a toggle, and a worktree-file picker. Values flow only into the proposal an
  `action-button` submits. **A:** yes, those four. **B:** no inputs, apps use `choice` only.
  **Recommendation:** A. **Default:** B until ruled.
- **D-WORLD-134 (quit):** Quit closes the face and lands on the episode card at What happened;
  the episode keeps running if it is working; **Stop app** is separate and explicit. **A:** as
  written. **B:** Quit also stops the episode. **Recommendation:** A. **Default:** A.
- **D-WORLD-136 (row 151 moves up): RESOLVED 2026-11-28 = A** (Mark: *"yes do both"*). Row 151,
  the A2UI renderer and validator, moves into the loop track right after row 274 M2, ahead of rows
  272/273, so the order is launch → renderer → app mode.
- **D-WORLD-137 (connectors, §14):** file a design row for MCP/A2A connectors: a granted,
  recorded effect calling one allowlisted external tool or skill, replayed from its recorded
  response, results CLAIMED until checked, after the network-effect groundwork. **A:** file it
  (design first, after row 276). **B:** not yet. **Recommendation:** A. **Default:** B.
- **D-WORLD-135 (native programs):** un-park rows 215 (open in program, desktop only, behind a
  `Desktop.Open` grant and your approval) and 216 (your edits as steps), positioned after the
  outputs card (N2d/N4a) on the attended track. **A:** yes. **B:** keep them parked post-1.x.
  **Recommendation:** A. **Default:** B.

## §9 Non-goals

- No app-supplied code, HTML, scripts, styles or URLs, in app mode or anywhere (row 151 rule 4).
- No app-drawn approvals. Authority stays World's (rows 201, 243).
- No app store. Distribution is the registry (row 274 M1b).
- No device access for agents on macOS (D-WORLD-123).

## §10 Agents use apps through their operations, not their pixels

An app's transitions are World tools: the registry serves them over MCP, filtered by the
session's grants (rows 107/108, DESIGN §11.1: "the AI's UI is the typed API itself"). So:

- **You** use an app through its face (§3), and **an agent** uses the same app by calling its
  operations. Both land in the same episode log, attributed to who acted.
- An agent never clicks a face. A face's `action-button` and an agent's tool call produce the
  same typed proposal, checked against the same grants.
- **A2UI becomes the UI layer for every World app**, not only an agent's optional explainer.
  That is why row 151 (the renderer and validator) moves up (D-WORLD-136, §8). Its flexibility
  is composition, a closed catalog plus named templates (row 151 §2a). It deliberately cannot
  run code, which is what lets World validate, version, replay and protect every face.
  Growing the catalog stays a reviewed decision (D-WORLD-133 is the first).

## §11 Chaining applications

- **Within one episode:** an agent whose grants span several apps' operations calls them in
  sequence (convert, then summarise, then publish). Every hop is a log entry, and `why` walks
  across the chain.
- **Across episodes:** one app's checked outputs (274 M3) become the next app's inputs. This is
  row 188's "change from here" and outputs as typed objects: Unix pipes, with provenance.
- **With native programs:** a headless command-line tool joins a chain through an exec profile
  (ffmpeg, Godot's headless export; row 145 lifts the 9 s cap). A program *you* open joins it
  through your recorded edits (row 216).

## §12 Ports: traditional apps made World-native

A port wraps an existing tool so World can govern it. It needs:
1. its operations as **typed transitions** (agents can call them, and World checks them);
2. an **A2UI face** (people can use it);
3. an **`app.json`** declaring grants, checks and outputs.

It then gains everything in §6 without writing any of it. The first port is `docparse-convert`.
Obvious next ones are AILANG Parse, email-parse and daneel's tools, which are already AILANG.

## §13 The Mac apps you use today, case by case

World never replaces macOS. You can always run any app as you do now; the question is what
World can record, govern and let agents do.

| App | You, through World | An agent | When |
|---|---|---|---|
| **Terminal / herdr** | herdr's World plugin already launches World agents in panes (rows 217–227). The live agent tab (row 206) is what lets World *replace* herdr for agent work | agents already work through World's tools, not a raw shell | herdr plugin: today. Live tab: row 206, after row 222 |
| **Word** | open an output `.docx` in Word from World.app (row 215); your save becomes a recorded step (216) | no GUI driving. A port could wrap document operations (AILANG Parse already reads and writes `.docx`) | 215/216 if un-parked (D-WORLD-135) |
| **Ableton** | open a project from World.app (215); your save is recorded (216) | none planned: no command-line mode, and it needs audio devices (row 210) | 215/216; devices, Linux first |
| **Blender** | open `.blend` outputs (215, mockup board "Native program") | headless scripts need the GPU, which macOS's sandbox denies (measured, D-WORLD-123). Linux path rows 210/214 | 215/216; agents: Linux |
| **Firefox** | browsing is the human network effect (row 208, parked): each grant recorded, downloads landing as outputs with their source | agents get no network by design. Narrow network effects are rows 146/162 | 208 parked |

## §14 Apps that speak MCP or A2A: slot in, as recorded effects

World is protocol-native (DESIGN §3.7). It already *serves* MCP and A2A, and an external app
that *offers* an MCP server or an A2A agent can slot in, with one honest boundary:

- **How:** a **connector**, a granted effect that calls one allowlisted MCP tool or A2A skill
  on a named server (for example `Mcp.Call` with server, tool and budget, scoped per app). Each
  call is recorded, request and response. Replay uses the recorded response, exactly as World
  replays `Model.Infer`.
- **The boundary:** World verifies *that* the call happened, with what and what came back. It
  cannot verify *what the external app did inside*, because that code runs outside World's
  sandbox. So a connector is an effect, like a model call, not a verified transition. Its
  results render as CLAIMED until a check backs them (row 151's rule).
- **Network:** an external server is a network destination, so connectors depend on World's
  network-as-a-granted-effect work (rows 146/162/208), and none exists for agents today.
- **The payoff:** the moment an app publishes an MCP server, a World app can use it under
  grants, with every call in the trace. No port needed. A port (§12) is still better when you
  want World's guarantees to reach inside the app.

D-WORLD-137 (§8) asks whether to file the connector as a design row.

## §15 The pattern: agents build apps, apps run deterministically, and apps build on apps

Mark, attended 2026-11-29: *"the pattern here is that ai agents are using world to help make
applications that are useful but those will likely most of the time be deterministic
applications made in ailang and other languages - and then those applications are available to
humans and ai agents downstream - and we can build on top of those to make further applications
and capabilities and customisations on top - this is the exciting area. and ailang world is the
way we can trace and track that progress more easily, maintaining branches and states"*.

```
agents build an app in an episode ──► the app is published (registry revision)
        ▲                                   │
        │                                   ▼
a new app builds on it ◄── people and agents use its actions (each one a log entry)
```

**1. An agent is how an app is made, not how it runs.** Most apps are deterministic programs,
and running one through a model costs tokens, time and repeatability for nothing. The first
run measured this: the agent spent 22 s on two calls, while the conversion itself takes 0.17 s
([`w-app-docparse-convert-runs`](w-app-docparse-convert-runs.md) §1). So an app's operations
are **actions**: typed transitions World dispatches itself, as A2A `tasks/send` already does
through the bounded coordinator (row 106). A face's button and an agent's tool call propose
the same action (§10). An app may still ask for an agent when a task needs judgement, but the
agent is optional.

**2. AILANG apps get the strongest guarantees.** An AILANG action's entry declares its effects
and its argument record in its type. So World can:
- check the effect row against the app's grants **at publish**, not at run time (the first run
  hit this at run time: `policy_violation`, docparse `main`);
- derive the face's input form from the argument record;
- check the pure parts' Z3 contracts;
- replay the action from the log.

**Apps in other languages** (Go, Python, a CLI) run through an exec profile. Their effects are
the sandbox's limits, not a proven type, and their results are as good as their checks. Both
kinds are recorded the same way. The difference shows on the face, as row 151's CLAIMED rule
does for connectors (§14).

**3. Building on top.** An action may call another published app's action by name and
version. The dependency is pinned to that app's registry revision, so an upgrade is a new
revision someone publishes, never a silent change underneath. A customisation is a new app
that pins a base app and narrows or extends it. An agent builds it in an episode branch, like
any other change.

**4. World is the record of how each app came to be.** Every version an agent builds lives in
an episode: a worktree branch, its commits, its checks and its judge. Publishing makes it a
registry revision. Missing today: the registry revision doesn't name the episode and commit
that produced it. That link is what lets `why` answer *"which agent built docparse-convert v3,
from what, and what changed"*, and it belongs to row 274 M2.

**What this changes.**
- The manifest gains `actions[]`: entry path, argument record, and the declared effect row's
  digest. `agent` becomes optional (a manifest law edit, row 274 M2).
- Launching an app with no agent is the default for deterministic apps (274 M2).
- App mode's buttons dispatch actions (276).
- An action body runs on the tool binary as one `Ailang.Run` effect, until the interpreter pin
  moves (D-WORLD-126: v1.0.0). docparse's narrow entry is the first action body.

D-WORLD-138 records the ruling.

