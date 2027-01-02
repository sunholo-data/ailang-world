# AILANG World Surface — Continuous UX Rubric (`world-ui-polish`)

This document anchors the daily `world-ui-polish` standing mission on `host/surfacepage/`. Every daily iteration must ship **one bounded, high-signal improvement** (never arbitrary restyling or churn), verified by tests and trivially revertible via git.

## 1. External Design Anchors

1. **Edward Tufte — Data-Ink Ratio & Visual Integrity** (*The Visual Display of Quantitative Information*)
   - Maximize signal per pixel; aggressively remove duplicate toolbars, redundant pills, decorative boxes, and overlapping axis ticks.
   - Use **Level-of-Detail (LOD)** as items recede in perspective: full card up close → single-line status + title mid-distance → crisp marker in the far horizon. Never render half-clipped or garbled slivers (`DO`, half-cut titles).
   - Never overlap date/time labels on scrubbers or axes (enforce minimum spacing, e.g. `>= 64px`).

2. **Linear — Calm High-Density Craft**
   - Single-line chrome; reclaim vertical canvas for the primary workspace (`>= 75%` of viewport height).
   - Keyboard-first parity: every view mode (`Timeline`, `Heads` Plane, `Heads` Cylinder, `Apps`) must preserve consistent hotkeys (`j`/`k`, `←`/`→`, `/`, `Esc`, `Enter`) and smooth vertical/horizontal navigation.
   - Progressive disclosure: show **active** work by default; tuck quiet/0-activity repos and historical ended runs into compact expandable controls (`Quiet (N) ▾`, `+ Ended (N)`).

3. **Vercel / Raycast / GitHub — Operational Clarity**
   - Unambiguous status semantics (`working`, `done`, `needs you`, `refused`) with actionable diagnostics (never raw comma-separated error strings permanently pinned in the main header).
   - One clear primary CTA per view; hide completed/irrelevant actions once an episode is merged or closed.
   - Zero invisible features: capabilities built in the backend (such as **A2UI `world/a2ui-view/v1`** cards, `why` provenance, and `episode-summary` / checkpoints) must be visibly and intuitively surfaced where operators actually look.

## 2. Daily Priority Order

Every `world-ui-polish` run selects its single daily slice in strict priority order:

1. **Priority 1 — Operator Feedback Queue (`~/.ailang/world/ui-feedback.jsonl` / `GET /surface/ui-feedback.json`):**
   - Check open operator notes first (`?status=open`).
   - Fix open **👎 `bad`** notes in order of impact/recency, then mark them resolved via `POST /surface/ui-feedback` (`{"action":"resolve","id":"..."}`) or note the resolution in the commit message.
   - Treat **👍 `good`** notes as explicit **non-regression invariants** — never undo, hide, or degrade elements Mark explicitly marked as looking good.
2. **Priority 2 — Filed UX Issues & Rubric Backlog:**
   - When no open `👎 bad` operator notes remain, take the top unshipped item from the prioritized backlog below (`#1031`, `#1032`, etc.).
3. **Priority 3 — UI Research Phase (when queue & backlog are empty):**
   - Research strong external developer/observability UI patterns (Linear, Raycast, Vercel, Datadog, Grafana, Edward Tufte, Nielsen Norman Group) and append 1–2 concrete, testable hypotheses to `design_docs/surface-ux-rubric.md` for the next sprint.

## 3. Hard Guardrails for Every Daily Iteration

- **Scope:** strictly `host/surfacepage/` and `design_docs/surface-ux-rubric.md` (enforced by `delivery_guardrails`: `max_files: 12`, `max_changed_lines: 600`, `require_green_ci: true`).
- **Verification:** run `go-test ./host/surfacepage/...` (which runs both Go and Node JS test suites) and `gofmt-l host/surfacepage` before committing.
- **Self-healing:** use `workspace-checkpoint` before risky refactors and `workspace-restore` if tests break.
- **One focused slice per day:** leave a clear commit message stating the exact rubric principle and before/after improvement so Mark can review or revert in one click.

## 4. Proactive Backlog (Prioritized)

1. ~~**[✓ Shipped] [#1031] Heads UI declutter pass:**~~ hide duplicate 3-line project-chip cloud in Heads mode (~140px vertical space reclaimed), collapse refused-repo text into a `N refused ▾` badge, default Heads to Active lanes + `Current` scope with `Quiet (N) ▾`, add distance-based card LOD + hover `z-index` lift, and enforce `>= 64px` spacing on bottom scrubber date ticks.
2. ~~**[✓ Shipped] [#1032] A2UI on Episode Overview:**~~ mount `/surface/episode-views.json?episode=<id>` A2UI views directly in the normal Episode `Overview` tab (not hidden only inside `#review/<id>` / Apps Outputs), with a quiet empty state and deterministic fallback brief for finished episodes.
3. ~~**[✓ Shipped] [#1179] OS App Launcher Homescreen (`/surface#apps`):**~~ replace the vertically stacked workbenches on `#apps` with a clean OS launcher grid of app tiles (World Assistant, Docparse, Agent Session Search, plus installed/published apps); clicking any tile opens that app in its own dedicated full-screen view (`#assistant`, `#docparse`, `#agentq`, `#apps/<name>`) with a consistent `← All Apps` back button.
4. ~~**[✓ Shipped] Keyboard & focus polish:**~~ visible focus rings, `Esc` to close drawers/popovers, consistent `j`/`k`/`←`/`→` across Timeline and Heads.
5. ~~**[✓ Shipped 2026-12-31] Episode Detail & Live tab clarity:**~~ surface `workspace-checkpoint` / `workspace-restore` events cleanly in Live, Files, and Audit tabs with distinct milestone pills (`◆ Checkpoint` / `↺ Restored`), checkpoint IDs, and header counters, and collapse consecutive read-only tool bursts into compact expandable `<details>` rows while preserving open state across live polls and never hiding denied/failed reads.
6. **Responsive & dark-mode audit:** verify contrast, zero horizontal overflow, and readable card hierarchy at both desktop (1440px) and laptop/tablet (1024px) widths in light and dark themes.
   - **2027-01-01 · A2UI card headers checked.** In a two-column workspace, put a SHA-256 reference in a standard card’s subtitle and a subtle card’s title. At both widths in Paper and Night, Chromium measured zero header overflow (previously 39–110px) and subtitle contrast of at least 6.54:1 (previously 3.52:1 minimum). Short title and version pairs still share one line. The rest of the audit remains open.
   - **2027-01-02 · A2UI provenance contrast.** On a standard card, the unhovered `CLAIMED` table badge went from 2.13:1 to 7.00:1 in Paper and 2.10:1 to 7.03:1 in Night (calculated from theme colors and opacity). The badge keeps its compact spacing and warm hover colors. At 1024px and 1440px, still check in a browser that long values keep the badge visible within the scrollable table and the page stays within the viewport.
   - **2027-01-02 · Night-mode theme parity & WCAG AA contrast.** Fixed stale `[data-theme="slate"]`-only selectors missing `[data-theme="night"]` (runtime dark mode only sets `data-theme="night"`), introduced the `--onApp` foreground token (`#ffffff` in Paper, `#04201d` in Night), and eliminated white-on-bright-teal (`#ffffff` on `#2dd4bf` = 1.86:1 → 9.18:1) across Timeline app pills, A2UI primary buttons (`10.18:1` in Night), Heads confirm CTA, UI Note Save button (also 3.74:1 → 5.47:1 in Paper), and workbench CTAs. Raised `--faint` to clear WCAG AA 4.5:1 on every surface (Night `3.52–3.98:1` → `4.88–5.51:1`; Paper `4.22–4.80:1` → `4.60–5.24:1`) and fixed Night contrast on `.draft-launch-status` (`2.17–2.53:1` → `9.49–11.82:1`), `.hc-repo-live` (`3.53:1` → `9.23:1`), and `.fsw-banner.is-error` (`2.61:1` → `8.88:1`). Responsive layout check at 1024px/1440px (e.g. `.hdr` crowding and scrollable A2UI tables in a live browser) remains open.
