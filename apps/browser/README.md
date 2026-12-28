# Confined Browser (`browser`)

Read-only, session-scoped headless browser World App and MCP connector backed by `@playwright/mcp` (`--headless --isolated`) behind explicit host-enforced domain allowlists.

## Confinement Model

- **Zero personal browser state:** Playwright launches with `--headless --isolated` (ephemeral profile; never touches personal cookies, passwords, or extensions).
- **Session-scoped stdio transport (`session_scoped: true`):** Keeps one warm stdio MCP child process per `Gateway` session across `browser_navigate` → `browser_snapshot` → `browser_take_screenshot` → `browser_console_messages`, then closes stdin and reaps the child cleanly on `Gateway.Close()`.
- **Fail-closed domain allowlist (`allowed_domains`):** Every `url`, `target_url`, and `href` argument is validated by `host/connector.ValidateBrowserURL` before invoking the transport. Only `https://` and explicit loopback `http://127.0.0.1` / `http://localhost` are permitted; `file://`, `javascript:`, `data:`, `chrome://`, userinfo, and cloud metadata endpoints (`169.254.169.254`, `[::ffff:169.254.169.254]`, `metadata.google.internal`) are always blocked.
- **Redirects are checked too:** if a page redirects or navigates itself to a host outside the allowlist, its content is withheld and the blocked host is reported. The request to that host has already been made by then, so this protects what is returned, not what is contacted.
- **Z3-verified AILANG app core (`apps/browser/app.ail`):** Action allowlists, tool allowlists, URL scheme checks, viewport clamping (`320..1920` × `240..1200`, default `1280×800`), planning, and A2UI inspection cards run live in AILANG under `--caps IO` only.

## Install the `browser` MCP Connector

Requires Node.js / `npx` on `PATH` (for `@playwright/mcp@latest`).

```bash
ailang-worldd connector setup browser
ailang-worldd connector verify browser
```

By default `allowed_domains` is restricted strictly to `["localhost", "127.0.0.1"]`. To allow another HTTPS site, open it in the app. World offers **Allow domain**, shows the exact entries it would add, and adds them once you approve with your Passkey. Changes apply at once, including to running agent sessions, without a daemon restart. In World.app the approval opens in your normal browser, because macOS gives an unsigned app no Passkey prompt. Editing `allowed_domains` in the connector file works too.

"Include all its subdomains" adds the domain and `*.<domain>`. It is refused for a suffix that many owners share, such as `co.uk` or `github.io`. The rule is `allowDomainPatterns` in `host/connector/readiness.ail`.

Exposes 4 strictly read-only tools under `Mcp.Call=connector:browser:read:<budget>` (or per-tool `connector:browser:<tool>:<budget>`):
- `browser_navigate` — navigate the isolated page to an allowlisted URL
- `browser_snapshot` — capture the page accessibility snapshot
- `browser_take_screenshot` — capture a PNG screenshot of the current page
- `browser_console_messages` — inspect page console logs and errors

## Publish the World App Manifest

```bash
mkdir -p ~/.ailang-world/apps
cp apps/browser/app.json ~/.ailang-world/apps/browser.json
ailang-worldd app check ~/.ailang-world/apps/browser.json
```

Note: `world/app/v1` template grants cover `Workspace.*`/`Ailang.*`; attach the read-only browser connector grant at episode start (`--grant Mcp.Call=connector:browser:read:20`) or via a standing allowance.
