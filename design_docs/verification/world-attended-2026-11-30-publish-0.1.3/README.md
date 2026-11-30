# Attended publish: `world/core@0.1.3` (2026-11-30)

Mark authorized it ("yes you can publish", attended 2026-11-30, row 275 S2's D4 candidate) and typed
the confirmation phrase himself, three times, at the controlling terminal of a herdr tab: approve,
dry-run and live. The operator lined the steps up with `tools/attended/self_mod_publish.sh`
(preflight → approve → dry-run → live), following `docs/SELF_MOD_PUBLISH.md`. The store was a fresh
`~/.ailang/world/world-0.1.3.db` (D-WORLD-45 = A). The home service's `world.db` was not touched.

| item | value |
|---|---|
| approval ref (one-shot, spent; the only `approval_claims` row) | `sha256:5addaaf08359de4a3902da30b583a9dd28baddc4eaea1e736c28a30fc14e1ef7` |
| publish outcome record | `sha256:dffd1876631f6474db1c3c214e03b53f3789d21120a090e2dac3defa7e8c530f` |
| outcome | `PUBLISHED` (exit 0); registry `published_at` 2026-11-30T10:04:26Z |
| `reconcile` afterwards | 0 indeterminate `Registry.Publish` receipts |

**Stage A before the publish** (pinned AILANG v0.64.1, every role on it since #743/#744):
- `world-publish packet` recomputed the ready packet from disk, EQUAL to the committed golden in
  every field;
- the preflight checked the store parent, the credential (mode 0600, outside the tree, contents
  never read), the pinned compiler against the golden, `AILANG_REGISTRY_API_KEY` unset, 0
  indeterminate receipts, and that the controlling terminal opens;
- the dry-run passed every fence and made no request.

**Independent check after the publish.** `metadata_world_core_0.1.3.served.json` holds the served
bytes exactly as fetched from
`https://storage.googleapis.com/ailang-registry/packages/world/core/0.1.3/metadata.json` (sha256
`7b65783f0df256b53744a13180000fb8828da6d729a5c4e2192bfa14c7db3816`).
- **Digests:** `content_hash` (`47164148…a38d8`), `interface_hash` (`d16cc882…4083`),
  `interface_hash_v2` (`ifacev2:b25fe031…e8d8`), `tarball_hash` (`2fa07084…b11d`) and
  `tarball_size_bytes` (11401) all equal the golden `scripts/world_package_ready_packet.golden.json`.
- **Tarball:** `package.tar.gz` downloaded from the bucket is 11,401 bytes with sha256
  `2fa070843bebb57f3d9ebad22aec62953451f2981bc1fb2ad405c2bb4683b11d`.
- **Validation:** the registry validator (AILANG v0.64.1, `f43d12e`) reported `contracts_verified`
  16/16, 0 skipped.
- **CLI:** `ailang pkg versions world/core` lists 4 versions.
- **Control:** 0.1.2 metadata still answers 200.

**The served metadata is valid JSON this time**, so it is banked with a `.json` suffix. The 0.1.2
document was not (sunholo-data/ailang#2373: raw newlines in `validation.ailang_version`, an invalid
`\,` escape); this one escapes both, so strict decoders such as World's
`host/broker/registry_reconcile.go` can read it.

What 0.1.3 changes: `applyRevision` in `world/transitions.ail` gained two record-valued `tests`
rows, which `TestPlanCommitFollowsApplyRevision` replays through `host/.../plan.go`'s `planCommit`
(row 275 S2, D4). Nothing exported changed, so `interfaceHash` and `interfaceHashV2` equal 0.1.2's.
