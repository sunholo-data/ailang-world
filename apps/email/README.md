# Email Archive (`email`)

Read-only MailMate email archive search, attachment lookup, and thread inspection powered by live-executed AILANG planning (`apps/email/app.ail`) and the local AILANG `eparse` MCP server (`sunholo/eparse`).

## Install the `email` MCP Connector

Requires `eparse` installed (`ailang install sunholo/eparse`) and the `email-parse` checkout containing `scripts/eparse_mcp_serve.sh`. No secret file is needed; optional `--scope FILE` can further confine which mail is visible.

```bash
ailang-worldd connector setup email
ailang-worldd connector verify email
```

Allowlisted tools (all `mode: "read"`):
- `email_search` — hybrid semantic + keyword search over message bodies
- `email_query` — structured header filters (`from:`, `subject:`, `after:`, `has:attachment`, `is:human`)
- `email_search_attachments` — search inside parsed PDF/Office attachments
- `email_show`, `email_thread`, `email_new`, `email_attachments`, `email_github`, `email_stats`, `email_triage_summary`

Attach the read-only connector grant at episode start (`--grant Mcp.Call=connector:email:read:20`) or via a standing allowance. Every run writes an immutable `app-run:email/<run-id>/output.json` artifact that opens directly in Document Studio (`#apps/files`).
