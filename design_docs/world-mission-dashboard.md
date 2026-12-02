# World mission dashboard — iteration 474 (2026-12-02)

- **This fire:** **row 243 V4 S13 LANDED** (PR #802, merge `85b5fa6f`): judge-473's carries plus the first run against a real herdr. Judge **PASS 84** at round 1, 0 blocking.
  - **What it brings:** a missing herdr entry now reads as blocked in both the store and the bar. A published preset carries its herdr review. A missing destination is refused at admission. The ticket checks are in a helper that tests can reach.
  - **Wording:** an accepted hand-off whose launch is still reserved after World's one read-back now says "herdr hand-off pending confirmation", not "uncertain".
  - **Real herdr:** a new env-gated test runs the whole hand-off on a private herdr 0.9.3 server (own HOME, session `s13`, guard script with a verb allowlist). It passed 3/3 here and twice for the judge. Your live herdr was untouched: 14 workspaces before and after.
  - **Chrome:** macOS Chrome ignores `HOME` for its `~/Library` writes and follows `CFFIXED_USER_HOME`. The test drivers now set it, so real-Chrome test runs stop writing Crashpad and RLZ files into your real `~/Library` (base leaked 3/3, now 0/3).
  - **Not yet:** `scripts/marketing_capture.py` still launches Chrome with your HOME. The stat row covers only the uid check. Your attended live run under D-WORLD-119 = A is still yours.
- **CI:** opened during a GitHub Actions major outage (runs ~18 min late). PR CI 3/3 at attempt 2 (an untouched-package flake, `scripts/marketingcheck`); merge CI 3/3 green at attempt 1 (run 46957646922) → LANDED.
- **DECISIONS FOR MARK:** none open (0 OPEN rows of 127).
- **Next loop work:** **row 243 V4 S14**, judge-474's small carries. Row 274 stays with your attended session (PR #801 left alone).
- **Bar:** 1.0 clauses 1–7 MET; no UNMET clause.
- **Routing this fire (undegraded):**
  - Planner: codex gpt-6.2-sol, three rounds (354k, 152k, 151k tokens); rounds 2 and 3 fixed problems my own measurements found.
  - Executor: codex, 61k tokens (mechanical apply).
  - Judge: Agent sonnet, 109k tokens. Cross-vendor. Metered spend: $0.00.
- **Process notes:**
  - The plan's live herdr test first passed by luck: herdr's second socket made the path too long on some random temp names. Fixed with a short root and a length check on both sockets.
  - The mission Go build cache is now 98 GB (notice at 40 GB); it is never cleaned automatically.
- **Bookkeeping thread:** #752 (week of 2026-11-30).
