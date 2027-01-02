package connector

// Pure Go mirrors of the Z3-verified laws in design_docs/sketches/browserconfinement.ail
// (Row 323 M3, w-mcp-app-marketplace-and-browser-confinement.md §§2, 4 M3).
// Bound 1:1 by TestBrowserConfinementLawDrift and design_docs/semantic-laws.json.

// BrowserToolModeAllowed reports whether tool may be configured with mode.
// Mutating browser tools are refused in mode "read" and must use "draft" or "write".
func BrowserToolModeAllowed(tool, mode string) bool {
	modeOk := mode == ModeRead || mode == ModeDraft || mode == ModeWrite
	isMutating := tool == "browser_click" ||
		tool == "browser_type" ||
		tool == "browser_fill_form" ||
		tool == "browser_select_option" ||
		tool == "browser_press_key" ||
		tool == "browser_file_upload" ||
		tool == "browser_handle_dialog" ||
		tool == "browser_evaluate"
	return modeOk && (mode != ModeRead || !isMutating)
}

// BrowserFlagForbidden reports whether a normalized browser CLI flag weakens
// browser sandboxing or overrides World's ephemeral per-session profile directory.
func BrowserFlagForbidden(flag string) bool {
	switch flag {
	case "--no-sandbox",
		"--disable-web-security",
		"--allow-running-insecure-content",
		"--disable-site-isolation-trials",
		"--user-data-dir",
		"--remote-debugging-address=0.0.0.0":
		return true
	default:
		return false
	}
}

// BrowserCaptureExtKind classifies a lowercased file extension (including leading ".")
// into "screenshot", "trace", "document", or "refused".
func BrowserCaptureExtKind(ext string) string {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
		return "screenshot"
	case ".json", ".har", ".txt", ".log", ".md", ".html", ".xml", ".csv":
		return "trace"
	case ".pdf", ".docx", ".xlsx", ".pptx", ".svg", ".zip":
		return "document"
	default:
		return "refused"
	}
}

// BrowserCaptureArtifactRefusal enforces the ordered refusal precedence for
// capturing a browser session file into world/app-run/v1 outputs.
func BrowserCaptureArtifactRefusal(
	nameOk, notSymlink, isRegular, extAllowed bool,
	sizeBytes, maxBytes, countSoFar, maxCount int,
) string {
	if !nameOk {
		return "invalid_filename"
	}
	if !notSymlink {
		return "symlink_refused"
	}
	if !isRegular {
		return "not_regular_file"
	}
	if !extAllowed {
		return "disallowed_extension"
	}
	if sizeBytes <= 0 || maxBytes <= 0 || sizeBytes > maxBytes {
		return "size_out_of_bounds"
	}
	if countSoFar < 0 || maxCount <= 0 || countSoFar >= maxCount {
		return "artifact_cap_exceeded"
	}
	return "allow"
}

// BrowserArgPathRefusal enforces the ordered refusal precedence for optional
// filename/path arguments passed to browser MCP tools.
func BrowserArgPathRefusal(
	present, nonEmpty, noControl, noAbs, noTraversal, noSeparator, noHidden, lengthOk bool,
) string {
	if !present {
		return "allow"
	}
	if !nonEmpty {
		return "empty_filename"
	}
	if !noControl {
		return "control_char"
	}
	if !noAbs {
		return "absolute_path"
	}
	if !noTraversal {
		return "path_traversal"
	}
	if !noSeparator {
		return "path_separator"
	}
	if !noHidden {
		return "hidden_filename"
	}
	if !lengthOk {
		return "filename_too_long"
	}
	return "allow"
}

// BrowserProfileIsolationOk asserts the session isolation invariant for browser
// connectors: ephemeral root, isolated profile dir, isolated output dir, and no
// forbidden browser CLI flags.
func BrowserProfileIsolationOk(isBrowser, hasEphemeralRoot, hasProfileDir, hasOutputDir, hasForbiddenFlag bool) bool {
	return !isBrowser || (hasEphemeralRoot && hasProfileDir && hasOutputDir && !hasForbiddenFlag)
}
