package surfacepage

import (
	"bytes"
	_ "embed"
)

// Row 269 Phase 1 (design_docs/planned/w-ui-profile-preset-onboarding.md):
// standalone read-only Repos, Presets & Exec Profiles page served at
// GET /surface/repos and GET /surface/repos.js.
// Assistant v2 Slice A inlines assistant-workbench.css into ReposPage and
// appends assistant-workbench.js to ReposScript so the floating Assistant
// drawer (⌘J) and Watch & Learn spotlight work on /surface/repos under its
// strict CSP (script-src 'self'; style-src 'unsafe-inline').

const reposAssistantCSSPlaceholder = `/* ASSISTANT_WORKBENCH_CSS */`

//go:embed repos/index.html
var reposIndex []byte

//go:embed repos/repos.js
var reposScript []byte

// ReposPage is GET /surface/repos.
var ReposPage = inlineReposAssistantStyle(reposIndex, assistantWorkbenchStyle)

// ReposScript is GET /surface/repos.js.
var ReposScript = bytes.Join([][]byte{reposScript, assistantWorkbenchScript}, []byte("\n"))

func inlineReposAssistantStyle(index, css []byte) []byte {
	if bytes.Count(index, []byte(reposAssistantCSSPlaceholder)) != 1 || bytes.Contains(bytes.ToLower(css), []byte("</style")) {
		panic("surfacepage: repos/index.html must contain ASSISTANT_WORKBENCH_CSS placeholder once, and assistant-workbench.css must not close a style element")
	}
	return bytes.Replace(index, []byte(reposAssistantCSSPlaceholder), css, 1)
}
