# Row 291 — Package-scoped grants S2b sprint plan

Iteration 491 · design r2 · option A implemented as D.

**Apply parent** `b70b6ec170dac3758cddfe2f990aeef24e6ac7ad` (clean detached HEAD, S1 #843 and S2a #844, V1). Apply [design r2](w-package-scoped-grants.md) §§3.1–3.5, 3.7, 5 and 6 and the [S2a outline and amendments](w-package-scoped-grants-s2-sprint-plan.md) under the [coding standards](../coding-standards.md). D-WORLD-145 applies default A for this plan and keeps activation attended (V12).

## Milestones

| Checkpoint | Increment estimate | Cumulative changed lines | Exact incremental files |
|---|---:|---:|---|
| M1 · Atomic credentials reservation | +217/−13 = 230 | 230 | `host/store/credentials.go`, `host/store/credentials_package_reservations.sql`, `host/store/package_reservations.go`, `host/store/package_reservations_test.go` |
| M2 · Physical leaf review, create and recovery | +233/−3 = 236 | 466 | `host/broker/package_reservation.go`, `host/broker/package_reservation_test.go`, `host/broker/package_scope_preflight.go` |
| M3 · Staged worker mint and overlap law | +224/−19 = 243 | 709 | `host/authority/mint.go`, `host/authority/package_mint.go`, `host/authority/package_mint_test.go`, `host/broker/package_scope_laws.go`, `host/broker/package_scope_law_drift_test.go`, `packages/se-tools/se_tools/package_scope.ail`, `design_docs/semantic-laws.json`, `scripts/verify_ail.sh` |
| M4 · Attended reuse, staged CLI wiring | +221/−17 = 238 | 947 | `cmd/ailang-worldd/session_new.go`, `cmd/ailang-worldd/session_new_package.go`, `cmd/ailang-worldd/session_new_package_test.go` |
| M5 · Staged worker hydration and live refusal | +162/−5 = 167 | 1,114 | `host/authority/resolver.go`, `host/authority/readonly.go`, `host/authority/package_worker_hydration_test.go` |
| M6 · Judge follow-ups and dispatch cut tests | +196/−15 = 211 | 1,325 | `host/approval/grant_scope_test.go`, `host/broker/package_scope_tool.go`, `host/broker/package_scope_tool_test.go`, `host/broker/package_scope_bind_test.go`, `host/transitionreg/transitionreg_test.go`, `host/daemon/episode_report.go`, `host/store/invocation_intents.go` |

One 30-minute executor run and at most **250 changed lines** per checkpoint. Count additions plus deletions including tests, generated output, comments and proof manifests. Sprint planning cap **1,500**. File budgets and measured comparators are in V11. Check the incremental numstat before review. Move unfinished work to S2c if a checkpoint would exceed the cap, with its dependent switch still closed.

**S2b ends unusable end-to-end.** Stage the reservation, attended workflow and hydration independently in disposable fixtures. Keep the public CLI and generic authority issuance refusals, the public resolver refusal, the descriptor refusal and the broker invocation refusal through M6 (V3, V4, V6). Keep the existing allowance, pending request, preset and App restrictions (V3). Do not add a flag, environment variable, daemon option or registry toggle to open any of these paths. `TestPackageGrantCutCLIFence`, `TestPackageWorkerHydration/live-resolver-closed`, `TestPackageGrantCutDescriptorFence` and `TestPackageGrantCutBrokerFence` are conjunctive cut witnesses. Each exercises a public boundary with a viable positive control and would expose opening that fence early. A selector-bearing fixture is for direct broker binding and cannot serve as a published descriptor. The inherited `TestPackageScopeIssuanceDisabled`, `TestPackageScopeDescriptorStaysInert` and `TestPackageScopeBindExactTriple` remain controls (G3/G5). A successful staged fixture proves its own path and uses an explicit test entry to that path.

Apply S2a amendments A1–A8 as inherited controls (V15). In this sprint, execute one run per row, run the focused checkpoint gates plus the controller merge check, keep A3 and the parity test, preserve the worker-law rows and narrow binding mutations, remove scratch, and retain the scope-aware invocation ID.

Prefer existing World types and se-tools laws. The database, locks, tty, Git episode check, path identities and generated policy are host effects. The strict reservation overlap law is a pure se-tools predicate. The pinned child owns source mutations. Reuse decision per checkpoint: M3 contributes its law to se-tools, and M1, M2, M4, M5 and M6 use host seams and the pinned child without an additional package dependency.

### M1 · Atomic credentials reservation

- Add credentials schema v12 with an episode- and canonical-scope-keyed reservation table and parent/root dev/ino. Preserve opaque `grants_json`, independent episode ownership and historical credential rows. Match fresh/open/explicit-upgrade schema paths. Keep v11 opens, ordinary mints and read-only legacy resolution working. Require v12 only for this feature. Use one identity encoding that round-trips Go's unsigned device/inode values without narrowing. The world store, its version and its schema stay outside the migration (V2).
- Add the narrow store commit entry for a reused-episode credential plus its reservation. Validate the episode key, start the existing credentials transaction, insert the reservation or match the exact same-scope identity, insert the credential and commit once. Refuse an identity mismatch on either the parent or leaf. Keep the reservation independent of a particular credential ID, revocation and expiry. Provide one deadline-bounded episode reservation read for the staged overlap check and subsequent worker hydration. The store receives trusted structured facts and does not decode grants or touch the filesystem. Serialize cross-scope review/validation in M3/M4 with the existing exclusive credentials writer and terminal episode lock.
- `TestPackageScopeReservationAtomic` uses the real store and a later constraint failure after reservation insertion, observes no visibility from a fresh read-only handle, and verifies positive commit, conflicting identity and revoke/reissue retention. `TestPackageReservationUpgrade` opens a v11 fixture, proves its legacy row is readable, exercises v11 package refusal, performs the explicit upgrade twice, then compares v12 fresh/upgraded reservation DDL and recorded data.
- G1, G8, G11. No exported pure law. Keep the table accessors effectful.

### M2 · Physical leaf review, create and recovery

- Use the existing exact-spelling and identity primitives (V6) to inspect a canonical worktree and a canonical package name. Verify the immediate parent exists under that worktree, is a real self-resolving directory and matches each physical component's spelling. Compare folded competing entry names, including on a case-sensitive filesystem. Refuse non-directory occupancy, all symlink aliases, ambiguous spellings and a known different module root. Distinguish an existing leaf from a single missing leaf. Carry the reviewed parent/root identities and leaf state as trusted host values.
- Recheck the reviewed facts after approval using the opened parent handle's identity and leaf state. Use `os.Root.Mkdir` on the single basename under the verified parent with exclusive creation (V11). Verify the new leaf with no-follow identity lookup. A leaf that appeared after review conflicts with the approved state. An existing leaf on a fresh review is inspected normally, including an empty leaf left by interrupted create-before-commit. Reject a missing parent before creation. Keep the operation check-and-create limited to the authorized directory.
- Return cleanup only for a leaf actually created by this mint. After a definitive rollback remove it with a single directory removal under the checked parent handle only if still the same empty directory. Return a reason when it was replaced, became non-empty, or cannot be verified. Preserve pre-existing leaves and their contents. No recursive removal. Exercise late parent replacement, concurrent occupancy, empty-leaf recovery and a populated or replaced cleanup target.
- G2, G8, G11. Keep exported host seams limited to I/O and identity codecs. A new separable pure policy helper belongs in the law module, with its binding in the same checkpoint.

### M3 · Staged worker mint and overlap law

- Add `packageReservationOverlap` over two decoded canonical worktree-relative dirs. Its `ensures` specifies strict slash-bounded containment in either order. The preconditions match the domain of `packageSourceContains` for both dirs. Keep it pure and reuse that predicate. Equality is the existing-reservation/reissue case. Add the Go mirror `PackageReservationOverlap` to the existing inventory binding and source-parsed drift test. Keep all existing identities and named rows (V10). Require six package-scope proof identities, 42 parsed package-scope rows, 1,090 se-tools named rows across 20 modules, 39 swept modules, 16 core identities and 42 kernel rows. AILANG teaching prompt v0.16.21 was loaded from the rc.4 pin (V13).
- Stage an authority entry for the approved reuse flow, separate from ordinary `Mint`, `MintBound`, `MintStarted`, `MintResumed`, request, operator and allowance minting. Share token generation, hash and row construction with the existing core (V3). Validate the whole grant set, require exactly one canonical worker scope, match it to the approved physical review and check the complete episode census. For disjoint roots create or reuse after approval. For same-scope reissue require the recorded identities. Apply the overlap law to every other row under the writer and episode locks, retaining reservations even after both credential expiry and revoke. Serialize different processes through the writer lock. Bind the approval to the facts that were reviewed, including episode and leaf state.
- Withhold the token and its output until the M1 commit returns success. On transaction failure call M2 cleanup only for a newly created leaf. If commit outcome cannot be established, read back the exact credential ID and reservation on the same credentials store before deciding the leaf is safe to remove. A durable credential or inconclusive readback retains the leaf and reports the failure without emitting a token. No second write transaction to reserve. A token-file failure after commit follows the existing revocation path (V3) and preserves the reservation.
- `TestPackageMintTransaction` calls the staged authority entry under fixture locks with an isolated store. Compare a real transaction failure to a durable positive mint, exercise disjoint roots, nested overlap in both directions, revoked/expired prior workers, same-root reissue, interrupted leaf recovery and a mixed grant set. Use a disposable SQLite insert failure after leaf creation and a staged fault at the commit/readback seam for an uncertain outcome. Add a request-mint refusal arm using the real request path, with no request consumption or credentials write.
- G1–G3, G7, G8, G11. M3 binds the new exported Go mirror in `design_docs/semantic-laws.json` in the same increment. Go hosts retain crypto, persistence and filesystem effects.

### M4 · Attended reuse, staged CLI wiring

- Keep production `runSessionNew` behind its existing `parseGrants` fence (V3). Stage a private `session new` reuse path from explicit raw specs through the same terminal review, lock, post-confirmation clock and private token-file path. Only the test assembles the staged entry. Reuse the one-spec parser and validate the raw complete set before preset merge or replacement. Require an existing linked Git episode, no preset, a distinct private `--out` and the complete worker grant allowlist. Reject new and non-Git episodes, missing parents, process grants, duplicates and incompatible resolved roots before prompting. Keep pending, operator, allowance and preset flows on their existing paths.
- Under the terminal episode lock and before opening the prompt, review the positively identified worktree and safe physical parent, root and leaf state, all grants/budgets, TTL and episode. Review the current read-only reservation census. Hold the episode lock through the write. On a human `y`, revalidate the reviewed facts and overlap under the credentials writer before leaf creation or mint. Show missing/existing and module-root compatibility when the daemon can resolve it. A trusted module-root input is injectable in the fixture. The stock CLI has no authoritative daemon module-root reading (V5). Mark this fact unresolved in staged review when absent and require binding-time equality when S2c connects dispatch. Close or decline before the writer and before any leaf, token or reservation creation.
- `TestAttendedPackageMintReuse` drives the staged CLI with a fake terminal and real worktree/store fixtures, observes the prompt before supplying `y`, and checks `--out` permissions and no stdout token. It compares a declined review, a known non-worktree module root, a pre-merge duplicate and invalid episode origins. Verify the prompted identity is the one committed and swap the reviewed parent while waiting for the answer in a separate arm. `TestPackageGrantCutCLIFence` exercises the actual CLI with otherwise equivalent valid arguments and a positive tty, and asserts the exact reserved-scope refusal, zero terminal opens and zero leaf/token/credential/reservation changes. Include a stock preset rejection and an ordinary reuse control in the same fixture.
- G3, G4, G8, G11. No export of the staged CLI entry and no option to enable it.

### M5 · Staged worker hydration and live refusal

- Prepare the worker hydration branch at the resolver's decode boundary (V4). Validate the complete set again, including expired grants, derive the one scope from those validated grants and require a matching durable reservation for the same episode and scope. Store errors remain errors, unknown/malformed/missing evidence remains a refusal. Carry the matched reservation as trusted binding data for later dispatch. Physical parent/root identity checks belong to each scoped mutation in S2c. Ordinary grants keep the existing point lookup. Use a staged bounded read seam on both `*store.Credentials` and `authority.ReadOnlyAt` and give the latter the same deadline and read-only guarantees as the ordinary lookup. Keep the live resolver's reserved-scope refusal before this branch and leave middleware on the existing resolver.
- `TestPackageWorkerHydration` exercises the staged branch with committed rows in a read-only reopen, including expired scoped grants with live worktree Read, stored mixed grants, a missing reservation, another episode's matching text and another scope in the same episode. Use the same input with the public resolver in the `live-resolver-closed` arm and prove ordinary credentials still resolve. Preserve A3's typed malformed-row status listing, with G9 as an external compatibility control (V4).
- G1, G3, G6, G8, G9 (controller), G11. Keep the lookup and grant validation in the host boundary. Any new exported pure helper in a ratcheted file requires a same-commit law binding or a reasoned `ratchet.exempt` row.

### M6 · Judge follow-ups and dispatch cut tests

- **NB-1.** Add `TestIsReservedGrantScopeSpelling` directly against `approval.IsReservedGrantScope`. Cover SimpleFold equivalents in the namespace, surrounding tab/Unicode whitespace, canonical scope, exact selector and unrelated literals. Verify reserved misspellings stay invalid to the codec. These rows go beyond the ASCII alias controls at V9.
- **NB-2.** Add `TestPackageScopedPolicyStateFence`. Isolate `PolicyPath` and `CacheDir` with the other path valid, for lexical and symlink-resolved positions inside the worktree outside the package. Assert typed errors, zero child launches, unchanged state on denial, and a paired successful child with policy mode `0600`. Test both a fresh policy and replacing an existing permissive `0644` file. Use the existing atomic `0600` writer at the scoped policy site to make the mode invariant for both cases (V9). Also extend `TestPackageScopedFileOps/delete-final-symlink` with a final link to an in-scope regular file and a regular-file delete control. The link refusal costs zero child spawns, including the constructor summary, and both link and target survive. Update the stale fixture generation comment to the pin using the recipe below. The staged adapter still uses the existing raw fixture bytes (V13).
- **NB-4.** Correct the comments in `host/daemon/episode_report.go` and `host/store/invocation_intents.go` to include `a2a:<episode>:package:<dir>:<task>` and the actual episode-prefix and authoritative episode checks alongside the legacy form. This is a comment-only change in those two files. G13 `ScopedInvocationIDComments` checks both comment sites independently.
- Add a decoded archived-registry fixture in `TestPackageGrantCutDescriptorFence`: start with a valid legacy revision, change only its descriptor requirements to selector or concrete-package bytes, and demand `DecodeRevision` reject them before any list or bind path can see them. Add `TestPackageGrantCutBrokerFence` with the lead's otherwise usable worktree Delete grant: the valid selector-bound Delete refuses with zero spend/handler calls, while the literal legacy binding runs once. Keep the existing direct-with-worker assertion in the combined G5 lane (V6). G4 and G3 own actual issuance and hydration witnesses. Run all G1–G13 at this cut, including the controller's G9 rerun and repo merge verification.
- No new exported pure policy in M6. Keep replay, registry and enumeration code outside this checkpoint.

## Named Go tests and gate mutations

Apply each mutation independently at its owning checkpoint in a disposable copy. Require the exact assertion, a selected test count greater than zero, and a restored positive control. For inherited fences, remove or bypass only the gate for the fresh arm named here. A prior test's unrelated failure is insufficient.

| Stage · mutation | Named test / arm | File and change | Assertion that fires |
|---|---|---|---|
| M1 · RESERVATION-ATOMIC | `TestPackageScopeReservationAtomic/late-insert-fails` | `host/store/credentials.go` — Commit the reservation independently before attempting the credential insert. | Duplicate credential error leaves no reservation for the attempt, read from a fresh handle. |
| M1 · RESERVATION-IDENTITY | `TestPackageScopeReservationAtomic/identity-conflict` | `host/store/package_reservations.go` — Allow same-scope lookup to succeed without comparing the persisted identities. | Attempt fails before a new credential row becomes visible. |
| M1 · RESERVATION-RETENTION | `TestPackageScopeReservationAtomic/revoke-reissue` | `host/store/credentials.go` — Delete the reservation as part of revoking the last credential for that worker. | Reservation persists after revoke and reissue uses the same identities. |
| M1 · RESERVATION-MIGRATION | `TestPackageReservationUpgrade/v11-to-v12` | `host/store/credentials.go` — Omit the v12 schema statement from upgrade while still bumping the version. | Explicit upgrade yields the same physical reservation table as fresh v12. |
| M2 · REVIEW-PARENT | `TestPackageReservationLeaf/missing-parent` | `host/broker/package_reservation.go` — Let an absent intermediate parent proceed as an absent leaf. | Review refuses immediately, with no directory created. |
| M2 · REVIEW-SPELLING | `TestPackageReservationLeaf/folded-leaf-occupied` | `host/broker/package_reservation.go` — Ignore folded competitors differing in case during missing-leaf review. | Refuse an existing `San` entry for reviewed `san` on both case-sensitive and insensitive volumes. **Superseded by amendment B2 (injected listing seam; a skip fails).** |
| M2 · REVIEW-SYMLINK | `TestPackageReservationLeaf/leaf-symlink` | `host/broker/package_reservation.go` — Accept an exactly named link to a safe in-tree directory as the approved existing leaf. | The staged review refuses it before approval. |
| M2 · CREATE-PARENT-IDENTITY | `TestPackageReservationLeaf/swapped-parent-handle` | `host/broker/package_reservation.go` — Create under the opened path without comparing the handle's identity to the reviewed one. | No directory in either parent, with a specific identity refusal. |
| M2 · CREATE-EXCLUSIVE | `TestPackageReservationLeaf/leaf-appeared` | `host/broker/package_reservation.go` — Treat occupancy after the missing-leaf review as permission to use that directory. | Approval to create refuses an intervening directory and keeps its identity intact. |
| M2 · RECOVERY-CLEANUP-IDENTITY | `TestPackageReservationLeaf/cleanup-replaced` | `host/broker/package_reservation.go` — Remove the current empty leaf without comparing to the created identity. | Replacement directory survives and refusal is reported. |
| M2 · RECOVERY-CLEANUP-EMPTY | `TestPackageReservationLeaf/cleanup-populated` | `host/broker/package_reservation.go` — Replace the single removal with recursive removal. | Populated leaf and its file survive, with a cleanup error. |
| M3 · MINT-CENSUS | `TestPackageMintTransaction/expired-and-revoked-overlap` | `host/authority/package_mint.go` — Filter reservation candidates by current live credential rows. | Ancestor and descendant still conflict after expiry/revoke. |
| M3 · MINT-SET | `TestPackageMintTransaction/mixed-grants` | `host/authority/package_mint.go` — Skip the whole-set validator in the staged entry while keeping canonical root extraction. | Scoped Write plus worktree Delete refuses before creating anything. |
| M3 · MINT-ROLLBACK-CALL | `TestPackageMintTransaction/commit-failure` | `host/authority/package_mint.go` — Swallow the new cleanup call when commit reports a rolled-back insert. | Newly created empty leaf is absent and no credential is returned. |
| M3 · MINT-TOKEN-AFTER-COMMIT | `TestPackageMintTransaction/commit-failure` | `host/authority/package_mint.go` — Pass the token to the caller before the reservation transaction returns. | No raw token or credential identity emitted on failed commit. |
| M3 · MINT-RECOVER-COMMIT | `TestPackageMintTransaction/interrupted-create` | `host/authority/package_mint.go` — Require every existing leaf to have a prior reservation. | Staged mint of the orphan empty leaf commits, keeping the already-existing identity. |
| M3 · MINT-AMBIGUOUS | `TestPackageMintTransaction/commit-readback-inconclusive` | `host/authority/package_mint.go` — Treat a failed readback as proof of rollback and remove the leaf. | Leaf remains, error is reported and no token leaves the authority call. |
| M3 · MINT-REQUEST-FENCE | `TestPackageMintTransaction/pending-request-closed` | `host/authority/mint.go` — Exempt only the pending-request lane from the reserved-scope refusal. | Valid pending worker request stays pending, with zero row, token and leaf changes. |
| M3 · OVERLAP-DRIFT | `TestPackageScopeLawDrift` / reversed overlap row | `host/broker/package_scope_laws.go` — Drop the right-root-as-ancestor term from the new mirror. | Parsed `packageReservationOverlap_test_2` expects true. |
| M4 · PROMPT-CREATE-LATE | `TestAttendedPackageMintReuse/declined` | `cmd/ailang-worldd/session_new_package.go` — Call the staged writer before the tty answer. | On decline the missing leaf, credentials, reservation and token file are all absent. |
| M4 · PROMPT-PHYSICAL-FACTS | `TestAttendedPackageMintReuse/review-and-approve` | `cmd/ailang-worldd/session_new.go` — Omit the new worker review line at the prompt. | Terminal sees the physical parent and missing leaf before answering. |
| M4 · PROMPT-DUPLICATES | `TestAttendedPackageMintReuse/duplicate-raw-spec` | `cmd/ailang-worldd/session_new_package.go` — Merge duplicate raw effect/scope pairs before validation. | Duplicate explicit worker grant refuses before the tty step. |
| M4 · PROMPT-LOCK | `TestAttendedPackageMintReuse/review-lock-held` | `cmd/ailang-worldd/session_new.go` — Release the held lock early for the staged worker just before prompting. | A competing identical episode lock attempt fails while the terminal is waiting. |
| M4 · PROMPT-RECHECK | `TestAttendedPackageMintReuse/parent-changed-during-review` | `cmd/ailang-worldd/session_new_package.go` — Replace the saved review with fresh parent/root facts after the answer. | The staged mint refuses the changed parent identity. |
| M4 · PROMPT-MODULE | `TestAttendedPackageMintReuse/incompatible-daemon-root` | `cmd/ailang-worldd/session_new_package.go` — Discard a nonempty trusted module root before passing facts to physical review. | Known different module root refuses before the tty. |
| M4 · PROMPT-REUSE-ONLY | `TestAttendedPackageMintReuse/new-and-non-git` | `cmd/ailang-worldd/session_new_package.go` — Accept new or degraded episodes into the staged preparation path. | Valid package specs with these episode origins get a reuse-only denial and zero tty opens. |
| M4 · PROMPT-PRIVATE-OUT | `TestAttendedPackageMintReuse/missing-private-out` | `cmd/ailang-worldd/session_new_package.go` — Accept worker review with an empty `--out` or world-readable output parent. | Both variants refuse before the tty. |
| M4 · CUT-CLI | `TestPackageGrantCutCLIFence/actual-session-new` | `cmd/ailang-worldd/session_new.go` — Connect the staged worker entry to the production command. | Valid package args get the staging error and open no tty, despite the available positive answer. |
| M5 · HYDRATE-SET | `TestPackageWorkerHydration/stored-mixed-grants` | `host/authority/resolver.go` — Remove the full-set validation from staged hydration. | Expired scoped Write plus live broad Write is refused. |
| M5 · HYDRATE-EPISODE | `TestPackageWorkerHydration/other-episode` | `host/authority/resolver.go` — Read the fixture's other-episode reservation instead of the row's episode. | Same scope from a different episode cannot yield a binding. |
| M5 · HYDRATE-RESERVATION | `TestPackageWorkerHydration/missing-or-other-scope` | `host/authority/resolver.go` — Build binding from grant text when the lookup lacks an exact scope match. | Same-episode wrong-root and missing evidence each refuse. |
| M5 · HYDRATE-EXPIRED-CLASS | `TestPackageWorkerHydration/expired-worker-live-read` | `host/authority/resolver.go` — Filter expired scoped grants out before deriving the binding's scope. | Binding retains the package identity and the independent live Read grant. |
| M5 · CUT-HYDRATION | `TestPackageWorkerHydration/live-resolver-closed` | `host/authority/resolver.go` — Replace the reserved-scope refusal with the staged worker hydrator. | Public resolver refuses a complete committed package row that the staged reader can hydrate. |
| M6 · RESERVED-FOLD | `TestIsReservedGrantScopeSpelling/simplefold` | `host/approval/grant_scope.go` — Restrict EqualFold to ASCII namespaces. | `PaCKaGe:packages/san` is caught as reserved and refused by the exact codec. **Superseded by amendment B4(b) (use U+212A).** |
| M6 · RESERVED-TRIM | `TestIsReservedGrantScopeSpelling/non-ascii-space` | `host/approval/grant_scope.go` — Trim ASCII spaces only, replacing `TrimSpace` with `strings.Trim(namespace, " ")`. | Tab and non-breaking-space namespace edges are reserved. |
| M6 · POLICY-FENCE | `TestPackageScopedPolicyStateFence/policy` | `host/broker/package_scope_tool.go` — Remove only the policy path from the full-worktree fence. | Both worktree-local policy paths refuse with zero writes and spawns. |
| M6 · CACHE-FENCE | `TestPackageScopedPolicyStateFence/cache` | `host/broker/package_scope_tool.go` — Remove only the cache path from the full-worktree fence. | Both cache paths refuse before child construction and the policy file is absent. |
| M6 · POLICY-MODE | `TestPackageScopedPolicyStateFence/replaces-permissive` | `host/broker/package_scope_tool.go` — Restore `os.WriteFile(path, policy, 0o600)` at the new atomic writer call. | Existing 0644 file is replaced with exact 0600 mode. |
| M6 · DELETE-FINAL-LINK | `TestPackageScopedFileOps/delete-final-symlink` | `host/broker/package_scope_tool.go` — For Delete only, suppress the preflight symlink refusal on a final link and pass the stripped in-scope basename to the child. | Exact typed symlink refusal and unchanged spawn count even if the child independently refuses. **Superseded by amendment B4(a) (the veto is `walkPackageScopeTarget` in `package_scope_preflight.go`; `delete-final-symlink` is a new subtest).** |
| M6 · CUT-DESCRIPTOR | `TestPackageGrantCutDescriptorFence/stored-selector` | `host/transitionreg/codec.go` — Return the typed revision immediately after `decodeRevisionValue`, bypassing both validation and validating re-encode on the read path only. | Forged stored revision is refused, while the ordinary revision decodes. |
| M6 · CUT-BROKER | `TestPackageGrantCutBrokerFence/lead-delete-selector` | `host/broker/confined.go` — Instantiate selector Delete under a live worktree grant and forward it to the ordinary handler. | Scope refusal and zero intent, debit and handler calls on this selector despite the valid lead grant. |
| M6 · GATE-ID-COMMENTS | `ScopedInvocationIDComments` (G13) | `host/daemon/episode_report.go` and `host/store/invocation_intents.go` — Restore each legacy-only comment independently. | The mutated file reports `scoped=0` and the control file reports `scoped=1`. |

### Named AILANG rows and gate mutations

Use the G7 command for every AILANG mutation. For a test-row verdict, patch the same expression in body and postcondition if the original contract detects the mutant first. Separately keep that original contract when checking the proof failure.

| Stage · mutation | Named identity | Change and assertion |
|---|---|---|
| M3 · OVERLAP-AIL-1 | `packageReservationOverlap_test_1` | `packages/se-tools/se_tools/package_scope.ail` — Drop left-root-as-ancestor. `packages/san`, `packages/san/sub` expects true. |
| M3 · OVERLAP-AIL-2 | `packageReservationOverlap_test_2` | Same file — Drop right-root-as-ancestor. `packages/san/sub`, `packages/san` expects true. |
| M3 · OVERLAP-AIL-3 | `packageReservationOverlap_test_3` | Same file — Include equality in overlap. `packages/san`, `packages/san` expects false so reissue can reuse the identity. |
| M3 · OVERLAP-AIL-4 | `packageReservationOverlap_test_4` | Same file — Substitute a longer-string raw-prefix check for the first containment term. `packages/san`, `packages/san-extra` expects false. |
| M3 · GATE-OMIT-OVERLAP-PROOF | `packageReservationOverlap` in G7 | Same file — Remove only its `ensures`. Require the missing package-qualified proof identity. |
| M3 · GATE-OMIT-OVERLAP-ROW | `packageReservationOverlap_test_4` in G7 | Same file — Drop only that inline row. Require the missing named identity with the census manifest intact. |
| M3 · GATE-OMIT-OVERLAP-BINDING | `TestLawRatchetHoldsAtHEAD` in G8 | `design_docs/semantic-laws.json` — Remove only `packageReservationOverlap` from the existing package-scope laws array. Require the individual Go mirror to be flagged. |

## Acceptance and measured clean-tree baseline

Run the setup once per terminal, then each numbered command from the repo root. G7 creates fresh state every run. Capture the rc and named results. In mixed selectors, require every newly owned name once that milestone ships. The existing names below are the pristine positive controls. In particular, rc 0 with zero selected tests, an omitted manifest identity or a skipped pinned child is insufficient.

~~~sh
mkdir -p .plan-scratch/tmp .plan-scratch/state-tests
export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0-rc.4/ailang"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN" WORLD_TOOL_AILANG_BIN="$AILANG_BIN"
export GOCACHE="$HOME/.cache/ailang-mission-go" TMPDIR="$PWD/.plan-scratch/tmp" GIT_OPTIONAL_LOCKS=0
export AILANG_STATE_DIR="$PWD/.plan-scratch/state-tests" AILANG_CACHE_DIR="$PWD/.plan-scratch/ailang-cache"
~~~

1. **G1 · Reservation and upgrade.**
   ~~~sh
   go test -count=1 -v -run '^(TestCredentialsSchemaMatchesCanonicalDDL|TestCredentialsMintAndRevokeBesideALiveWorldWriter|TestCredentialsUpgradeV1KeepsEveryRowUnboundAndIsIdempotent|TestPackageScopeReservationAtomic|TestPackageReservationUpgrade)$' ./host/store
   ~~~
2. **G2 · Physical leaf, scoped child and policy.**
   ~~~sh
   go test -count=1 -v -run '^(TestPackageScopeVetoes|TestPackageReservationLeaf|TestPackageScopedFileOps|TestProtectedMatcherParity|TestPackageScopedPolicyStateFence)$' ./host/broker
   ~~~
3. **G3 · Authority mint, hydration and retained refusal.**
   ~~~sh
   go test -count=1 -v -run '^(TestPackageWorkerGrantSet|TestPackageScopeIssuanceDisabled|TestMint_GrantsRoundTrip|TestPackageMintTransaction|TestPackageWorkerHydration)$' ./host/authority
   ~~~
4. **G4 · Attended command and public CLI cut.**
   ~~~sh
   go test -count=1 -v -run '^(TestPackageScopeGrammar|TestSessionNewPresetEqualsDeclaredEffects|TestEpisodeStartDefaultGrantsAndAllowedTools|TestEpisodeToolEffectsMatchTheManifest|TestAttendedPackageMintReuse|TestPackageGrantCutCLIFence)$' ./cmd/ailang-worldd
   ~~~
5. **G5 · Reserved vocabulary, registry and broker cut.**
   ~~~sh
   go test -count=1 -v -run '^(TestApprovalGrantScopeDecode|TestIsReservedGrantScopeSpelling|TestPackageScopeBindExactTriple|TestPackageScopeDescriptorStaysInert|TestPackageGrantCutBrokerFence|TestPackageGrantCutDescriptorFence)$' ./host/approval ./host/broker ./host/transitionreg
   ~~~
6. **G6 · A2A namespace, projection and legacy replay controls.**
   ~~~sh
   go test -count=1 -v -run '^(TestEffectReplay|TestReplayCommittedInvocation|TestPackageA2ATaskScope|TestPackageA2AInvocationScope|TestPackageA2ARefusalUsesScopedID|TestA2A_DenialMatrix)$' ./host/coordinator ./host/projection
   ~~~
7. **G7 · Pinned identities and named AILANG rows.**
   ~~~sh
   AILANG_BIN="$HOME/.pinned-ailang/v1.0.0-rc.4/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v1.0.0-rc.4/ailang" AILANG_STATE_DIR="$(mktemp -d "$PWD/.plan-scratch/state-verify.XXXXXX")" ./scripts/verify_ail.sh
   ~~~
8. **G8 · Parsed law drift and independent ratchets.**
   ~~~sh
   go test -count=1 -v -run '^(TestLawRatchetHoldsAtHEAD|TestPackageScopeLawDrift|TestModuleManifestRejectsStrayModule|TestModuleManifestEmptyAllowlistFailsLoudly)$' ./host/lawratchet ./host/broker ./host/verifygate
   ~~~
9. **G9 · Daemon status, descriptor census and socket integration.**
   ~~~sh
   go test -count=1 -v -run '^(TestEpisodeStatusListsPackageGrants|TestSeToolsDescriptorLiveExactEight|TestSeToolsMCPEndToEnd|TestSeToolsA2AEndToEnd|TestCLIAgainstSeToolsDaemon)$' ./host/daemon ./cmd/ailang-worldd
   ~~~
10. **G10 · Publication and plan compatibility controls.**
    ~~~sh
    go test -count=1 -v -run '^(TestSeToolsManifestPublishes|TestSeToolsPlansAdmittedByPlanLaw)$' ./cmd/world-publish ./host/coordinator
    ~~~
11. **G11 · Vet the Go seams.**
    ~~~sh
    go vet ./host/approval ./host/authority ./host/broker ./host/store ./host/daemon ./host/transitionreg ./host/coordinator ./host/projection ./cmd/ailang-worldd
    ~~~
12. **G12 · Compile the repository.**
    ~~~sh
    go build ./...
    ~~~
13. **G13 · ScopedInvocationIDComments.**
    ~~~sh
    python3 - <<'PY'
    from pathlib import Path
    import sys
    marker = "a2a:<episode>:package:<dir>:<task>"
    checks = [
        ("host/daemon/episode_report.go", "coordinator.InvocationID"),
        ("host/store/invocation_intents.go", "coordinator ids"),
    ]
    ok = True
    for path, anchor in checks:
        lines = Path(path).read_text().splitlines()
        hits = [i for i, line in enumerate(lines) if line.startswith("//") and anchor in line]
        scoped = sum(marker in line for i in hits for line in lines[max(0, i-2):i+4]
                     if line.startswith("//"))
        print(f"{path} anchor={len(hits)} at {[i+1 for i in hits]} scoped={scoped}")
        ok &= len(hits) == 1 and scoped == 1
    sys.exit(0 if ok else 1)
    PY
    ~~~

| Gate | Measured at apply parent on rc.4 | Exit condition |
|---|---|---|
| G1 | rc 0, 3 top-level controls, zero skips. | Both reservation tests run from M1. |
| G2 | rc 0, 3 top-level controls, zero skips. | Leaf test from M2. From M6 require policy fence, mode and final-link arms, and actual pinned child invocations in the controls. |
| G3 | rc 0, 3 top-level controls, zero skips. | Mint transaction at M3, hydration at M5 and continued public/other lane refusals. |
| G4 | rc 0, 4 top-level controls, zero skips. | Both attended reuse and CLI cut tests at M4. |
| G5 | rc 0, 3 top-level controls, zero skips. | All three added tests at M6 and old descriptor/direct guards still green. |
| G6 | rc 0, 6 top-level controls, zero skips. | All six exact names run. |
| G7 | rc 0, 39 swept modules, 16 core identities, 42 named kernel rows, 1,086 named se-tools rows across 20 modules, package 9/9, PUB011 3. | At M3 require the added package proof identity and four named rows, giving 1,090 se-tools rows. |
| G8 | rc 0, 4 top-level controls, zero skips. Ratchet 59 policy files, 82 exemptions, zero problems. Drift 38 rows across 5 laws. | At M3 require 42 rows across 6 laws and zero ratchet problems. |
| G9 | **UNINFORMATIVE UNDER SANDBOX.** Diagnostic rc 1, 3 top-level names started, 2 loopback bind panics at `listen tcp6 [::1]:0: bind: operation not permitted`. | Controller runs all 5 names on the unsandboxed disposable rig. |
| G10 | rc 0, 2 top-level controls, zero skips. | Both named controls and all 19 plan-law subtests. |
| G11 | rc 0, no diagnostics. | Zero diagnostics. |
| G12 | rc 0, no diagnostics. | Build completes. |
| G13 | **RED AT BASE.** rc 1, anchor lines 19 and 46, each `anchor=1 scoped=0`. | Both `scoped=1` from M6. |

The full Go CI suite remains a controller merge check on the unsandboxed test rig. The socket-dependent full suite is separate from the numbered pristine readings. No daemon test result in this sandbox certifies behavior. Keep the known flakes outside focused selectors (V12).

### Pinned child fixture reproduction

Run from the root with the setup above. V13 reproduced the existing fixture byte-for-byte, so M6 updates only the generation comment. If that fixture ever changes in an authorized follow-up, require exact generated stdout with the ending newline and rerun the real-child test.

~~~sh
set -eu
pin="$HOME/.pinned-ailang/v1.0.0-rc.4/ailang"
fx="$(mktemp -d "$PWD/.plan-scratch/child.XXXXXX")"
mkdir -p "$fx/home" "$fx/wt/packages/san"
printf 'security_mode = "restricted"\nallowed_caps = ["FS", "IO"]\nfs_sandbox = "%s"\ntimeout_ms = 8000\nfs_deny_write = []\nentry = "main"\n\n[budgets]\nFS = 0\n' "$fx/wt/packages/san" > "$fx/policy.toml"
(cd "$fx/wt/packages/san" && printf '%s\n' '{"op":"write","path":"ok.ail","content":"X\n"}' | env -i HOME="$fx/home" TMPDIR="$fx" PATH=/usr/bin:/bin LANG=C LC_ALL=C "$pin" policy-tool --policy "$fx/policy.toml" > "$fx/write.json")
jq -e '.ok == true' "$fx/write.json"
cat "$fx/write.json"
cmp "$fx/write.json" host/broker/testdata/package_scope_policy_write.json
~~~

## S2c outline · scoped dispatch, replay and rollout

Carry the rest of the [S2a outline](w-package-scoped-grants-s2-sprint-plan.md#s2b-outline--issuance-dispatch-replay-and-rollout) here. The cost model in V11 puts the remaining runtime, archive and package work beyond the S2b cap. The storage and approval/hydration layers can be tested behind the existing fences. Opening the live edges early would permit credentials with no corresponding safe execution path or advertise tools whose calls fall back to the worktree handler. Keep the cut until the following are verified together.

1. **Selector descriptor admission and bound dispatch.** Replace the blanket registry refusal with the single cost-one Write/Edit/Delete selector shape and matching cost-zero access for the three exact trusted IDs. Check the original declared triple before binding to the canonical concrete grant. Preserve direct invocation refusal of reserved forms and refuse concrete scopes in every published descriptor. `TestPackageScopeDescriptorShape` changes the trusted ID, access effect/scope/cost, or declaration in isolation and catches removing each shape check. Replace only the staged bound arm in `TestPackageScopeBindExactTriple` once the bound route works, keeping plain caller-supplied selector and package scope refused (V6).
2. **Handler and ledger.** Wire module-root equality and stored package parent/root identity and census into the per-request preflight. Pass canonical scope through trusted binding only. Choose a per-(episode, scope) private policy/cache key and safe handler, while lead writes keep their existing worktree path. Extend `TestPackageScopedFileOps` through the real broker route, including the final-link Delete arm. Mutate the new daemon lookup to use the ordinary handler or skip module-root equality. Require exact rewritten targets, sibling reads, no refused children (including summary), one spent unit with a durable intent and `PackageScopeDenied` for an admitted filesystem failure, and denial of process/extra-key attempts. Seed and debit by episode/effect/concrete scope. Extend `TestPackageA2ATaskScope` to lead and two cost-one worker mutations, same-task separation, concurrent budget isolation and renewed worker idempotency. Keying the new routing/debit by worktree or credential ID must fail the corresponding new assertions (V5–V7).
3. **Provenance and replay.** For selector plans, persist a content-addressed reference to the archived registry revision/descriptor from the bound snapshot with the invocation. Resolve that archived reference by hash. Verify the descriptor's trusted ID, source hash, interpreter, epoch, exact access and declaration before allowing its selector. Re-run the archived source and require byte equality with the archived plan. From the plan bytes recover the original, unrewritten payload and replay at the recorded logical time. Check the legal concrete tuple, and retrieve the original request object by the effect's request ref. Independently validate the object's type, bytes and hash using the concrete effect/scope/cost/time and the original payload. Record and validate selector, concrete tuple, and historical resolved remainder or typed refusal. An admitted filesystem refusal remains the historical result even after replacing the tree. Replay consults neither current credentials, head registry, policy nor filesystem. Use the existing legacy replay interpretation for archived plan bytes without the selector, including records predating the new descriptor/request validation (V7).
   - `TestPackageScopedReplayArchivedDescriptor` kills accepting a substituted archived descriptor ID or access, and reading the current registry instead of the archived reference. Use a changed live registry as a positive historical replay control.
   - `TestPackageScopedReplayOriginalRequestRef` kills skipping request lookup or comparing the rewritten path, and accepts only object bytes hashed from the original argument. Exercise missing object, wrong semantic ID, different valid request object and altered raw bytes independently.
   - `TestPackageScopedConcurrentBudgetReplay` kills worktree-scoped spend and consulting physical preflight during replay. Preserve a same-scope renewal's spend. Reproduce a recorded outside-root or final-link refusal after the old worktree and credentials are gone.
   - `TestPackageScopedReplayLegacyPlan` uses an actual pre-selector receipt. Making the new proof of descriptor access or original request unconditional must fail that legacy replay.
4. **Enumeration and coherent enablement.** Update `packages/se-tools/transitions.json` and the `se_tools/{write,edit,delete}.ail` sources and inline plan-byte expectations together. Align `worldToolAccess`, host awareness and stdio preapproval, MCP list/call and A2A discovery/call with the same selector-aware `broker.Allows` and trusted bound route. Retain worktree grants for lead presets. Switch the attended CLI and worker resolver together with these surfaces and replay. Keep the explicit preset, published App, allowance, pending launch request and generic mint exclusions. `TestPackageScopedBrokerSurfaces` changes only one access or dispatch path in each mutant and requires matching visible and callable Write/Edit/Delete, typed one-unit sibling refusal and zero process children, including zero-cost collect (V8).
5. **Help and documentation.** S2c owns CLI help, `docs/presets.md` and `docs/QUICKSTART.md`. Describe explicit Write/Delete budgets and TTL, independent worktree reads, distinct private `--out`, existing linked Git episode, module-root compatibility and MCP-only use outside the checkout when native writes cannot be excluded. Include runnable worktree-relative write/edit/delete payloads, and run the usage path verbatim on the disposable rig. Extend `TestSeToolsQuickstartPayloadsVerbatim` to kill an edit/delete example using the package frame for public arguments. Document the attended activation and the credentials schema compatibility in V2.

| S2c census carried from V30 | Mutation to retain |
|---|---|
| `TestEpisodeStartDefaultGrantsAndAllowedTools` and `TestSessionNewPresetEqualsDeclaredEffects` | `cmd/ailang-worldd/session_new.go` — Replace the legacy preset Write scope with the selector or a concrete package. Require the issued literal and unchanged lead visibility. |
| `TestEpisodeToolEffectsMatchTheManifest` | `cmd/ailang-worldd/episode.go` — Revert only Edit access to literal worktree. Require matching ID/effect/scope/cost. |
| `TestSeToolsManifestPublishes` and `TestSeToolsPlansAdmittedByPlanLaw` | `packages/se-tools/transitions.json` — Revert only Delete's declared scope and require disposable publication refusal. In a separate mutant restore literal Write in `write.ail` and require exact plan mismatch. |
| `TestSeToolsDescriptorLiveExactEight`, `TestSeToolsMCPEndToEnd`, `TestSeToolsA2AEndToEnd`, `TestCLIAgainstSeToolsDaemon` | `host/broker/decide.go`, `host/projection/mcp.go`, `host/projection/projection.go` and `cmd/ailang-worldd/episode.go` — Independently drop Delete for one surface or route its call to the legacy handler. Require correct default/full/worker name sets and actual call outcomes. |
| `write.ail/main_test_1`, `edit.ail/main_test_1`, `delete.ail/main_test_1` | In each corresponding file, restore only the emitted literal worktree scope, keeping that test's expected selector bytes. Require that module-qualified row to fail under G7. Recount only for actual new proof or test identities. |

## Risks and boundaries

- Exclude S3 read-only diagnostics, S4 checkpoint/lease, row 293 swarm preset, row 196 delegated minting, AILANG pin bumps and `tools/launchd/*`. D-WORLD-145 default A keeps live activation attended (V12). No milestone restarts a daemon, writes under `~/.ailang/` or `~/.ailang-world/`, changes an installed preset or republishes a package. A disposable registry and a controller test daemon may serve the test run with state under the test worktree. Observe external paths read-only using a SHA-256 digest and line count before and after, with `absent` as a valid result. No sentinel writes outside the worktree.
- Two workers may read each other's worktree source if granted Read. Trusted host writers can race physical review or preflight and child spawning under design §8. Hold the appropriate World lock, bind use to reviewed identities and report cleanup failure without recursive recovery. The physical checks do not extend to independently authorized native writes.
- Under A7, put disposable files in `./.plan-scratch/` and remove it before the controller captures the worktree. Keep any failing mutation artifacts in the disposable run log and restore the positive tree. AILANG pin and the source path are fixed for the sprint (V10, V13).
- Keep known unrelated flaky tests recognizable by exact name (V12). `host/daemon` `TestCommitInvocationReceiptIdentity` (265), `cmd/world-publish` `TestAppsVerbSlowConfirmation` (288), `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (289), and `host/broker` `TestExecProbeForeignListenerOnTheReversePortDoesNotRefuse` (296).

## Controller amendments (iteration 491, after judge round 1 — sonnet PASS 77, 0 blocking)

The controller reproduced each finding below first-party at `42fc5294` before applying it. These amendments bind the executor and override the text above where they differ.

- **B1 · M1 file list (judge finding 1).** `host/store/credentials_test.go:121–122` pins `version != 11 … want 11 (row 224)` inside G1's `TestCredentialsSchemaMatchesCanonicalDDL`, so the v12 bump reds G1 unless M1 also updates it. Add `host/store/credentials_test.go` to M1 (≈2 lines). Before finishing M1, run `grep -rnE 'user_version|credentialsSchemaVersion|CredentialsSchemaVersion' --include='*.go' host cmd` and update every test that pins the literal version, behaviourally (no weakened assertion). The schema bump also reaches `cmd/ailang-worldd/version.go:30` (`CredentialsSchema: store.CredentialsSchemaVersion`) and the attended upgrade review in `cmd/ailang-worldd/service_upgrade.go:257,355,359`. So M1's controller check adds `go test -count=1 -v -run '^(TestOperatorServiceUpgrade|TestOperatorPairedUpgradeRefusals|TestCredentialsNewerThanTenIsRefused|TestCredentialsSchemaMatchesCanonicalDDL)$' ./cmd/ailang-worldd ./host/store` (pinned `AILANG_BIN`), outside the sandbox; baseline at `42fc5294`: rc 0, 4 top-level PASS, 0 SKIP (controller, iteration 491). `TestOperatorPairedUpgradeRefusals` builds its newer-store arm from `store.CredentialsSchemaVersion+1`, so it follows the bump; any arm that hard-codes 11 must be updated.
- **B2 · REVIEW-SPELLING on this rig (judge finding 2).** The rig's volume is case-INSENSITIVE (`touch aB; ls ab` resolves, measured here), and the existing preflight arms `t.Skip` on that probe (`host/broker/package_scope_preflight_test.go:109,196`). So the mutant is equivalent on this rig. Build `TestPackageReservationLeaf/folded-leaf-occupied` over an injected directory-listing seam that does not depend on the volume's case behaviour, so it runs and kills the mutant on both volume kinds. A `t.Skip` in any NEW arm named by this plan counts as a FAIL of its gate, not as a pass: each gate's exit condition also requires `grep -c -- '--- SKIP' <gate log>` = 0 for the newly owned names.
- **B3 · Sizing (judge finding 3).** M3 and M4 each run as TWO executor runs on the cumulative tree, so no run exceeds ~250 changed lines: **M3a** = the `packageReservationOverlap` law, its Go mirror, law binding, drift rows and `verify_ail.sh` counts (G7, G8); **M3b** = the staged transactional mint (`package_mint.go`, `TestPackageMintTransaction`, the request-mint refusal arm). **M4a** = raw-spec parse, episode/`--out` checks and pre-prompt refusals plus `TestPackageGrantCutCLIFence`; **M4b** = review, prompt, lock hold, revalidation and mint wiring plus `TestAttendedPackageMintReuse`. The JSON keeps six checkpoints; each a/b pair is committed as its own commit. If any run still exceeds 250 lines, stop at a green boundary and move the rest to S2c with its switch closed.
- **B4 · Mutation rows (judge finding 4).** (a) **DELETE-FINAL-LINK** targets `walkPackageScopeTarget` in `host/broker/package_scope_preflight.go:94` (where the symlink veto lives), not `package_scope_tool.go`; add `host/broker/package_scope_preflight.go` to M6's files only if the arm needs a change there (it should not: M6 adds a TEST). There is no `TestPackageScopedFileOps/delete-final-symlink` subtest today (its subtests are frame, root, outside-and-empty, cached-then-changed, wire-keys, wrong-operation, rebase, child-reply; the existing final-link arm is `package_scope_preflight_test.go:87`). M6 ADDS `delete-final-symlink` as a new subtest of `TestPackageScopedFileOps` (link to an in-scope regular file, plus a regular-file Delete control; zero child spawns for the link; both link and target survive). (b) **RESERVED-FOLD**'s example must be non-ASCII to kill an ASCII-only fold: use the Kelvin sign U+212A for the `k` (`pacKage:packages/san`) alongside the ASCII case.
- **B5 · S2c completeness (judge finding 5).** Design finding 6 (`first-write-with-missing-suffix`) is S2c item 2's work: `TestPackageScopedFileOps/first-write-with-missing-suffix` kills restoring the final-entry-only check for Write. S2c's V11 estimate (≈1,230 lines, replay and enumeration each above 250) means S2c gets its own plan with more than six runs or a re-cut; it is not executed from this outline.
- **B6 · G13 anchor uniqueness (judge finding 6).** The corrected comments must keep exactly one line containing the anchor (`coordinator.InvocationID` in `episode_report.go`, `coordinator ids` in `invocation_intents.go`); G13's `len(hits) == 1` is deliberate.
- **B7 · Schema blast radius (judge finding 7).** Landing credentials schema v12 is one-way for the installed daemon: an older binary refuses a newer store, and serve upgrades on start. Nothing in S2b restarts the live daemon, so the live store stays v11 until Mark's next attended upgrade. S2c's QUICKSTART/activation text must say that after that upgrade a rollback needs a v12-aware binary. The controller reports this in the iteration digest so the next attended upgrade is a known step.
- **B8 · Carried test gaps (iteration 492 judge, PASS 84/100, findings 1–5, all non-blocking).** M1–M3b landed in iteration 492. In the judge's own mutations, the six listed below survived and the shipped code is unguarded by tests. The staged code has no production caller, so the gaps are not live. They must be closed in the FIRST run of the next S2b fire, before M4a, as test-only arms (≤120 lines, no production change unless an arm finds a real defect):
  1. `TestPackageMintTransaction/commit-error-durable-credential`: a commit error whose readback finds the credential durable keeps the leaf. Kills dropping `!found`, at `host/authority/package_mint.go:74`. (The controller reproduced this mutant surviving with `(found || !found)`.)
  2. `.../commit-error-census-changed`: a census that differs after the error keeps the leaf. Kills dropping `slices.Equal(census, after)`.
  3. `.../delivery-failure`: a failing `deliver` revokes the credential, emits no token and keeps the reservation. Kills a no-op `RevokeSession` at `package_mint.go:79-82`.
  4. `.../review-changed`: a reviewed fact changed before the lock gives a refusal and no leaf, credential or reservation. Kills neutering `review != approved.review` at `package_mint.go:50`.
  5. `TestPackageReservationLeaf/module-root-differs` and `/ancestor-symlink`: these kill replacing the module-root check at `host/broker/package_reservation.go:27` with `false`, and `os.Stat` replacing the no-follow ancestor check at `:48`.

  Judge finding 6 (the ancestor folded-spelling walk runs to `/`, which fails closed) and finding 7 (a residual empty-directory TOCTOU in cleanup, which is non-recursive) go to S2c's review as design questions. They are not test gaps.

- **B9 · Carried to S2c (iteration 493 judge, PASS 88/100, all non-blocking).** S2b finished in iteration 493 (PR #881). The judge's surviving mutants below are in staged code with no production caller, so they are S2c's FIRST test-only run, before any dispatch wiring (≤150 lines, no production change unless an arm finds a real defect):
  1. `TestAttendedPackageMintReuse` arms for the CLI-layer rechecks inside the staged `openWriter`/`deliver` closures in `cmd/ailang-worldd/session_new_package.go`: census changed after the prompt (kills `!slices.Equal(census, latest)` → `false`; the controller reproduced this one surviving), worktree replaced by a same-name directory (`os.SameFile`), episode no longer a Git worktree (`isGitWorktree`, at the top of the function and in `openWriter`), and `--out` directory made group/world-readable after prepare (the privacy recheck in `deliver`).
  2. `preparePackageSessionNew`'s `preset != ""` and `scope == ""` branches each need a named arm.
  3. `writeTokenFile`'s `O_EXCL` (defence in depth behind the `Lstat` refusal) needs an arm that bypasses the `Lstat`.
  4. Pre-existing, not shipped by S2b: `host/transitionreg/codec.go` `DecodeRevision`'s canonical re-encode check (`!bytes.Equal(canonical, reencoded)`) survives the whole package.
  5. `TestPackageMintTransaction/review-changed` proves the outcome, not the refusing layer (`Create()`'s parent-identity check refuses first); `delete-final-symlink` does not pin the `final && !IsRegular` clause.
  6. S2c's review must also decide how no future production caller can reach the exported staged adapter `authority.MintStagedPackageWorker` (a caller-census test or an `internal/` move), and whether CI adds a `deadcode` linter that would flag `runStagedPackageSessionNew`.

  7. CI never sets `WORLD_TOOL_AILANG_BIN`, so `TestPackageScopedPolicyStateFence` (now gated by `toolBinary`, `d37bc831`) runs only on the rig, like the AC4 confinement matrix. S2c decides whether CI installs the tool-role child so that both run there.

  Fixed before landing, not carried: judge finding 3 (six CLI arms failed under macOS's default `/var/folders` TMPDIR), `5bcc2545`.

## Design findings for the controller

1. **Reservation transaction location confirmed.** Design V29's world-store placement conflicts with §3.4's one-commit requirement. The credentials database is already a separate file with its own writer. `host/store/credentials.go:518–555` begins and commits the credential there, the session insert is at :578–589, and authority returns the token after that call (V2, V3). The reservation is feasible in that same transaction as a schema v12 table. It lives alongside credentials with its own episode lifetime. Keep the r2 interrupted-create recovery and fail-closed cleanup. The v12 bump uses the existing attended binary/serve workflow because historical binaries refuse a newer version (V2). No world-store reservation or two-phase persistence.
2. **Final symlink wording resolved by §3.3a.** §5's final-link unlink example conflicts with the physical veto (V2). Scope enforcement refuses every symlink component, including the final Delete link. S2b pins the refusal at the scoped adapter, and S2c repeats it through dispatch without weakening the earlier check (V6).
3. **Episode status closed by A3.** S2a's malformed row keeps the typed per-row reason, and G9 preserves its controller regression. No new status implementation or tests (V4).
4. **Replay requires an archived descriptor reference and request verification.** The current `recordV2` includes SkillID, source, interpreter, plan and effects. The replay manifest is reconstructed from recorded plan declarations and broker replay checks the tuple and result. The request-reference scan returns zero hits (V7). Capture the archived selector descriptor identity/access and hashed original request in the selector receipt path in S2c. Retain the legacy byte interpretation for selector-free plan bytes, including historical records without an archived descriptor reference.
5. **The two episode locks have different domains.** The terminal lock is a file lock addressed through the credentials store. Coordinator dispatch uses an in-process episode channel (V5). The terminal lock plus credentials writer serializes reservation contenders, and the coordinator channel serializes broker workers and lead calls. Hold and revalidate the physical review at mint and again at each bound mutation. This defines the two serialization domains for the design's episode-lock premise. S2c must not claim exclusion of cross-domain concurrent host changes based on either lock alone. Also, the stock `session new` inputs and daemon health response do not carry the resolved per-episode module root (V5). Use the trusted value when available, record unresolved otherwise, and make the daemon binding check mandatory.

6. **Missing suffixes need a dispatch witness.** The landed preflight allows a missing final entry and returns `packageUnverifiedPath` for a missing intermediate entry (V6). Design §§3.3a and 3.4 describe walking existing components and authorizing descendants beneath a new leaf. The S2a outline also calls for valid proposed write suffixes. Before S2c enables mint, check a scoped write to `packages/san/src/x.ail` with an absent `src` under a just-reserved leaf. Keep the nested manifest, reservation, protected path, exact spelling and symlink vetoes over the full candidate. `TestPackageScopedFileOps/first-write-with-missing-suffix` must kill restoring the final-entry-only check for Write.

## Verification Log

All observations use the apply-parent checkout and disposable scratch. Commands are grouped by evidence ID. Counts record matched test names and literal diagnostics, with same-command positive anchors for absence observations.

| ID | Observed output |
|---|---|
| V1 | Initial `git rev-parse HEAD origin/dev` printed `b70b6ec170dac3758cddfe2f990aeef24e6ac7ad` twice, and initial status was exactly `## HEAD (no branch)` (zero other lines). A later ref check printed the same HEAD and `712d1dcf3c3127148822d2b921d4f0b5506aa843` for `origin/dev`. Planning stayed at the requested parent. Merge subjects include #843 (S1) and #844 (S2a). Pin commit `2b03bfd6` names #848. The requested nine `--stat` summaries and numstats gave the V11 line costs. |
| V2 | `credentials.go:54` version 11, :87 table census, :385–407 known-version open and rejection of newer store, :449 v11 migration, :468 fresh init, :518 mint, :531 `c.db.BeginTx`, :542 credential insert call, :555 commit, :579/:583 session INSERT variants, :645 session row deletion. :181–190 defines credentials beside the world store. `daemon/credentials.go:27–34` refuses the same database, :53–66 says only serve upgrades and calls `UpgradeCredentials`. Design :116 says world store, :257 episode lifetime, :352 interrupted create, :355–356 same credentials commit. :306 refuses all symlink components and :435 mentions final-link unlink. |
| V3 | `session.go:498,506,517,538` selects `parseGrants`, reserved-scope refusal, one-spec parser and exact validation. `session_new.go:172,282,427,496,517,549,556,559,561,563,575,595,703,730,738` shows generic mint, linked reuse (linked predicate below), lock, read answer, writer, allowance/request/resume/start/generic branches, token file and revocation, then raw grant parse and replacement. `authority/mint.go:129,147,192,194,203,228` shows both reserved mint guards and returns/output after store writes. `allowance.go:50` has the grant refusal. `preset.go:429,434` calls the same staging parser path. `appmanifest/manifest.go:107,228` requires `worktree`. |
| V4 | `daemon/middleware.go:56` calls `ResolveContext`. `resolver.go:141,153,155` reads, decodes and refuses reserved grants, and :157–164 stages ordinary binding. `readonly.go:25,32,37` opens read-only per lookup. `episode_context.go:112,195` has typed `MalformedSessionGrants` and per-row decode. `episode_context_test.go:207,231` tests the listing and the reason. G9 diagnostic only. |
| V5 | `operator_episode_lock.go:18,31,41` takes the terminal file lock via the credentials episode path. `coordinator.go:336` calls `lockEpisode`, `effectful.go:99` builds `make(chan struct{}, 1)`, and :119 keys spend by effect and scope. `workspace_layout.go:85,290` provides sandbox root and lock coverage. `workspace.go:824,887` keys cache/policy by episode, with the sandbox in the cache hit check. `daemon.go:316,317,797,801` reads the serve-time layout. The complete HealthResponse scan had 0 module-root hits and 8 control lines containing DBPath, CredentialsDB or ExecProfiles. The session flag scan had 0 module-root hits and 3 controls (`credentials-db`, `workspace-root`, `out`). |
| V6 | `confined.go:58,126,131,145` validates selector shape, checks the declaration and sends the original request, with a staged resolution helper. `broker.go:187,223` has the live guard and ordinary effect-based handler selection. `transitionreg.go:330` has the blanket reserve guard. `bind.go:74` receives the trusted ID. `codec.go:312,379,382` validates on encode and on decode/re-encode. `package_scope_preflight.go:96–115,148,157` shows the walk (missing allowed at final only), symlink veto, identities and spelling. `package_scope_preflight_test.go:87` already exercises a generic final link. `package_scope_bind_test.go:14,135` and `transitionreg_test.go:106` are live fence controls. |
| V7 | `coordinator/plan.go:40–51,127–132` stores SkillID/source/interpreter/epoch, plan and effects. Scan of that struct matched those fields and zero descriptor/registry fields. `effectful.go:439,453,458,481,484` gets/re-runs the plan, seeds recorded grants and binds a Declared-only manifest. Within broker replay, `broker.go:434,453,459,469` are object reads and tuple comparison, with zero `RequestRef` hits. Outside replay `broker.go:197–198,405,409` constructs the request before dispatch. `coordinator.go:144,153,164,323` has scoped key, grant classification, task grammar and key use. `projection.go:396` uses that ID for refusal logging. |
| V8 | Manifest IDs at `transitions.json:81,136,196`, literal access/declarations :124/:130, :184/:190, :234/:240. `episode.go:142,149,626` access table, Delete and allowedTools. `hosts_awareness.go:11,250` and `mcp_stdio.go:416` include Delete. Six V30 controls located at `episode_test.go:377,435`, `session_new_test.go:263`, `setools_manifest_test.go:25`, `setools_package_test.go:258`, `setools_descriptor_test.go:16`. E2E and docs test hits at `setools_e2e_test.go:412,626,708` and `cliwalk_e2e_test.go:213`. First inline plan cases at `write.ail:207`, `edit.ail:213`, `delete.ail:209` each include literal `scope":"worktree","cost":1`. |
| V9 | `grant_scope.go:26–27,39` has `EqualFold(TrimSpace(namespace), "package")` and exact prefix validation. `cmd/ailang-worldd/package_scope_test.go:36–38` has ASCII case and space variants. `package_scope_tool.go:72,80` checks both policy and cache then writes mode 0600. `handlers_ailang_run.go:484,490` provides the atomic 0600 writer. `episode_report.go:11,19,320–322` and `store/invocation_intents.go:46,50` use the legacy ID example and confirm the record-level episode check. G13 observes both stale comments. |
| V10 | `verify_ail.sh:208,346–348,852,879–880,923` contains module, required proof identities, named row inventory and exact total. `semantic-laws.json:5,57,132–133` binds the package source/Go drift test, ratchets the pure Go file and exempts the two S2a ID helpers. Drift `package_scope_law_drift_test.go:22,25,44` picks and replays source rows. `pins/ailang-releases.json:28,35` records rc.4 and gate-primary. |
| V11 | **Measured comparators.** S2a changed lines by commit are 223, 247, 249, 156, 255, 33, 94, 236, 35 (1,528 total including fixes). The previous credentials schema increment `7281c090` touched 35 lines of credentials.go, 62 of DDL, 82 of tests (179 total on those paths). Current preflight is 168 code and 252 test lines. Scoped tool and its test are 85 and 162. The bound selector test is 169. A2A namespace harness is 179 lines. The effectful coordinator including replay is 555. `go version` printed `go1.26.6 darwin/arm64`. Its `os/root.go:149,188,200,209` has the expected Mkdir/Remove/Stat/Lstat entry points. **Estimates by file in table order** (changed lines, code and tests included): M1 34/14/77/105, M2 104/122/10, M3 30/58/108/8/14/19/2/4, M4 33/72/133, M5 41/28/98, M6 30/6/91/43/33/4/4. **Remaining estimates**: descriptor and invocation binding 190, daemon scoped handler integration 250, ledger and refusal provenance 210, archival replay 280, enumeration and coherent rollout/docs 300, total 1,230. The 210–280 slices use the existing 236/255-line A2A and child milestones as comparators, including test costs. Keeping S2c separate leaves 175 lines of S2b contingency, far below even the descriptor-plus-dispatch estimate. |
| V12 | `world-mission.md:1118` D-WORLD-145 open/default A/attended. :6439/:6462/:6463/:6470 list the four named flakes in Risks. `CLAUDE.md:21–22` names verify and full Go build/test. `setools_e2e_test.go:65,156,798` and `cliwalk_e2e_test.go:51,89,137` read the pins and bind loopback. G9 matched those paths with rc/counters above. |
| V13 | Pinned prompt rc 0, heading `AILANG v0.16.21 - AI Teaching Prompt (with IFC Labels + Output Discipline)`. `--version-active` rc 0 returned `v0.16.21`. The pinned child recipe above returned `true`, then `{\n  "ok": true\n}\n` from the child. `cmp` rc 0 against the committed fixture. |
| V15 | The eight S2a amendments are present in order at plan lines 260–267. A1 sizes sub-runs, A2 adds package-specific and final merge checks, A3 the typed malformed-row regression, A4 the real parity test, A5–A6 the two worker rows and narrowed binding mutant, A7 scratch cleanup and A8 the scoped invocation key. |
| V14 | Ran G1–G13 as shown above against unmodified tracked files. G2 printed 67 nested PASS markers, zero skips. G8 printed 38 rows across 5 laws and `59 policy files, 82 exemptions, 0 problems`. G10 printed 19 plan-law arms. G9 emitted three named starts and two loopback panics, **UNINFORMATIVE UNDER SANDBOX**. G13 printed the positive anchors and zero scoped comment markers at both locations. Other readings are in the baseline table. |

Exact observation commands (G1–G13 and the child recipe are listed above). The initial V1 readings predate the creation of scratch.

~~~sh
# V1
git rev-parse HEAD origin/dev
git status --porcelain=v1 -b --untracked-files=all
git log --oneline --first-parent -20
git show --stat 115b25d9 e058baad 74297947 ea448cd9 8e228e23 6c167d01 634bc628 24859022 6077d41d

# V2
rg -n 'credentialsSchemaVersion =|func credentialsTables|version < 11|func initCredentialsSchema|func .*mintSession\(|tx.Commit\(|INSERT INTO session_credentials|DELETE FROM session_credentials|SameDatabase|func resolveSession\(' host/store/credentials.go
nl -ba host/store/credentials.go | sed -n '176,191p;385,407p;518,559p;575,590p'
rg -n 'SameDatabase|func ensureCredentialsStore|Only|UpgradeCredentials\(' host/daemon/credentials.go
rg -n 'reservation record in the world store|together in the credentials transaction|Retain the reserved root|crash between create|any symlink component|unlink of a final link' design_docs/planned/w-package-scoped-grants.md

# V3
rg -n 'case isGitWorktree|terminalEpisodeLock|r\.consume|r\.fromAllowance|readTermLine\(term\)|openCredentialsForSession|sessionMint =|sessionMint\(|func sessionNewGrants|parseGrants\(specs\)|grants\[i\] = e|func writeTokenFile' cmd/ailang-worldd/session_new.go
nl -ba cmd/ailang-worldd/session_new.go | sed -n '565,619p'
rg -n 'func isGitWorktree|func IsLinked\(' cmd/ailang-worldd/doctor.go host/worktree/*.go
rg -n 'func parseGrants|func parseGrant\(|IsReservedGrantScope\(c.Scope\)|OpenCredentials\(' cmd/ailang-worldd/session.go
rg -n 'func MintBound|func mintRecorded|if hasReservedGrantScope|MintSessionWithStart|MintSessionWithResume|io.WriteString|IsReservedGrantScope\(grant.Scope\)' host/authority/{mint,allowance}.go
rg -n 'sessionNewGrants\(|func scopeOk|if !scopeOk' cmd/ailang-worldd/preset.go host/appmanifest/manifest.go

# V4
rg -n 'ResolveContext|unmarshalGrants|hasReservedGrantScope|ResolveSession\(|OpenCredentialsReadOnly' host/authority/{resolver,readonly}.go host/daemon/middleware.go
nl -ba host/authority/resolver.go | sed -n '141,164p'
rg -n 'if .*GrantsJSON|MalformedSessionGrants|func TestEpisodeStatusListsPackageGrants' host/daemon/episode_context{,_test}.go

# V5
rg -n 'func terminalEpisodeLock|operatorEpisodeLockPath\(canonical|openRunnerLock\(path' cmd/ailang-worldd/operator_episode_lock.go
rg -n 'func .*lockEpisode|episodeLocks.LoadOrStore|lockEpisode\(ctx|spent := spend\[store.EffectKey' host/coordinator/{effectful,coordinator}.go
rg -n 'func .*sandboxRoot|func .*checkLockCoverage|cached.root == sandbox|policyPath :=' host/daemon/workspace{,_layout}.go
rg -n 'WorkspaceModuleRoot|workspace\.moduleRoot' host/daemon/daemon.go
sed -n '/^type HealthResponse struct {/,/^}/p' host/daemon/daemon.go | rg -n 'ModuleRoot|DBPath|CredentialsDB|ExecProfiles'
sed -n '629,649p' cmd/ailang-worldd/session_new.go | rg -n 'module-root|workspace-root|credentials-db|--out|outPath'

# V6
rg -n 'func .*Request\(|checkDeclared\(req\)|return b.s.invoke|func .*resolveFileSelector|func validateFileSelector|IsReservedGrantScope\(req.Scope\)|handler, ok := s.registry|func .*scopedHandler|func .*OpenBinder' host/broker/{confined,broker,package_scope_tool,binder}.go
rg -n 'IsReservedGrantScope\(e.Scope\)|TransitionID: d.ID|\.Validate\(|reencoded, err := EncodeRevision' host/transitionreg/{transitionreg,bind,codec}.go
rg -n 'next := filepath|ModeSymlink|func packageDirectoryIdentity|func packageExactEntry|final-link|func TestPackageScopeBindExactTriple|func TestPackageScopeDescriptorStaysInert' host/broker/package_scope{_preflight,_preflight_test,_bind_test}.go host/transitionreg/transitionreg_test.go
nl -ba host/broker/package_scope_preflight.go | sed -n '94,124p'
nl -ba host/broker/package_scope_bind_test.go | sed -n '135,169p'

# V7
nl -ba host/coordinator/plan.go | sed -n '40,51p;127,132p' | rg 'Registry|Descriptor|SkillID|TransitionFn|Interpreter|SemanticsEpoch|Plan|Effects'
nl -ba host/broker/broker.go | sed -n '424,492p' | rg 'RequestRef|ResultRef|rec.Effect|GetObject|record does not match'
rg -n 'recordedPlan|planRequirements\(|ReplayGrant\(|manifest := broker.Manifest' host/coordinator/effectful.go
rg -n 'requestObject\(|requestRef :=|func requestBytes' host/broker/broker.go
rg -n 'ScopedInvocationID|InvocationScope\(|case SurfaceA2A|\^\[a-z0-9\]|func validTaskID' host/coordinator/coordinator.go host/daemon/workspace.go host/projection/projection.go

# V8
rg -n '"id": "ailang-(write|edit|delete)"|"scope": "worktree"' packages/se-tools/transitions.json | awk 'NR<=20'
rg -n 'worldToolAccess|ailang-delete|func allowedTools' cmd/ailang-worldd/{episode,hosts_awareness,mcp_stdio}.go
rg -n '^func Test(EpisodeStartDefaultGrantsAndAllowedTools|EpisodeToolEffectsMatchTheManifest|SessionNewPresetEqualsDeclaredEffects|SeToolsManifestPublishes|SeToolsPlansAdmittedByPlanLaw|SeToolsDescriptorLiveExactEight|SeToolsMCPEndToEnd|SeToolsA2AEndToEnd|CLIAgainstSeToolsDaemon|SeToolsQuickstartPayloadsVerbatim)\(' cmd/{ailang-worldd,world-publish} host/{daemon,coordinator}
awk '/^export func main\(/{print FILENAME ":" FNR ":" $0; getline; getline; getline; print FILENAME ":" FNR ":" $0}' packages/se-tools/se_tools/{write,edit,delete}.ail

# V9
rg -n 'return scope ==|EqualFold|CutPrefix\(scope|prefix-case|prefix-leading-space|prefix-trailing-space' host/approval/grant_scope{,_test}.go cmd/ailang-worldd/package_scope_test.go
rg -n 'CheckPolicyOutsideRoot\(|0o600|func writeFileAtomic|^func TestPackageScopedFileOps' host/broker/{package_scope_tool,package_scope_tool_test,handlers_ailang_run}.go
rg -n '"<surface>:<episode>:<task>"|^func .*InvocationIntents|^func .*ScopedInvocationID' host/daemon/episode_report.go host/store/invocation_intents.go host/coordinator/coordinator.go
nl -ba host/daemon/episode_report.go | sed -n '310,327p'

# V10
rg -n 'package_scope\.ail|^SE_TEST_MODULES|packageSourceContains=|^EXACT_SE_TESTS=' scripts/verify_ail.sh
rg -n 'package-scope|package_scope\.ail|package_scope_laws\.go|ScopedInvocationID|Call.InvocationScope' design_docs/semantic-laws.json
rg -n '^(export func package|func Package)|sketchtest\.(Pick|Replay)|}, 38\)' packages/se-tools/se_tools/package_scope.ail host/broker/package_scope_{laws,law_drift_test}.go
rg -n 'release.*v1.0.0-rc.4|gate-primary.*2026-12-07' pins/ailang-releases.json

# V11
git show --numstat --format=%h 115b25d9 e058baad 74297947 ea448cd9 8e228e23 6c167d01 634bc628 24859022 6077d41d | awk 'NF==1 {if(c)print c,a,d,a+d; c=$1;a=d=0} NF==3 {a+=$1;d+=$2} END{print c,a,d,a+d}'
git show --numstat --format=%h 7281c090 -- host/store/credentials.go host/store/operator_schema.sql host/store/operator_schema_test.go
wc -l host/broker/package_scope_{preflight,preflight_test,tool,tool_test,bind_test}.go host/coordinator/{package_scope_a2a_test,effectful}.go
go version
rg -n '^(func \(r \*Root\) (Mkdir|Lstat|Remove|Stat)\()' "$(go env GOROOT)/src/os/root.go"

# V12
rg -n '^\| D-WORLD-145 \| OPEN' design_docs/world-mission.md | sed -E 's/^(.*D-WORLD-145 \| OPEN \|).*Default if unanswered: A.*(activation on the live daemon stays attended).*/\1 Default if unanswered: A; \2/'
rg -n '^265\.|^288\.|^289\.|^296\.' design_docs/world-mission.md | cut -c1-350
rg -n 'verify_ail.sh|go build \./\.\.\.|go test \./\.\.\.' CLAUDE.md
rg -n 'AILANG_BIN|httptest.NewServer' host/daemon/setools_e2e_test.go cmd/ailang-worldd/{cliwalk_e2e_test,episode_test}.go | head -15

# V13
AILANG_STATE_DIR="$PWD/.plan-scratch/state-tests" "$AILANG_BIN" prompt > .plan-scratch/teaching-prompt.txt
head -4 .plan-scratch/teaching-prompt.txt
AILANG_STATE_DIR="$PWD/.plan-scratch/state-tests" "$AILANG_BIN" prompt --version-active

# V15
rg -n '^- \*\*A[1-8] ' design_docs/planned/w-package-scoped-grants-s2-sprint-plan.md | cut -c1-160

# V14 (record command rc before running these log queries)
rg -c '^--- PASS:' .plan-scratch/G{1,2,3,4,5,6,8,9,10}.log
rg -c '^\s+--- PASS:' .plan-scratch/G2.log
rg -c '^=== RUN   TestSeToolsPlansAdmittedByPlanLaw/' .plan-scratch/G10.log
rg -n '^=== RUN +[^/]+$|^--- FAIL|^panic:' .plan-scratch/G9.log
rg -n 'ratchet:|replayed .* laws' .plan-scratch/G8.log
~~~
