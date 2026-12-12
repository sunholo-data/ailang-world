# World mission dashboard — iteration 521 (2026-12-12)

- **This fire:** row 269 Phase 2 split (`D-WORLD-141 = C`, your 2026-12-08 ruling). **The Phase 2a design has landed** (PR #978, merge `f466a9c6`): `design_docs/planned/w-ui-profile-propose-and-presets.md`.
  - It keeps the parts no reviewer objected to: browser profile proposals with their own passkey, and presets with their own passkey. Starting an episode still uses the existing V4 start card and its passkey.
  - Activation is cut out. Until the Phase 2b design lands, a proposal becomes active only through the attended terminal steps (`profile activate --dry-run`, `profile activate`, then `service stop` + `service start`).
  - A preset can name a profile only when the daemon reports that exact digest loaded. The Repos "loaded" badge checks the project name only, so it isn't enough on its own.
  - "Start episode" pre-fills the `/surface` bar and never submits. It never uses the composer's standing-allowance launch route.
  - The old combined doc is marked superseded.
- **How it got there:** GLM and Kimi were out (Ollama Cloud weekly limit) and codex was over ration, so Opus designed it. The quorum ran with only gemini both rounds. Round 1 caught the #854 allowance ceremony and a wrong schema version (it's 13). Round 2 caught the Repos→V4 handoff; its concrete fix was applied verbatim.
- **Judge (sonnet):** PASS 87, 0 blocking, 11 of 11 re-run checks match. One note goes to the S3/S5 plans: the prefill and the proposal-row receipt need their own gates.
- **New hygiene row 303:** the browser allowance grant (#854) signs a mint-shaped message and never advances the passkey counter, while every other passkey path does. This was already there before this fire; it isn't a demonstrated exploit.
- **CI:** PR #978 4/4 at attempt 1. Dev `f466a9c6` 4/4 at attempt 1 → LANDED.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?** A (recommended) the connector config names the store · B forward the daemon's storage variables · C local-only · default: S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant). Also row 291 D2, credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work:**
  1. Row 273 S2h after D-WORLD-148.
  2. Row 269 Phase 2a S1 plan (terminal-only exact-byte Go preview), then the Phase 2b activation design (try a live load first).
  3. Row 300 (measure first); hygiene rows 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** designer `claude:claude-opus-5-5` (33,255 + 19,281 out); judge Agent `sonnet` (65,000 tok); $0.12 metered (quorum). Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
