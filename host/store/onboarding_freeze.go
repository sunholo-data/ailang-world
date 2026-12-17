package store

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/approval"
)

var (
	errFreezeSize = fmt.Errorf("%w: onboarding file must contain 1 to 65536 bytes", ErrOperatorInput)
	errFreezeLF   = fmt.Errorf("%w: onboarding file must end in LF", ErrOperatorInput)
	errFreezeTag  = fmt.Errorf("%w: onboarding file SHA-256 mismatch", ErrOperatorInput)
)

func decodeOnboardingFreeze(raw, file []byte) (approval.OnboardingAction, error) {
	a, err := approval.DecodeOnboardingAction(raw)
	if err != nil {
		return approval.OnboardingAction{}, fmt.Errorf("%w: %w", ErrOperatorInput, err)
	}
	if len(file) == 0 || len(file) > 65536 {
		return approval.OnboardingAction{}, errFreezeSize
	}
	if !bytes.HasSuffix(file, []byte{10}) {
		trailing := len(file) - (bytes.LastIndexByte(file, 10) + 1)
		return approval.OnboardingAction{}, fmt.Errorf("%w (trailing byte count %d)", errFreezeLF, trailing)
	}
	tag := fmt.Sprintf("sha256:%x", sha256.Sum256(file))
	if a.Artifact != tag {
		return approval.OnboardingAction{}, fmt.Errorf("%w: %s", errFreezeTag, tag)
	}
	return a, nil
}

func matchOnboardingFreeze(a approval.OnboardingAction, row OnboardingActionRow, stale bool) error {
	current := !(a.ID != row.ID || a.Kind != row.Kind || a.Store != row.Store ||
		strconv.FormatUint(a.DestinationID.Dev, 10) != row.DestDev ||
		strconv.FormatUint(a.DestinationID.Ino, 10) != row.DestIno || a.Target != row.Basename)
	// Earlier facts are clear for this inert comparison after decode.
	class := approval.OnboardingActionRefusal(approval.OnboardingFacts{
		SchemaOK: true, StringsOK: true, IDOK: true, Kind: a.Kind,
		BindingOK: true, PathsOK: true, ArtifactOK: true, IntentOK: true, ReviewOK: true, TooLarge: false,
		PasskeyOK: true, Admitted: true, DigestBound: true, LifetimeOK: true,
		ApproverOK: true, AssertionOK: true, CounterOK: true,
		IdentityCurrent: current, ConflictFree: !stale,
	})
	switch class {
	case "":
		return nil
	case "conflict":
		return &approval.OnboardingRefusalError{Class: class, Err: ErrOperatorConflict}
	default:
		return &approval.OnboardingRefusalError{Class: class, Err: ErrOperatorInput}
	}
}
