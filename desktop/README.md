# World.app (row 188 N3)

A native macOS window onto the World surface. The app holds **no data and no logic**: its one
window loads `/surface` from the local `ailang-worldd`. That is the same page the browser shows,
so the interface has one source (`host/surfacepage/app/`). It was chosen as Tauri v2 by D-WORLD-88.
Daily OS v1 (D-WORLD-130) puts it first on the attended track.

```sh
desktop/make-app.sh                 # build desktop/build/World.app (plain cargo; no Tauri CLI)
desktop/make-app.sh --install       # also copy it to ~/Applications
open desktop/build/World.app        # the local daemon: http://localhost:7644/surface
open desktop/build/World.app --args --url https://<host>.ts.net:8453/surface --fullscreen
cd desktop && cargo test            # the address-law tests
```

**What the window may show** (`surface_allowed` in `src/main.rs`):
- the World surface on loopback (http or https), or https on a `*.ts.net` tailnet name;
- the `/surface` path only, with no credentials in the address.

Anything else is refused at launch with exit code 2. Navigating to another origin is blocked
in the window. The remote page gets no Tauri APIs, because no capability grants them.

**Limits, measured or by design:**
- **The daemon must be running.** The window shows the surface the daemon serves; there is no
  offline copy and no bundled data.
- **The build needs cargo.** World's agent sandbox has no cargo, so an attended session or the
  operator builds the app (N3's plan row). `desktop/target/` and `desktop/build/` are git-ignored.
- **Passkeys hand off to your system browser.** Unsigned macOS web views lack Apple's
  WebAuthn entitlements, so clicking **Grant allowance (Passkey)** inside `World.app` opens the
  exact same-origin `/surface/repos` confirmation in your default browser (where your Touch ID
  passkey lives), while `World.app` polls and updates automatically once confirmed. Only
  same-origin `/surface` URLs with `world_open_browser=1` are handed off (`browser_handoff_url`).

The design and plan are `design_docs/planned/w-world-os-surface.md` and
`w-world-os-surface-sprint-plan.md` §"S1 re-cut".
