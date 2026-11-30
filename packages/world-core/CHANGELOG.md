# Changelog — world/core

## 0.1.4 — 2026-11-30

**Fix: `commit` denies a world below genesis.** `applyRevision` requires `w.revision >= 0`, but
`commit` called it whenever `commitAllowed` held, and `commitAllowed` does not look at the
revision. `World` is a plain exported record, so a caller could pass `revision: -1`, an
accepted verification and a matching proposal, and get `Applied` with a revision-0 world back.
AILANG `verify --strict`'s call-site `requires` check found it (witness `w.revision = -1`).

- `world/transitions.ail` `commit` now returns `Denied("world revision below genesis")` when
  `w.revision < 0`, before `commitAllowed` is consulted. Every other input behaves as in 0.1.3.
- The package smoke gains a third arm: a below-genesis world, planned and verified, is denied.

No exported signature changed, so both interface hashes are unchanged from 0.1.3.
Contracts: **16 verified, 0 refuted**. Effects: still **none**.

## 0.1.3 — 2026-11-29

**Test-only release: `applyRevision` carries inline test rows.** No exported signature, contract
or function body changed, so both interface hashes are unchanged from 0.1.2.

- `world/transitions.ail` `applyRevision` gains two record-valued `tests` rows (a world at
  revision 0 and at revision 41). World's Go transcription of the law (`host/coordinator/plan.go`
  `planCommit`) replays them in a drift test, so the Go and the law cannot drift apart.
- Record-valued test expectations need AILANG v0.64.1 (v0.41.0 cannot evaluate them); World's
  pins moved there on 2026-11-29 (row 275 S2).

Contracts: **16 verified, 0 refuted**. Effects: still **none**.

## 0.1.2 — 2026-11-16

**Compiler-compatibility release: the kernel's contracts type-check under AILANG v0.60.4**, which
type-checks `requires`/`ensures` clauses. No exported signature changed; the proven laws are
unchanged.

- Two exported instances are **added**: `Eq[EvidenceGrade]` and `Eq[TimeoutOutcome]`
  (`deriving (Eq)`), so `gradeOf`'s and `timeoutOutcome`'s `ensures`, which compare results with
  `==`, type-check. Code that compares these values with `==` compiles against 0.1.2 and not
  against 0.1.1. Neither interface hash records derived instances, so both are unchanged.
  The two `deriving` lines are credited to PR #565.
- `plan`'s and `verify`'s `ensures` are restated field-wise: each `HashRef` comparison is written
  as `.algo == … && .digest == …`, the idiom `applyRevision` already used, because `HashRef` has
  no `Eq` instance.

Contracts: **16 verified, 0 refuted**. Effects: still **none**.

## 0.1.1 — 2026-09-30

**Proof hardening of the pure semantic core. No exported signature changed** — the interface
hashes (v1 and v2, 53 signatures) are identical to 0.1.0, so every consumer of 0.1.0 compiles
unchanged against 0.1.1.

- **Five kernel exports now carry Z3-proven contracts:** `proposalMatchesWorld` and
  `verificationMatchesProposal` (exact field identity through `sameRef`), `commitAllowed`,
  `plan` and `verify`. Every added `ensures` restates what the unchanged body already
  computes; no function body changed.
- **Three exports are explicitly exempt, with the measured reason in the source:** the pinned
  compiler's specification encoder cannot state their exact laws — `renderRef` (string
  interpolation in `ensures`), `cacheKey` and `commit` (each calls a user function the encoder
  skips as not SMT-encodable). Named inline tests and the package smoke exercise them; they
  are recorded exemptions, not claimed proofs.
- **The smoke program gained a rejected-commit arm**: an unaccepted verification must be
  denied, so a commit that ignored the verdict fails the package's own smoke run.

Contracts: **16 verified, 0 refuted**, uncontracted exports **8 → 3**. Effects: still
**none**.

## 0.1.0 — 2026-09-21

**The first publish of AILANG World's pure semantic core** — the four frozen modules the
world graph is defined in, projected deterministically from their canonical sources in this
repository and published through World's own propose → verify → commit pipeline (clause 7,
controlled self-modification proven once).

- **`world/types`** — the immutable, content-addressed world-graph vocabulary.
- **`world/contracts`** — `isValidNextWorld` and the validity predicates, Z3-proven.
- **`world/transitions`** — `applyRevision` and the pure transition functions; a transition
  is a value, so replay reconstructs state from pure transitions plus recorded effect
  results rather than from a log of mutations.
- **`world/logepoch`** — `sameRef` / `servesEntry`, the log-epoch semantics that let the
  interpreter version be pinned and transition functions be content-addressed (DESIGN.md
  open question 11), decided before the log format froze.

Effects: **none**. All 19 exported functions are pure, and the package declares an empty
effect ceiling — the core is a pure semantic kernel by construction, and the broker is the
only path to the outside world (clause 3).

Contracts: **11 verified, 0 refuted** under the pinned compiler. The projection is
byte-identical to its canonical sources, asserted by sha256 per module, and the published
tarball's identity is fixed by a committed ready-packet golden that the readiness gate
compares field by field before any publish is permitted.
