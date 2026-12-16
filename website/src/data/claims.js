// Every factual claim the homepage makes, with the grade its evidence earns today.
//
// Grades follow World's own evidence roster (the decision packet's four grades), plus
// ASPIRATION for a claim with no evidence yet. ASPIRATION is allowed only while the site is
// unlaunched: design_docs/planned/w-website-claims-roadmap.md (row 323) turns this file into
// website/claims.json with a CI check, and each ASPIRATION names the queue row that earns it.
//
//   PROVEN     a machine-checked proof (Z3) backs it
//   TESTED     a test or a pre-registered measurement backs it
//   ATTESTED   a recorded effect or ledger backs it
//   CLAIMED    stated, not yet checked
//   ASPIRATION not true yet; the named row makes it true

const REPO = 'https://github.com/sunholo-data/ailang-world/blob/dev/';

export const GRADES = {
  PROVEN: {label: 'Proven', hint: 'A machine-checked proof backs this.'},
  TESTED: {label: 'Tested', hint: 'A test or pre-registered measurement backs this.'},
  ATTESTED: {label: 'Attested', hint: 'A recorded effect or ledger backs this.'},
  CLAIMED: {label: 'Claimed', hint: 'Stated, not yet checked.'},
  ASPIRATION: {label: 'Roadmap', hint: 'Not true yet. A queue row is working on it.'},
};

export const CLAIMS = {
  floor: {
    grade: 'TESTED',
    text: 'Claude Code and Codex did no worse inside World than with a shell: 69/69 tasks each, with 17.9% and 5.7% less overhead, over 414 pre-registered graded runs.',
    evidence: `${REPO}design_docs/verification/world-floor-final-2026-10-15/README.md`,
  },
  floorFailures: {
    grade: 'ATTESTED',
    text: 'The two earlier benchmark runs that failed are published in full.',
    evidence: `${REPO}design_docs/verification/world-floor-final-2026-10-14/README.md`,
  },
  provenance: {
    grade: 'TESTED',
    text: 'Provenance walks verified answers to real "why" questions in 25 to 55 seconds, faster than a log search on each.',
    evidence: `${REPO}design_docs/verification/w-provenance-teeth-unseeded-baselined-walk/index.md`,
  },
  provenanceUnique: {
    grade: 'ASPIRATION',
    row: 326,
    text: 'World answers "why" questions a shell cannot answer at all.',
  },
  replayGate: {
    grade: 'TESTED',
    text: 'A new AILANG release is adopted only when its replay goldens are byte-identical.',
    evidence: `${REPO}website/docs/reference/transitions-manifest.md`,
  },
  replayAll: {
    grade: 'ASPIRATION',
    row: 327,
    text: 'Every committed episode replays bit for bit.',
  },
  rollback: {
    grade: 'TESTED',
    text: 'Restoring a clean checkpoint undid a botched 4-file refactor in one call, for Claude Code, Codex and pi alike.',
    evidence: `${REPO}design_docs/verification/world-self-heal-ab-2026-12-16/README.md`,
  },
  selfHealAB: {
    grade: 'TESTED',
    text: 'With checkpoint tools, agents recovered from a broken workspace with 56 to 71% fewer workspace calls than repairing by hand (one run per agent).',
    evidence: `${REPO}design_docs/verification/world-self-heal-ab-2026-12-16/README.md`,
  },
  selfRepair: {
    grade: 'ASPIRATION',
    row: 328,
    text: 'Agents find and use recovery on their own, unprompted, measured over repeated runs.',
  },
  dogfood: {
    grade: 'ATTESTED',
    text: '67 episodes shipped 46 pull requests from inside World.',
    evidence: `${REPO}design_docs/verification/world-dogfood/episodes.md`,
  },
  laws: {
    grade: 'TESTED',
    text: '200 policy rules are written as AILANG laws and checked in CI, with none left only in Go.',
    evidence: `${REPO}design_docs/semantic-laws.json`,
  },
  noContainer: {
    grade: 'ASPIRATION',
    row: 330,
    text: 'An escape red-team across every supported agent, published.',
  },
  apps: {
    grade: 'ATTESTED',
    text: 'A docparse conversion took 22 s routed through an agent and 0.17 s as a World app action.',
    evidence: `${REPO}design_docs/planned/w-world-applications.md`,
  },
  agentsCase: {
    grade: 'ATTESTED',
    text: "Claude's first-person case for World, July 2026.",
    evidence: `${REPO}design_docs/AN-AGENTS-CASE.md`,
  },
  moreVoices: {
    grade: 'ASPIRATION',
    row: 329,
    text: 'Codex, pi, Antigravity and Gemini asked the same question after their first World episodes.',
  },
};

// Agents, each with the grade of the evidence that it works with World.
export const AGENTS = [
  {name: 'Claude Code', grade: 'TESTED', via: 'MCP, ACP, plugin'},
  {name: 'Codex', grade: 'TESTED', via: 'MCP, ACP'},
  {name: 'pi', grade: 'TESTED', via: 'MCP adapter, hosts init', row: 325},
  {name: 'Antigravity', grade: 'CLAIMED', via: 'ACP, hosts init', row: 325},
  {name: 'Any ACP agent', grade: 'CLAIMED', via: '--acp-cmd', row: 324},
  {name: 'Any MCP client', grade: 'CLAIMED', via: '/mcp/', row: 324},
];

// Counts from the mission record, 2026-12-16.
export const NUMBERS = [
  {value: '538', label: 'mission iterations', grade: 'ATTESTED', evidence: `${REPO}design_docs/world-mission-index.md`},
  {value: '976', label: 'merged pull requests', grade: 'ATTESTED', evidence: 'https://github.com/sunholo-data/ailang-world/pulls?q=is%3Apr+is%3Amerged'},
  {value: '140+', label: 'recorded human decisions', grade: 'ATTESTED', evidence: `${REPO}design_docs/world-mission.md#human-decision-ledger-authoritative-current-state`},
  {value: '200', label: 'policy laws checked in CI', grade: 'TESTED', evidence: `${REPO}design_docs/semantic-laws.json`},
  {value: '414', label: 'graded benchmark runs', grade: 'TESTED', evidence: `${REPO}design_docs/verification/world-floor-final-2026-10-15/README.md`},
  {value: '3,318', label: 'Go tests and fuzzers', grade: 'ATTESTED', evidence: 'https://github.com/sunholo-data/ailang-world'},
];
