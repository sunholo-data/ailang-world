package daemon

import "unicode/utf8"

// Pure law mirrors of design_docs/sketches/appevolution.ail.
// Every function here is verified against the .ail sketch's inline test rows by
// host/daemon/surface_app_evolution_law_drift_test.go.

const (
	maxEvolutionNoteBytes    = 4000
	maxEvolutionContextBytes = 16384
)

// EvolutionBuiltinApp mirrors sketches/appevolution.evolutionBuiltinApp.
func EvolutionBuiltinApp(app string) bool {
	switch app {
	case "files", "docparse", "agentq", "assistant":
		return true
	default:
		return false
	}
}

// EvolutionStatusOk mirrors sketches/appevolution.evolutionStatusOk.
func EvolutionStatusOk(status string) bool {
	switch status {
	case "noted", "launched", "landed", "dismissed":
		return true
	default:
		return false
	}
}

// EvolutionTransitionOk mirrors sketches/appevolution.evolutionTransitionOk.
func EvolutionTransitionOk(from, to string) bool {
	if from == "noted" {
		return to == "launched" || to == "landed" || to == "dismissed"
	}
	if from == "launched" {
		return to == "landed" || to == "dismissed"
	}
	return false
}

// EvolutionNoteSizeOk mirrors sketches/appevolution.evolutionNoteSizeOk.
func EvolutionNoteSizeOk(bytes int) bool {
	return bytes >= 1 && bytes <= maxEvolutionNoteBytes
}

// EvolutionContextSizeOk mirrors sketches/appevolution.evolutionContextSizeOk.
func EvolutionContextSizeOk(bytes int) bool {
	return bytes >= 0 && bytes <= maxEvolutionContextBytes
}

// EvolutionCommitLimit mirrors sketches/appevolution.evolutionCommitLimit.
func EvolutionCommitLimit(n int) int {
	if n < 1 {
		return 12
	}
	if n > 30 {
		return 30
	}
	return n
}

// EvolutionIdLenOk mirrors sketches/appevolution.evolutionIdLenOk.
func EvolutionIdLenOk(id string) bool {
	n := utf8.RuneCountInString(id)
	return n >= 12 && n <= 48
}
