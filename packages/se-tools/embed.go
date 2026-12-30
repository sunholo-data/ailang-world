// Package setools embeds the canonical verified packages/se-tools transition
// manifest and .ail transition modules so ailang-worldd can bootstrap an
// ephemeral container store (Cloud Run or init-seed) without requiring the
// ailang-world repository checkout on disk.
package setools

import "embed"

// FS holds transitions.json and se_tools/*.ail.
//
//go:embed transitions.json se_tools/*.ail
var FS embed.FS
