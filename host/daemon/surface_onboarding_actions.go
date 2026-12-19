package daemon

// Row 269 Phase 2a S2d (design_docs/planned/w-ui-profile-propose-and-presets.md §2.2, §2.3, §2.5, §6):
// the onboarding action route family's strict draft decoder. A body names one closed kind, the
// browser's retry key and that kind's closed input; nothing here reads a path or the store.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

var (
	errOnboardingKind  = errors.New("onboarding kind is profile-propose or preset-create")
	errOnboardingInput = errors.New("onboarding input")
)

type onboardingDraftBody struct {
	Kind        string          `json:"kind"`
	OperationID string          `json:"operationId"`
	Input       json.RawMessage `json:"input"`
}

// onboardingProfileInput is profile-propose's closed input (design §2.3).
type onboardingProfileInput struct {
	Checkout string `json:"checkout"`
	Project  string `json:"project"`
}

// onboardingDraft is a decoded draft: the kind, the retry key, the basename it targets and the
// input re-encoded in declared field order, which the store digests and keeps.
type onboardingDraft struct {
	Kind, OperationID, Target string
	Input                     []byte
}

func badOnboardingInput(field string) error { return fmt.Errorf("%w: %s", errOnboardingInput, field) }

func decodeOnboardingDraft(raw []byte) (onboardingDraft, error) {
	var body onboardingDraftBody
	if err := approval.DecodeOperatorObject(raw, &body, "kind", "operationId", "input"); err != nil {
		return onboardingDraft{}, err
	}
	if !store.ValidOperatorOperationID(body.OperationID) {
		return onboardingDraft{}, badOnboardingInput("operationId")
	}
	var in any
	var checkout, target string
	switch body.Kind {
	case approval.OnboardingProfilePropose:
		var p onboardingProfileInput
		if err := approval.DecodeOperatorObject(body.Input, &p, "checkout", "project"); err != nil {
			return onboardingDraft{}, err
		}
		if !verbs.EpisodeIDPattern.MatchString(p.Project) {
			return onboardingDraft{}, badOnboardingInput("project")
		}
		in, checkout, target = p, p.Checkout, p.Project+".proposed.json"
	default:
		return onboardingDraft{}, errOnboardingKind
	}
	if !path.IsAbs(checkout) || path.Clean(checkout) != checkout {
		return onboardingDraft{}, badOnboardingInput("checkout")
	}
	input, err := json.Marshal(in)
	if err == nil && bytes.Contains(input, []byte(`\u0000`)) {
		err = badOnboardingInput("NUL")
	}
	return onboardingDraft{Kind: body.Kind, OperationID: body.OperationID, Target: target, Input: input}, err
}
