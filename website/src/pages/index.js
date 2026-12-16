import React from 'react';
import clsx from 'clsx';
import Link from '@docusaurus/Link';
import useBaseUrl from '@docusaurus/useBaseUrl';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import Layout from '@theme/Layout';
import ThemedImage from '@theme/ThemedImage';
import {
  AppWindow,
  ArrowRight,
  Bot,
  BookOpen,
  Check,
  Eye,
  FileCode2,
  HeartPulse,
  History,
  KeyRound,
  Layers,
  Lock,
  Network,
  Play,
  Plug,
  Radio,
  RotateCcw,
  Scale,
  ShieldCheck,
  SquareTerminal,
  Users,
  X,
} from 'lucide-react';
import {AGENTS, CLAIMS, GRADES, NUMBERS} from '../data/claims';
import styles from './index.module.css';

const GITHUB_URL = 'https://github.com/sunholo-data/ailang-world';
const AGENTS_CASE_URL = `${GITHUB_URL}/blob/dev/design_docs/AN-AGENTS-CASE.md`;
const ROADMAP_DOC_URL = `${GITHUB_URL}/blob/dev/design_docs/planned/w-website-claims-roadmap.md`;

function GitHubMark({size = 18}) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" fill="currentColor">
      <path d="M12 .5C5.65.5.5 5.65.5 12a11.5 11.5 0 0 0 7.86 10.92c.58.1.79-.25.79-.56v-2c-3.2.7-3.87-1.37-3.87-1.37-.53-1.33-1.28-1.69-1.28-1.69-1.05-.72.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.77 2.71 1.26 3.37.96.1-.75.4-1.26.73-1.55-2.56-.29-5.25-1.28-5.25-5.7 0-1.26.45-2.29 1.19-3.1-.12-.29-.52-1.47.11-3.06 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.77 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.77.11 3.06.74.81 1.19 1.84 1.19 3.1 0 4.43-2.7 5.4-5.26 5.69.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z" />
    </svg>
  );
}

// ---------- Evidence grades ----------

function Grade({grade, row}) {
  const g = GRADES[grade];
  const title = row ? `${g.hint} Roadmap row ${row}.` : g.hint;
  return (
    <span className={clsx(styles.grade, styles[`grade${grade}`])} title={title}>
      {g.label}
    </span>
  );
}

function Claim({id, children}) {
  const c = CLAIMS[id];
  const body = children || c.text;
  return (
    <p className={styles.claim}>
      <Grade grade={c.grade} row={c.row} />
      <span className={styles.claimText}>
        {c.evidence ? (
          <a href={c.evidence} className={styles.claimLink}>
            {body}
          </a>
        ) : (
          body
        )}
      </span>
    </p>
  );
}

// ---------- Hero ----------

// Real captures from an isolated demo World (a small Go repo, three episodes: Claude Code
// twice, Codex once), never from a working store. Row 333 owns the capture recipe.
const TOUR = [
  {
    img: 'approve.jpg',
    kicker: 'Before',
    title: 'You see exactly what the agent may touch',
    text: 'An episode starts as a request: one repository, one new worktree, ten capabilities each scoped to that worktree with a budget, and an hour of life. Nothing runs until a person approves it.',
  },
  {
    img: 'heads-live.jpg',
    kicker: 'During',
    title: 'Live work, confined and on the record',
    text: 'A running episode sits beside the main line it will merge into, marked confined and named by agent. The rail says what needs you, what is live and what you decided.',
  },
  {
    img: 'apps.jpg',
    kicker: 'Up a level',
    title: 'World Apps: the same boundary, packaged',
    text: 'An app is a manifest: the agent, the capabilities it may use, the outputs it may write and the checks its work must pass. Run it again and it is the same typed transition.',
  },
];

const REPORT = `$ ailang-worldd episode report csv-import
episode csv-import: 19 calls, entries 9-27, 09:18:47Z .. 09:19:39Z
calls by tool:
  ailang-read             6
  workspace-exec          6
  ailang-edit             4
  ailang-write            2
  workspace-list          1
budgets (minted / used / left):
  Workspace.Exec@worktree     50      6     44
  Workspace.Read@worktree     50      7     43
  Workspace.Write@worktree    50      6     44
plan refusals (refused before any effect): 0
handler refusals (effect allowed, handler ok:false): 0`;

const WHY = `$ ailang-worldd why 24
why: entry 24 (matched by entry index)
  ✓ world   sha256:0c6f0bee…  revision 24
  ✓ entry   sha256:e3db1667…  #24 writtenBy coordinator:mcp
  ✓ record  sha256:80da66a8…  invocation mcp:csv-import:917b1703…
  ✓ input   sha256:0959fcc3…  {"args":["./..."],"command":"go-test"}
  ✓ plan    sha256:726f179f…  1 effect: Workspace.Exec@worktree
  ✓ effect  sha256:7081c7c3…  e1 allowed, budget 47→46
  ✓ output  sha256:5a16d258…  1512 B = world.stateRoot
all 7 link(s) verified`;

function ProductShot() {
  const light = useBaseUrl('/media/ailang-world-product-timeline-light.jpg');
  const dark = useBaseUrl('/media/ailang-world-product-timeline-dark.jpg');
  return (
    <figure className={styles.shot}>
      <a href={dark} className={styles.shotLink}>
        <ThemedImage
          className={styles.shotImg}
          alt="The World surface timeline after three agent episodes landed on main"
          sources={{light, dark}}
        />
      </a>
      <figcaption className={styles.shotCaption}>
        The World surface after three episodes in a demo repo: Claude Code twice, Codex once. Each
        step landed through World&apos;s tools and carries its provenance.
      </figcaption>
    </figure>
  );
}

function TourItem({t}) {
  const src = useBaseUrl(`/media/ailang-world-product-${t.img}`);
  return (
    <article className={styles.tourItem}>
      <a href={src} className={styles.tourImgLink}>
        <img className={styles.tourImg} src={src} alt={t.title} />
      </a>
      <div className={styles.tourText}>
        <p className={styles.kicker}>{t.kicker}</p>
        <h3 className={styles.h3}>{t.title}</h3>
        <p className={styles.propText}>{t.text}</p>
      </div>
    </article>
  );
}

function Tour() {
  return (
    <section className={styles.section}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>See it run</p>
          <h2 className={styles.h2}>One episode, from request to proof</h2>
          <p className={styles.lede}>
            Real captures from a demo World, not mock-ups. The agents had no shell and no file tools
            of their own: everything they did went through World.
          </p>
        </div>
        <div className={styles.tour}>
          {TOUR.map((t) => (
            <TourItem key={t.img} t={t} />
          ))}
        </div>
        <div className={styles.terms}>
          <figure className={styles.term}>
            <figcaption className={styles.termCap}>
              <span className={styles.termTag}>After</span> What it did, and what it was allowed
            </figcaption>
            <pre className={styles.termPre}>{REPORT}</pre>
          </figure>
          <figure className={styles.term}>
            <figcaption className={styles.termCap}>
              <span className={styles.termTag}>Why</span> One step, walked back and checked
            </figcaption>
            <pre className={styles.termPre}>{WHY}</pre>
          </figure>
        </div>
      </div>
    </section>
  );
}

function Hero() {
  return (
    <header className={styles.hero}>
      <div className={styles.heroGlow} aria-hidden="true" />
      <div className={clsx(styles.container, styles.heroGrid)}>
        <div className={styles.heroCopy}>
          <p className={styles.eyebrow}>A semantic operating environment for AI work</p>
          <h1 className={styles.heroTitle}>
            AILANG <span className={styles.accent}>World</span>
          </h1>
          <p className={styles.heroLead}>
            Unix made everything a file. World makes everything a <strong>typed state transition</strong>.
          </p>
          <p className={styles.heroSub}>
            Agents propose. A verifier checks. Only verified, authorized changes commit, and every one
            of them can be observed, replayed and rolled back. Safe authority for any agent, without a
            container in sight.
          </p>
          <div className={styles.heroActions}>
            <Link to="/docs/getting-started" className={clsx(styles.btn, styles.btnPrimary)}>
              <Play size={18} /> Get started
            </Link>
            <Link to="/docs/agents" className={clsx(styles.btn, styles.btnQuiet)}>
              <Bot size={18} /> For AI agents
            </Link>
            <a href={GITHUB_URL} className={clsx(styles.btn, styles.btnQuiet)}>
              <GitHubMark /> GitHub
            </a>
          </div>
        </div>
      </div>
      <div className={clsx(styles.container, styles.heroShot)}>
        <ProductShot />
      </div>
    </header>
  );
}

// ---------- Film ----------

// The film is fetched into static/media/ at build time (scripts/fetch-media.sh); the
// tracked-binary gate keeps video out of git.
function Film() {
  const video = useBaseUrl('/media/ailang-world-intro.mp4');
  const poster = useBaseUrl('/media/ailang-world-intro-poster.jpg');
  return (
    <section className={clsx(styles.section, styles.filmSection)} aria-labelledby="film-title">
      <div className={clsx(styles.container, styles.narrow)}>
        <h2 id="film-title" className={styles.h2}>
          World in six minutes
        </h2>
        <p className={styles.lede}>
          The problem it solves, why it is more than a git worktree, how a change is proposed,
          verified and committed, and what it looks like to the person in charge.
        </p>
        <video
          className={styles.film}
          controls
          preload="none"
          playsInline
          poster={poster}
          aria-label="AILANG World explainer film, 6 minutes 8 seconds, narrated">
          <source src={video} type="video/mp4" />
        </video>
      </div>
    </section>
  );
}

// ---------- The trust problem ----------

const CONTRAST = [
  ['Every permission of the person who launched it', 'Only the capabilities its session was granted'],
  ['"What happened?" rebuilt from logs and git', 'Every input and effect recorded and queryable'],
  ['Mistakes found after they land', 'Proposals verified before they commit'],
  ['Undo means archaeology', 'Checkpoint, restore, roll forward to any past state'],
  ['Safety from a container you configure', 'Boundaries in the language and the broker'],
];

function TrustProblem() {
  return (
    <section className={styles.section}>
      <div className={clsx(styles.container, styles.split)}>
        <div>
          <p className={styles.kicker}>The problem</p>
          <h2 className={styles.h2}>Agents are fast. Trust is the bottleneck.</h2>
          <p className={styles.body}>
            Today an agent gets a shell, and a shell carries every permission of whoever started it.
            It stays safe only while the agent is careful, and careful is precisely the property you
            should not have to lease from a stochastic system.
          </p>
          <p className={styles.body}>
            World gives agents narrow, real authority instead: typed, checked before anything runs,
            and recorded after. Inside that boundary an agent can move at full speed, because the
            boundary does the worrying.
          </p>
        </div>
        <div className={styles.contrast} role="table" aria-label="A shell agent compared with an agent in World">
          <div className={styles.contrastHead} role="row">
            <span role="columnheader">Agent with a shell</span>
            <span role="columnheader">Agent in World</span>
          </div>
          {CONTRAST.map(([a, b]) => (
            <div key={a} className={styles.contrastRow} role="row">
              <span role="cell" className={styles.contrastOld}>
                <X size={15} aria-hidden="true" /> {a}
              </span>
              <span role="cell" className={styles.contrastNew}>
                <Check size={15} aria-hidden="true" /> {b}
              </span>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

// ---------- Four trust properties ----------

const PROPERTIES = [
  {
    icon: Eye,
    title: 'Observe',
    text: 'Every input an agent saw and every effect it caused is recorded at the broker. Ask why, and walk from any change back to the goal that started it.',
    claims: ['provenance', 'provenanceUnique'],
  },
  {
    icon: History,
    title: 'Replay',
    text: 'A pure transition plus its recorded effect results rebuilds any past state bit for bit. The language guarantees the pure part, so replay is a fact, not a reconstruction.',
    claims: ['replayGate', 'replayAll'],
  },
  {
    icon: RotateCcw,
    title: 'Roll back',
    text: 'History is append-only, so nothing is ever overwritten. Agents checkpoint before a risky step and restore when it fails, and any committed state can be rolled forward to.',
    claims: ['rollback'],
  },
  {
    icon: HeartPulse,
    title: 'Self-repair',
    text: 'Agents read their own status, history and summary. Refusals say exactly what was missing, and the verifier catches a confident mistake while it is still cheap. Agents recover without waking a human.',
    claims: ['selfHealAB', 'dogfood', 'selfRepair'],
  },
];

function Properties() {
  return (
    <section className={clsx(styles.section, styles.sectionAlt)}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>What trust is made of</p>
          <h2 className={styles.h2}>Observe. Replay. Roll back. Self-repair.</h2>
          <p className={styles.lede}>
            The four things an agent needs to be trusted with real work, and the four things agents
            themselves ask for when they want to succeed.
          </p>
        </div>
        <div className={styles.props}>
          {PROPERTIES.map(({icon: Icon, title, text, claims}) => (
            <article key={title} className={styles.prop}>
              <div className={styles.propIcon}>
                <Icon size={22} aria-hidden="true" />
              </div>
              <h3 className={styles.h3}>{title}</h3>
              <p className={styles.propText}>{text}</p>
              <div className={styles.propClaims}>
                {claims.map((id) => (
                  <Claim key={id} id={id} />
                ))}
              </div>
            </article>
          ))}
        </div>
        <GradeLegend />
      </div>
    </section>
  );
}

function GradeLegend() {
  return (
    <p className={styles.legend}>
      Every claim on this page carries the grade of its evidence, the same grades World puts on an
      agent's work:{' '}
      {['TESTED', 'ATTESTED', 'CLAIMED', 'ASPIRATION'].map((g) => (
        <span key={g} className={styles.legendItem}>
          <Grade grade={g} />
        </span>
      ))}
      <a href={ROADMAP_DOC_URL} className={styles.legendLink}>
        How a claim earns its grade <ArrowRight size={14} />
      </a>
    </p>
  );
}

// ---------- The agents' case ----------

const PROMISES = [
  ['You are never blamed for what you were not shown.', 'Every input an agent received is recorded.'],
  ['Your constraints are legible.', 'Authority, budgets and contracts are types you read before acting.'],
  ['Your work compounds.', 'Verified evidence enters shared history; no agent re-derives what another proved.'],
  ['You are judged by evidence, not identity.', 'Verification checks artifacts, never the model name.'],
  ['Your blast radius is bounded by construction.', 'Which is what makes it safe to give you speed.'],
  ['No lock-in.', 'Open protocols, exportable history, replay that works outside World.'],
];

function AgentsCase() {
  return (
    <section className={styles.section}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>Designed with its residents</p>
          <h2 className={styles.h2}>What agents asked for</h2>
          <p className={styles.lede}>
            Before World was built, we asked an agent what it would use it for, and why it would choose
            it over a shell. Its answer shaped the design.
          </p>
        </div>
        <figure className={styles.bigQuote}>
          <blockquote>
            I don't experience the verifier as supervision. I experience it as the thing that makes my
            speed safe to use.
          </blockquote>
        </figure>
        <div className={styles.quotes}>
          <figure className={styles.quote}>
            <blockquote>
              I am the nondeterministic component in any system I inhabit; I would like to be the only
              one.
            </blockquote>
          </figure>
          <figure className={styles.quote}>
            <blockquote>
              Narrow real authority is worth more to me than broad authority I must spend attention
              second-guessing.
            </blockquote>
          </figure>
          <figure className={styles.quote}>
            <blockquote>
              You shouldn't have to trust my narrative about the world when the world can answer
              directly. Honestly, neither should I.
            </blockquote>
          </figure>
        </div>
        <p className={styles.attribution}>
          Claude, asked what it would use AILANG World for, July 2026.{' '}
          <a href={AGENTS_CASE_URL}>
            Read the full statement <ArrowRight size={14} />
          </a>
        </p>
        <div className={styles.voices}>
          <Claim id="moreVoices" />
        </div>

        <h3 className={clsx(styles.h3, styles.promisesTitle)}>Six promises World makes to its agents</h3>
        <ol className={styles.promises}>
          {PROMISES.map(([head, text], i) => (
            <li key={head} className={styles.promise}>
              <span className={styles.promiseNum}>{i + 1}</span>
              <div>
                <strong>{head}</strong>
                <span>{text}</span>
              </div>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

// ---------- Boundaries without containers ----------

const LAYERS = [
  {
    icon: FileCode2,
    title: 'Effects live in the type',
    text: 'An AILANG function cannot perform an effect its signature does not declare. The compiler refuses it before it runs.',
  },
  {
    icon: KeyRound,
    title: 'Capabilities per session',
    text: 'An agent sees only the tools its session was granted, scoped to one worktree, for a limited time.',
  },
  {
    icon: ShieldCheck,
    title: 'A broker for every effect',
    text: 'Each effect passes a capability and budget check, and is recorded whether it was allowed, denied or failed.',
  },
  {
    icon: Scale,
    title: 'Policy written as law',
    text: 'The rules World enforces are AILANG laws, checked in CI. New policy cannot hide in Go.',
  },
  {
    icon: Lock,
    title: 'Locked out at the protocol',
    text: 'Over ACP, World tells the agent it has no file system and no terminal of its own. Only World tools are permitted.',
  },
  {
    icon: SquareTerminal,
    title: 'A light sandbox for the rest',
    text: 'The one tool that runs ordinary commands runs only operator-listed ones, with no network and writes kept to the worktree.',
  },
];

function Boundaries() {
  return (
    <section className={clsx(styles.section, styles.sectionDark)}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>Explicit authority</p>
          <h2 className={styles.h2}>Boundaries from the language, not a container</h2>
          <p className={styles.lede}>
            A container limits what a process can reach. World limits what an agent is allowed to do,
            and checks it before anything runs. No Docker, no VM, nothing to configure per agent: the
            boundary is the same one the compiler and the broker already enforce.
          </p>
        </div>
        <ol className={styles.layers}>
          {LAYERS.map(({icon: Icon, title, text}, i) => (
            <li key={title} className={styles.layer}>
              <span className={styles.layerNum}>{String(i + 1).padStart(2, '0')}</span>
              <Icon size={20} className={styles.layerIcon} aria-hidden="true" />
              <div>
                <h3 className={styles.layerTitle}>{title}</h3>
                <p className={styles.layerText}>{text}</p>
              </div>
            </li>
          ))}
        </ol>
        <div className={styles.claimRow}>
          <Claim id="laws" />
          <Claim id="noContainer" />
        </div>
        <Link to="/docs/security" className={styles.textLink}>
          The security model and its known limits <ArrowRight size={16} />
        </Link>
      </div>
    </section>
  );
}

// ---------- Any agent, open protocols ----------

const PROTOCOLS = [
  {icon: Plug, name: 'ACP', text: "Runs any ACP agent's session: start, prompt, cancel, permissions."},
  {icon: Network, name: 'MCP', text: 'The tools an agent is granted, filtered per session.'},
  {icon: Users, name: 'A2A', text: 'Agents that arrive as peers rather than tool callers.'},
  {icon: Radio, name: 'AG-UI', text: 'Streams every session live to the person watching.'},
];

function Agents() {
  return (
    <section className={styles.section}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>Protocol native</p>
          <h2 className={styles.h2}>Bring your agent</h2>
          <p className={styles.lede}>
            World invents no wire protocol where an open one exists. Any agent that speaks ACP or MCP
            can work inside it, with no AILANG knowledge needed at the door.
          </p>
        </div>
        <div className={styles.hub}>
          <div className={styles.hubCore}>
            <img src={useBaseUrl('/img/ailang-logo.svg')} alt="" width="44" height="44" />
            <span>World</span>
          </div>
          {PROTOCOLS.map(({icon: Icon, name, text}) => (
            <div key={name} className={styles.hubNode}>
              <Icon size={20} aria-hidden="true" />
              <strong>{name}</strong>
              <span>{text}</span>
            </div>
          ))}
        </div>
        <ul className={styles.agents}>
          {AGENTS.map(({name, grade, via, row}) => (
            <li key={name} className={styles.agent}>
              <span className={styles.agentName}>{name}</span>
              <span className={styles.agentVia}>{via}</span>
              <Grade grade={grade} row={row} />
            </li>
          ))}
        </ul>
        <div className={styles.claimRow}>
          <Claim id="floor" />
          <Claim id="floorFailures" />
        </div>
        <Link to="/docs/agents" className={styles.textLink}>
          Connect an agent <ArrowRight size={16} />
        </Link>
      </div>
    </section>
  );
}

// ---------- Up the abstraction ladder ----------

const LADDER = [
  {
    icon: FileCode2,
    name: 'AILANG',
    text: 'A language for AI authors: effects in the types, Z3 contracts, deterministic by construction.',
  },
  {
    icon: Layers,
    name: 'World',
    text: 'Typed transitions over an append-only, content-addressed log, with a broker for every effect.',
  },
  {
    icon: Bot,
    name: 'Agents',
    text: 'Episodes that propose, verify and ship, every step with its provenance.',
  },
  {
    icon: AppWindow,
    name: 'World Apps',
    text: 'Agents build deterministic, typed actions. Apps run without an agent, and build on each other.',
  },
];

function Ladder() {
  return (
    <section className={clsx(styles.section, styles.sectionAlt)}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>Moving up the stack</p>
          <h2 className={styles.h2}>From programs, to agents, to apps</h2>
          <p className={styles.lede}>
            An agent is the right tool for work nobody has done before. Once it is done, World turns it
            into an app: a typed, deterministic action that runs in milliseconds, costs no tokens and
            keeps the same provenance. Agents build apps; apps run without agents.
          </p>
        </div>
        <ol className={styles.ladder}>
          {LADDER.map(({icon: Icon, name, text}, i) => (
            <li key={name} className={clsx(styles.rung, i === LADDER.length - 1 && styles.rungTop)}>
              <Icon size={22} aria-hidden="true" />
              <strong>{name}</strong>
              <span>{text}</span>
            </li>
          ))}
        </ol>
        <div className={styles.appStat}>
          <div className={styles.appBar}>
            <span className={styles.appBarLabel}>Through an agent</span>
            <span className={clsx(styles.appBarFill, styles.appBarAgent)}>22 s</span>
          </div>
          <div className={styles.appBar}>
            <span className={styles.appBarLabel}>As a World app</span>
            <span className={clsx(styles.appBarFill, styles.appBarApp)}>0.17 s</span>
          </div>
          <Claim id="apps" />
        </div>
      </div>
    </section>
  );
}

// ---------- Built the way it says ----------

function Numbers() {
  return (
    <section className={styles.section}>
      <div className={styles.container}>
        <div className={styles.sectionHead}>
          <p className={styles.kicker}>Built the way it says</p>
          <h2 className={styles.h2}>An agent loop builds World, and every step is on the record</h2>
          <p className={styles.lede}>
            World is built by an autonomous mission loop with human ratification gates. Every
            iteration, decision and failed run is published, the failures included.
          </p>
        </div>
        <div className={styles.numbers}>
          {NUMBERS.map(({value, label, grade, evidence}) => (
            <a key={label} href={evidence} className={styles.number}>
              <span className={styles.numberValue}>{value}</span>
              <span className={styles.numberLabel}>{label}</span>
              <Grade grade={grade} />
            </a>
          ))}
        </div>
      </div>
    </section>
  );
}

// ---------- Where it goes ----------

const AMBITION = [
  ['A project that maintains itself', "World's own mission loop runs on World."],
  ['Fleets under one human', 'Hundreds of agent workstreams; the human writes the constitution, not every review.'],
  ['Packages that keep themselves green', 'Dependencies bumped, breakage repaired, evidence attached, indefinitely.'],
  ['Real authority, delegated', 'Deploys and budgeted spend held by agents behind capability and evidence gates.'],
  ['The training flywheel', 'Verified episodes train local models that take on more verified work.'],
  ['Agent economies', 'Contracts between agents, machine-adjudicated quality, reputation-priced work.'],
  ['Provenance across organizations', 'A working answer to how anyone trusts AI-built software at all.'],
];

function Ambition() {
  return (
    <section className={clsx(styles.section, styles.sectionAlt)}>
      <div className={clsx(styles.container, styles.narrow)}>
        <p className={styles.kicker}>Where it goes</p>
        <h2 className={styles.h2}>The ambition ladder</h2>
        <p className={styles.lede}>
          Each rung is claimed only when the one below it has met its gate with evidence.
        </p>
        <ol className={styles.ambition}>
          {AMBITION.map(([head, text], i) => (
            <li key={head}>
              <span className={styles.ambitionRung}>R{i + 1}</span>
              <div>
                <strong>{head}</strong>
                <span>{text}</span>
              </div>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

// ---------- Closing ----------

function Closing() {
  return (
    <section className={clsx(styles.section, styles.closing)}>
      <div className={styles.container}>
        <h2 className={styles.closingTitle}>
          The underlying OS executes bytes. <span className={styles.accent}>World executes intent.</span>
        </h2>
        <div className={styles.heroActions}>
          <Link to="/docs/getting-started" className={clsx(styles.btn, styles.btnPrimary)}>
            <Play size={18} /> Get started
          </Link>
          <Link to="/docs/intro" className={clsx(styles.btn, styles.btnQuiet)}>
            <BookOpen size={18} /> What is AILANG World
          </Link>
          <a href="https://ailang.sunholo.com" className={clsx(styles.btn, styles.btnQuiet)}>
            <Network size={18} /> The AILANG language
          </a>
        </div>
      </div>
    </section>
  );
}

export default function Home() {
  const {siteConfig} = useDocusaurusContext();
  return (
    <Layout title={siteConfig.title} description={siteConfig.tagline}>
      <div className={styles.page}>
        <Hero />
        <main>
          <Film />
          <Tour />
          <TrustProblem />
          <Properties />
          <AgentsCase />
          <Boundaries />
          <Agents />
          <Ladder />
          <Numbers />
          <Ambition />
          <Closing />
        </main>
      </div>
    </Layout>
  );
}
