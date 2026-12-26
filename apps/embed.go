// Package apps embeds built-in live-executed AILANG World App modules
// (`apps/<slug>/app.ail`) so ailang-worldd can execute them directly on the
// pinned `ailang` binary with zero duplicated Go logic.
package apps

import (
	"embed"
	"strings"
)

//go:embed files/app.ail bigquery/app.ail sentry/app.ail browser/app.ail email/app.ail gcs/app.ail docs/app.ail github/app.ail
var builtinAppFS embed.FS

// BuiltinAppAIL returns the embedded AILANG source for a built-in World App, if any.
func BuiltinAppAIL(slug string) ([]byte, bool) {
	clean := strings.ToLower(strings.TrimSpace(slug))
	if clean == "" || strings.ContainsAny(clean, `/\.`) {
		return nil, false
	}
	raw, err := builtinAppFS.ReadFile(clean + "/app.ail")
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	return raw, true
}
