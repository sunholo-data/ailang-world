// Package apps embeds built-in live-executed AILANG World App modules
// (`apps/<slug>/app.ail`) so ailang-worldd can execute them directly on the
// pinned `ailang` binary with zero duplicated Go logic.
package apps

import (
	"embed"
	"strings"
)

//go:embed files/app.ail analytics/app.ail bigquery/app.ail blender/app.ail sentry/app.ail browser/app.ail email/app.ail gcs/app.ail docs/app.ail github/app.ail docparse/docparse.connector.json analytics/analytics.connector.json bigquery/bigquery.connector.json blender/blender.connector.json sentry/sentry.connector.json browser/browser.connector.json email/email.connector.json gcs/gcs.connector.json docs/docs.connector.json github/github.connector.json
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

// BuiltinConnectorManifest returns the embedded world/connector/v1 JSON
// manifest for a built-in connector (such as "docparse"), if any.
func BuiltinConnectorManifest(name string) ([]byte, bool) {
	clean := strings.ToLower(strings.TrimSpace(name))
	if clean == "" || strings.ContainsAny(clean, `/\.`) {
		return nil, false
	}
	raw, err := builtinAppFS.ReadFile(clean + "/" + clean + ".connector.json")
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	return raw, true
}
