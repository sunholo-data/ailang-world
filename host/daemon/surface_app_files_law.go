package daemon

import (
	"strings"
	"unicode/utf8"
)

// Pure law mirrors of design_docs/sketches/filesstudio.ail.
// Every function here is verified against the .ail sketch's inline test rows by
// host/daemon/surface_app_files_law_drift_test.go.

const (
	filesFormatDirect          = 0
	filesFormatDocparseEdit    = 1
	filesFormatDocparseExtract = 2
	filesFormatUnsupported     = 3

	maxFilesStudioContentBytes = 4194304 // 4 MiB
	maxAppRunChainDepth        = 8
	minAppRunListLimit         = 1
	maxAppRunListLimit         = 100
	minAppRunReadMaxChars      = 256
	maxAppRunReadMaxChars      = 131072
	appRunScopeWildcard        = "app-runs"
	appRunScopePrefix          = "app-runs:"
)

// FilesFormatMode mirrors sketches/filesstudio.formatMode.
func FilesFormatMode(ext string) int {
	switch ext {
	case ".md", ".qmd", ".txt", ".json", ".csv", ".tsv",
		".yaml", ".yml", ".toml", ".ail", ".go", ".js",
		".ts", ".css", ".html", ".htm", ".xml", ".sql",
		".sh", ".py", ".rs":
		return filesFormatDirect
	case ".docx", ".pptx", ".xlsx", ".odt", ".odp", ".ods",
		".rtf", ".epub", ".eml":
		return filesFormatDocparseEdit
	case ".pdf", ".xls", ".dxf", ".ifc", ".ics", ".mbox",
		".step", ".stp", ".ply":
		return filesFormatDocparseExtract
	default:
		return filesFormatUnsupported
	}
}

// FilesExportTargetOk mirrors sketches/filesstudio.exportTargetOk.
func FilesExportTargetOk(ext string) bool {
	switch ext {
	case ".md", ".txt", ".json", ".html", ".qmd",
		".docx", ".pptx", ".xlsx", ".odt", ".odp", ".ods",
		".dxf", ".ifc":
		return true
	default:
		return false
	}
}

// FilesExportNeedsDocparse mirrors sketches/filesstudio.exportNeedsDocparse.
func FilesExportNeedsDocparse(ext string) bool {
	switch ext {
	case ".docx", ".pptx", ".xlsx", ".odt", ".odp", ".ods",
		".html", ".qmd", ".dxf", ".ifc":
		return true
	default:
		return false
	}
}

// FilesDefaultExportExt mirrors sketches/filesstudio.defaultExportExt.
func FilesDefaultExportExt(sourceExt string) string {
	switch sourceExt {
	case ".docx", ".pptx", ".xlsx", ".odt", ".odp", ".ods",
		".html", ".qmd":
		return sourceExt
	default:
		return ".md"
	}
}

// FilesContentSizeOk mirrors sketches/filesstudio.contentSizeOk.
func FilesContentSizeOk(bytes int) bool {
	return bytes >= 0 && bytes <= maxFilesStudioContentBytes
}

// AppRunRefShapeOk mirrors sketches/filesstudio.runRefShapeOk.
func AppRunRefShapeOk(ref string) bool {
	n := utf8.RuneCountInString(ref)
	return strings.HasPrefix(ref, "app-run:") &&
		n >= 14 && n <= 256 &&
		!strings.Contains(ref, "..") &&
		!strings.Contains(ref, "\\") &&
		!strings.Contains(ref, " ") &&
		!strings.Contains(ref, "\t") &&
		!strings.Contains(ref, "\n")
}

// AppRunChainDepthOk mirrors sketches/filesstudio.chainDepthOk.
func AppRunChainDepthOk(depth int) bool {
	return depth >= 0 && depth <= maxAppRunChainDepth
}

// FilesActionOk mirrors sketches/filesstudio.filesActionOk.
func FilesActionOk(action string) bool {
	switch action {
	case "open-upload", "open-repo", "open-run", "save", "export":
		return true
	default:
		return false
	}
}

// AppRunScopeValid mirrors sketches/filesstudio.appRunScopeValid.
func AppRunScopeValid(scope string) bool {
	if scope == appRunScopeWildcard {
		return true
	}
	n := utf8.RuneCountInString(scope)
	return strings.HasPrefix(scope, appRunScopePrefix) &&
		n >= 10 && n <= 73 &&
		!strings.Contains(scope, "..") &&
		!strings.Contains(scope, "/") &&
		!strings.Contains(scope, "\\") &&
		!strings.Contains(scope, " ") &&
		!strings.Contains(scope, "\t") &&
		!strings.Contains(scope, "\n")
}

// AppRunScopeAllowsApp mirrors sketches/filesstudio.appRunScopeAllowsApp.
func AppRunScopeAllowsApp(scope, app string) bool {
	n := utf8.RuneCountInString(app)
	if !AppRunScopeValid(scope) || n < 1 || n > 64 {
		return false
	}
	if scope == appRunScopeWildcard {
		return true
	}
	return strings.HasPrefix(scope, appRunScopePrefix) && scope[len(appRunScopePrefix):] == app
}

// AppRunListLimitOk mirrors sketches/filesstudio.appRunListLimitOk.
func AppRunListLimitOk(limit int) bool {
	return limit >= minAppRunListLimit && limit <= maxAppRunListLimit
}

// AppRunReadMaxCharsOk mirrors sketches/filesstudio.appRunReadMaxCharsOk.
func AppRunReadMaxCharsOk(maxChars int) bool {
	return maxChars >= minAppRunReadMaxChars && maxChars <= maxAppRunReadMaxChars
}

// AppRunReadModeAllowed mirrors sketches/filesstudio.appRunReadModeAllowed.
func AppRunReadModeAllowed(mode string) bool {
	switch mode {
	case "text", "metadata", "image":
		return true
	default:
		return false
	}
}
