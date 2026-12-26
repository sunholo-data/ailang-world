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
