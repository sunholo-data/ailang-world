# Document Studio (`files`)

Clean, full-screen-ready multi-format file reader and editor inside AILANG World (`/surface#apps/files`).

## How it chains AILANG World apps (`files` ↔ `docparse`)

- **Open any format:** Direct text/Markdown/code opens natively; rich/binary formats (`.docx`, `.pptx`, `.xlsx`, `.pdf`, `.odt`, `.odp`, `.ods`, `.epub`, `.rtf`, `.eml`, `.dxf`, `.ifc`, etc.) automatically chain through **AILANG Parse (`docparse`)** underneath, recording an immutable `world/app-run/v1` `docparse` run and loading clean editable Markdown + structured JSON blocks into the studio.
- **Save & export anywhere:** Edits save as immutable content-addressed revisions in `world/app-run/v1` (`app-run:files/<run-id>/<file>`). Exporting to `.docx`, `.pptx`, `.xlsx`, `.html`, `.odt`, `.odp`, `.ods`, `.qmd`, `.dxf`, or `.ifc` (with optional `--reference-doc` templates) chains back into `docparse --convert` underneath with full SHA-256 provenance (`chain_trail` + `parent_run_ref`).
- **Human + Agent parity:** Every saved or exported artifact carries a copyable `app-run:<app>/<run-id>/<file>` reference that AI agents and downstream World Apps (including `POST /surface/apps/docparse/run` via `input_run_ref`) can consume deterministically.
- **Pure AILANG laws:** Format routing, export allowlists, `app-run:` reference validation, and chain-depth bounds are specified and Z3-verified in [filesstudio.ail](../../design_docs/sketches/filesstudio.ail) and drift-checked against the Go daemon in `host/daemon/surface_app_files_law_drift_test.go`.
