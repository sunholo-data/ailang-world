package connector

// Pure mirrors of the Z3-verified laws in design_docs/sketches/connectorreplay.ail
// (Row 277 M3). Every function in this file is bound 1:1 by
// TestConnectorReplayLawDrift and design_docs/semantic-laws.json
// (coding-standards S3, D-WORLD-127).

// ConnectorEffectAllowed mirrors sketches/connectorreplay.connectorEffectAllowed.
func ConnectorEffectAllowed(effect string) bool {
	return effect == "Mcp.Call"
}

// ConnectorModeAllowed mirrors sketches/connectorreplay.connectorModeAllowed.
func ConnectorModeAllowed(mode string) bool {
	return mode == "read" || mode == "draft" || mode == "write"
}

// ConnectorTruthLabelOk mirrors sketches/connectorreplay.connectorTruthLabelOk.
func ConnectorTruthLabelOk(truth string) bool {
	return truth == "CLAIMED"
}

// ConnectorReplayModeOk mirrors sketches/connectorreplay.connectorReplayModeOk.
func ConnectorReplayModeOk(mode string) bool {
	return mode == "live" || mode == "replay"
}

// ConnectorReplayRecordEligible mirrors sketches/connectorreplay.connectorReplayRecordEligible.
func ConnectorReplayRecordEligible(
	schemaOk bool,
	effectOk bool,
	truthOk bool,
	connectorOk bool,
	toolOk bool,
	modeOk bool,
	requestDigestOk bool,
	responseDigestOk bool,
	refusalEmpty bool,
) bool {
	return schemaOk && effectOk && truthOk && connectorOk && toolOk && modeOk &&
		requestDigestOk && responseDigestOk && refusalEmpty
}

// ConnectorReplayLookupRefusal mirrors sketches/connectorreplay.connectorReplayLookupRefusal.
func ConnectorReplayLookupRefusal(hasBucket bool, responseCount, nextIndex int) string {
	switch {
	case !hasBucket || responseCount <= 0:
		return "replay_fixture_miss"
	case responseCount == 1:
		return "allow"
	case nextIndex < 0 || nextIndex >= responseCount:
		return "replay_fixture_exhausted"
	default:
		return "allow"
	}
}

// ConnectorAuditSummaryRefusal mirrors sketches/connectorreplay.connectorAuditSummaryRefusal.
func ConnectorAuditSummaryRefusal(
	schemaOk bool,
	effectOk bool,
	truthOk bool,
	connectorOk bool,
	toolOk bool,
	modeOk bool,
	requestDigestOk bool,
	responseDigestOk bool,
	durationOk bool,
) string {
	switch {
	case !schemaOk:
		return "invalid_schema"
	case !effectOk:
		return "effect_denied"
	case !truthOk:
		return "invalid_truth"
	case !connectorOk:
		return "invalid_connector"
	case !toolOk:
		return "invalid_tool"
	case !modeOk:
		return "invalid_mode"
	case !requestDigestOk:
		return "invalid_request_digest"
	case !responseDigestOk:
		return "invalid_response_digest"
	case !durationOk:
		return "invalid_duration"
	default:
		return "allow"
	}
}

// ConnectorStatusBadge mirrors sketches/connectorreplay.connectorStatusBadge.
func ConnectorStatusBadge(replayed, isDraft, refused bool) string {
	if refused {
		return "refused"
	}
	if isDraft {
		return "draft"
	}
	if replayed {
		return "replayed"
	}
	return "live"
}
