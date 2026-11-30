# w-world-os-after-files (vision and roadmap notes: how people and AI work through World's apps) — r0

**Status:** r0, **direction notes, not a plan.** Recorded at Mark's request, attended
2026-11-29 (*"can we record this in our ailang world design a bit and put into
vision/roadmap?"*). It gathers three things from that day: the demo canvas of existing apps
inside World, Mark's stance on computer use, and the outline of his next post (*"The OS after
files — how we'll work with AI"*, held outside this repo). The gaps it finds are queue rows
**278–285**, all **PARKED post-1.x, design first**, so the loop does not pick them up until
Mark un-parks one. The mapping is in §10. It is not quorum-reviewed and waives no gate. One
ruling came out of it the same day: **D-WORLD-139 = A, agents never drive pixels in World**
(§3).

It builds on [`w-world-app-model`](w-world-app-model.md) (row 276: an application is an
episode with a face), [`w-world-applications`](w-world-applications.md) (row 274) and
[`w-world-os-from-boot`](w-world-os-from-boot.md). Where this doc and an adopted design
disagree, the adopted design holds.

## §0 What Mark asked (attended, 2026-11-29)

- On computer use: it is *"too unguarded to be used seriously"* and *"just transitory tech to
  account for human made UIs"*. World's premise is AI-first human UIs: typed operations first,
  with the face for people drawn from the same operations.
- On the pattern (D-WORLD-138): agents build apps, apps run as deterministic typed actions,
  and people and agents build further apps on top
  ([app model §15](w-world-app-model.md)).
- On this doc: record the demo mockups and the post's background thinking in the design, and
  put what follows from them on the roadmap.

## §1 The direction

Everyone building with AI is building much the same apps, personalised, and each rebuilds the
same trust machinery underneath: what the AI may do, what it did, whether it is right, and
whether anyone else can reuse it. **World is that machinery built once**, so work compounds
across projects and people.

Three claims follow. Each names what World must do.

1. **Verification turns speed into quality only if the person is not the verifier.** If every
   iteration waits for a human check, AI runs at the speed of human review. World moves
   verification to machines wherever a machine can do it (validators, replays, comparison with
   a reference). A person approves the check once, then judges what no check can: taste,
   values and the decision. The person is a governor, not an operator.
2. **The episode replaces the file as the thing you see, and permission and trace become the
   main interface.** You grant capability and inspect what was done with it. Files and
   languages become plumbing.
3. **Work compounds.** A verified tool is kept, promoted and shared. Outside apps join through
   doors whose depth decides how much World can check. A personal OS becomes a bundle others
   can fork.

DESIGN.md already holds the first two as principles (§3.2 explicit authority, §3.4
replayability, §3.5 human sovereign, §11 one interface layer). The third is new at this
scale, and it is what rows 278–285 are for.

## §2 The episode is the atom

The post settles a question the design had left implicit: **the atom is the episode, and the
prompt is its seed.** A prompt alone does not replay. The episode does, because tool and model
replies are recorded. One way to say it: the prompt is the source, and the episode is the
build plus its log.

The anatomy of an episode is the goal-to-governed-action mapping from Mark's verification
post. Each part is a World object that exists today:

| In the post | In World | Where |
|---|---|---|
| goal | a typed goal with a budget and a grant | DESIGN §11.2 goal composer; row 243 start path |
| restrictions | contracts on the pure core | coding standards; `design_docs/sketches/*.ail` |
| permissions | scoped capabilities (grants) | effect broker, DESIGN §8 |
| spending | budgets | DESIGN §8 |
| external actions | declared effects, recorded with their results | effect broker, receipts |
| tests and proofs | evidence | DESIGN §9 |
| accepted changes | commits in the append-only log | DESIGN §6 |

Files do not go away. They sink a layer, as disk blocks sank under files, and return at the
edge: a file exported to leave World is a boundary format, like a printout, and should carry
its episode as provenance (an open question, §11 Q5).

## §3 The doors: how an outside app gets into the ledger

World does not watch an app's screen. An outside app enters the ledger through one of three
doors. Each records something different, and so each lets World check a different amount.

| Door | Who | What World records | What World can check | Row |
|---|---|---|---|---|
| **1. You, in the app's own window** | a person | the launch as a granted effect; each file saved into the worktree, before and after, by hash; who acted | the file, not how it was made | 215, 216 |
| **2. The app's typed interface** (an MCP server, an A2A skill) | an agent | the call, its arguments and the full reply; each refusal of a tool outside the grant | that the call happened and what came back, not what the app did inside | 277 |
| **3. The app run headless in World's sandbox** | an agent, or World itself | the command, inputs, exit code and every file written, by hash | everything: World ran it, so World can run it again | 214, 210, 145 |
| **Shut: clicks on pixels** | — | — | — | never |

The order of trust is door 3, then door 2, then door 1. That inverts the usual assumption:
**the person is the least observable actor.** World trusts your authority but cannot check
your work. A check (a glTF validator, a test, a render compare) can raise any door's result
from CLAIMED to VERIFIED, which is why checks belong in an app's declaration
([row 274](w-world-applications.md) outputs and checks).

**The pixel door stays shut.** Three reasons, from board 1 of the canvas:

- a grant cannot say what a click at a screen position will do;
- replaying a click does not reproduce its effect;
- an agent that drives the screen could press World's own Approve.

The cost is real and should be stated: an app with no typed interface and no headless mode is
not available to agents in World. The pressure belongs on the app: one that wants agents
should expose typed operations. Computer use stays a stopgap outside World, never a door into
it. **Ruled: D-WORLD-139 = A** (Mark, attended 2026-11-29: *"yeah lets add those agents never
drive pixels"*). It makes a rule of [app model §10](w-world-app-model.md) and DESIGN §11.1
("no pixels").

**Door depth should cap delegation.** How deeply an app is integrated decides how much World
can verify, and so how far an agent may be trusted in that app (the rungs of Mark's Decision
Budget: instrumented, shadowing, proposals, automated). No law says this yet. Row 278.

**Browsing** is two cases. For a person it is the human network effect (row 208, parked): a
recorded grant, with downloads landing as outputs that keep their source. The open design
question is the grant's grain, per session, per site or per request; each records a different
amount and asks a different amount. For an agent it is a door-2 connector to a browser's typed
page elements, in a separate profile that never holds the person's cookies and may never open
World's own surface. The thread's recommendation: Chrome first for agents driving a browser,
Firefox fine for a person browsing. It needs an agent network grant, which World does not
offer (rows 146/162).

## §4 The chrome: what World draws around other apps

Board 8 of the canvas replaces "a World pane beside the app" with less:

- **a thin tab on each window that belongs to an episode**: the episode's name, who is in it
  (you, an agent), and a light for each live effect (network, GPU, a connector) with time or
  budget left and an off switch;
- **one menu-bar item**: how many windows are in which episodes, and a count of what needs you;
- **a drawer, opened on demand**: this window's entries in the episode log, with `why`,
  rewind and a link to the whole episode;
- **an approval sheet only World can draw**, signed with a passkey (rows 201, 243). No app can
  draw one, and no agent can press it.

Windows are grouped by the work they are for, not by app: Blender and a browser carry the same
tab when they serve the same episode.

How it would be built differs by platform, and none of it is built:

- **macOS:** World cannot draw inside another app's window. A floating tab would track the
  window through the Accessibility API, beside a menu-bar item. That needs the Accessibility
  permission and a spike before any commitment.
- **Linux:** when World is the session ([OS from boot](w-world-os-from-boot.md), row 211), it
  draws every window's frame. The tab is the real title bar and an app cannot paint over it.
- **Phone:** no windows to tag. Only Needs-you cards and the approval sheet, over the tailnet.

This extends the World strip of app mode (row 276 §3.2) from World's own apps to any window.
Row 279.

## §5 The stack: substrate, one-off tools, daily apps, your OS

| Layer | What lives there | In World today |
|---|---|---|
| **Your OS** | the sum of what you have kept and what you have delegated: your apps, your standing grants, your habits | not a thing you can see, export or reset (rows 281, 282, 284) |
| **Daily apps** | tools you keep using: tested, with a stable grant and a face | published apps (row 274), app mode (row 276) |
| **One-off tools** | what an agent builds for one task | any episode's worktree; nothing marks a tool as reusable (row 280) |
| **Substrate** | the kernel, AILANG, the coding harnesses | the 1.0 bar; rows 217–227 |

Read it bottom up. Agents build on the substrate. A tool that earns repeat use climbs a layer.
Grants and the log apply at every level.

- **Promotion (row 280).** A one-off tool that is used again should be offered as a kept app:
  it gains tests, a stable grant and a face, and a registry revision that names the episode
  that built it (the provenance link D-WORLD-138 assigns to row 274 M2). This is also the
  economics: building a tool for every task costs tokens and time, and a kept tool costs
  neither.
- **Standing grants (row 281).** A grant can be scoped, budgeted and time-boxed today. It
  cannot yet recur (read listing alerts, overnight, within a budget), and there is no one page
  listing every grant in force with its budget used and an off switch. The known failure is
  permission fatigue: prompts so frequent that people click yes. So grants should be asked at
  the level of intent with a budget, and a standing grant must not widen without a new
  approval.
- **Home (row 282).** What replaces the desktop: recent episodes, what needs you, kept tools
  and standing grants, not folders. It includes a day of a long-running agent's work in a form
  a person can read in a minute.
- **Bundles (row 284).** A personal OS can be published: tools, checks, grant templates and
  example episodes that others fork, like a Linux distribution for a way of working. Because
  episodes replay, two people's ways of doing a task can be compared step by step, and a tool
  can be promoted to a shared standard on its run record. Two rules come with it: sharing a
  trace means redacting it first, and **a bundle cannot widen its own grants**; whoever
  installs it approves them.

## §6 Three stories, as tests of the design

The post is carried by three people getting something done. Here they are read as acceptance
scenarios: what each needs that World does not have.

| Story | What it shows | Needs from World | Row |
|---|---|---|---|
| **Buying a house** (a search run by hand with folders, scripts and AILANG Parse) | compounding through reuse: the hand-built personal OS dies with the project | a standing episode with versioned criteria; an overnight standing grant on listing alerts; network grants to named public registers; flags that stay CLAIMED until confirmed against their clause; a read-only shared view; a published bundle | 281, 146/162, 283, 284 |
| **A physics class** (AIPLA: a Socratic tutor, groups with anonymous IDs) | compounding through trust; who can see a trace changes how people behave inside it | a grant that states a rule of conduct (hint, do not solve) and is visible to everyone under it; an assessment that is CLAIMED until the teacher looks; progress drawn from the log, not every keystroke; **visibility of the trace as a grant the students can see**; a forkable activity | 283, 284 |
| **Black holes in Stapledon's Voyage** (Godot, an AILANG simulation, shaders) | the verification loop at full speed: ten attempts checked in the time a person reviews one | a headless Godot run under a timed GPU grant; a check that compares shader frames with a CPU reference and replays 10,000 ticks; a recorded human sign-off on the look, separate from the check; `why` from a frame back to the change | 214, 210, 145, 285 |

The third is closest: it needs rows already filed plus one new idea, that a person's taste
sign-off and a machine's check are recorded as different kinds of evidence on the same output.

## §7 Positions recorded, and tensions held open

**Positions:**

- The pixel door stays shut (§3). **Ruled, D-WORLD-139 = A.**
- The episode is the atom; the prompt is its seed (§2). The thread treats this as decided; it
  is not a ledger ruling (§11 Q1).

**Tensions the design must answer, each with the current lean:**

| Tension | Lean | Row |
|---|---|---|
| **Who checks the checks?** A check can be wrong, weak, or gamed by an agent optimising to pass it. | People verify verifiers: approve a check once, record what each pass compared, spot-check a sample of what it passed. Keep each check simple enough to trust once (a reference comparison, a closed-form equation). | 285 |
| **Permission fatigue.** Frequent prompts teach people to click yes. | Grant intent with a budget, rarely. Guard against standing grants that widen. | 281 |
| **Most software has only pixels.** | Ruled (D-WORLD-139): hold the line; name the cost (§3). | — |
| **Who builds the doors?** Typed app interfaces (AppleScript dictionaries, Android intents, App Intents) never became universal. | Agents change the incentive; ports (app model §12) and connectors (row 277) are World's side of it. | 277 |
| **The trace is also a record of you.** A full ledger can be subpoenaed, leaked or mined. | Where the log lives, who can read it and how long it is kept are design choices, made local-first (DESIGN §3.0). | 283, 204 |
| **Personal OSes fragment.** | The ledger puts them back together: replayable episodes can be compared (§5 bundles). | 284 |
| **Owning and challenging a decision.** Constraining what an AI may do does not settle who answers for what it chose. | The log is a partial answer: every decision has an actor and a record that can be disputed. Not designed further here. | — |

## §8 Who else is building this

Three bets, and none makes the delegated work itself, with its grants and trace, the thing a
person sees and keeps.

| Bet | Examples | World's relation |
|---|---|---|
| **An agent inside the OS you have** | Omarchy; Windows agentic features; agent browsers | Files stay the unit. Omarchy is a place to ship World (row 212). Windows' agent workspace and on-device MCP registry are the nearest match to grants and a ledger, and it also lets agents click, which is the door World keeps shut. |
| **The interface is something the agent outputs** | A2UI, MCP Apps, AG-UI, generative UI | World uses A2UI as the payload and AG-UI as the transport (D-WORLD-64, row 151): UI as data the host renders, never code the agent runs. Generative UI is the one-off tools layer with no keep, promote or audit above it. |
| **Apps declare typed actions** | Apple App Intents; agent connectors | Door 2, built by platform owners. The developer chooses what to expose, which is "undeclared means denied" in practice. |

Older work the direction echoes is already in [REFERENCES.md](../REFERENCES.md): capability
systems (seL4, Zircon, Capsicum) made authority explicit and unforgeable. What is new is that
the main user of the computer is an agent and the person supervises.

## §9 Mockups

The demo canvas, **"World OS — existing apps inside World"**
(<https://claude.ai/artifact/6tg4kpqJqW41yr637S9cQM>, private to Mark until shared), has eight
boards with sample data:

1. How an app gets into the ledger (the three doors and the shut one; §3)
2. Blender in World on macOS (the Needs-you moment; CLAIMED and VERIFIED; the `why` chain)
3. macOS and Linux (today's measured limits, D-WORLD-123)
4. Firefox: browsing as a granted effect (the per session, per site, per request switch)
5. What World adds to any app (a normal OS beside World, nine points; app model §6)
6. Blender with the full episode view, opened on demand
7. Firefox with the full episode view, opened on demand
8. The actual chrome: a tab on each window (§4)

Its source is not committed here. Boards still to make, one per gap in §5: the stack; a tool's
life from one-off to kept app; the home screen; the grants overview; a day of a long-running
agent's trace.

## §10 Where each piece lives on the roadmap

| Piece | Row | Status |
|---|---|---|
| launch a published app; outputs and checks | 274 | NEXT after row 243 V4 |
| app mode, the World strip, Quit to the episode | 276 | NEXT after rows 274 M2 and 151 |
| A2UI renderer and validator | 151 | NEXT after row 274 M2 |
| door 1: open in the program; your saves as steps | 215, 216 | NEXT on the attended track |
| door 2: MCP and A2A connectors | 277 | NEXT after row 276, design first |
| door 3: program exec profiles; device grants; long runs | 214, 210, 145 | 214 and 210 PARKED; 145 NEXT after 274 M2 |
| browsing as a granted effect for a person | 208 | PARKED post-1.x |
| agent network (forge, package docs) | 146, 162 | PARKED |
| World as the session; Omarchy | 211, 212 | PARKED post-1.x |
| retention of the log | 204 | PARKED post-1.x |
| door depth as a declared property that caps delegation | **278** | PARKED post-1.x, design first |
| the chrome on other apps' windows | **279** | PARKED post-1.x, design first |
| promotion of a one-off tool to a kept app | **280** | PARKED post-1.x, design first |
| standing grants and the grants overview | **281** | PARKED post-1.x, design first |
| home: what you see first; a day's trace | **282** | PARKED post-1.x, design first |
| who sees a trace; sharing and redaction | **283** | PARKED post-1.x, design first |
| bundles: publish and fork a personal OS | **284** | PARKED post-1.x, design first |
| checking the checks; taste sign-off as its own evidence | **285** | PARKED post-1.x, design first |

## §11 Open questions

1. **Ratify "the episode is the atom"?** "Agents never drive pixels in World" is ruled
   (D-WORLD-139 = A). "The episode is the atom, the prompt its seed" is still only the
   thread's position. Should it be a ledger ruling too?
2. **Which grain for a person's network grant** (row 208): per session, per site or per
   request?
3. **Does door depth cap the rung by law, or only inform it** (row 278)?
4. **macOS chrome:** is the Accessibility permission acceptable for a window tab, or does the
   chrome wait for Linux (row 279)?
5. **Exported files:** should a file that leaves World carry its episode as provenance, and in
   what form?
6. **What does a person see first** (row 282): episodes, tools or grants? The post asks its
   readers the same.
7. **Where does a shared trace live**, and who redacts it (row 283)? Multi-user World is M7/M8.
8. **What counts as "earned repeat use"** for promotion (row 280): a count, a person's choice,
   or both?

## §12 The boundary this keeps

- World is not a replacement for macOS or Linux (DESIGN §2). The chrome is a shell around
  other apps' windows, not a window system, except where World is already the session
  (row 211).
- Nothing here moves into the kernel. Every item is a grant, a law in AILANG with a drift test
  (row 275), a projection, or packaging.
- No app-drawn approvals, no app-supplied code in a face (row 151 rule 4, app model §9).
- No app store. Bundles ride the registry (row 274 M1b).
