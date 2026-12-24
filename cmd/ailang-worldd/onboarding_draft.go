package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
	"golang.org/x/sys/unix"
)

type onboardingDraftRefusal struct{ Why string }

func (e *onboardingDraftRefusal) Error() string { return "onboarding draft refused: " + e.Why }
func refuseOnboardingDraft(f string, a ...any) error {
	return &onboardingDraftRefusal{Why: fmt.Sprintf(f, a...)}
}

type onboardingProfileDraftInput struct {
	Checkout string `json:"checkout"`
	Project  string `json:"project"`
}

type onboardingPreparedDraft struct {
	Action          approval.OnboardingAction
	Canonical, File []byte
	MarkerSHA       string
}

func onboardingInputDigest(kind, target string, input []byte) (sum [32]byte) {
	h := sha256.New()
	for _, part := range [][]byte{[]byte(kind), []byte(target), input} {
		h.Write(binary.BigEndian.AppendUint32(nil, uint32(len(part))))
		h.Write(part)
	}
	copy(sum[:], h.Sum(nil))
	return sum
}

func renderOnboardingProfileReview(checkout, markerSHA, destination, target string, parsed *broker.ExecProfile) string {
	lines := []string{
		fmt.Sprintf("Propose exec profile %s (inert until attended terminal activation)", parsed.Project),
		"checkout: " + checkout, fmt.Sprintf("marker: go.mod (%s)", markerSHA),
		"target: " + filepath.Join(destination, target), "artifact: " + parsed.Digest,
		"probe: " + strings.Join(parsed.Probe.Argv, " "), "commands:",
	}
	cmdNames := make([]string, 0, len(parsed.Commands))
	for name := range parsed.Commands {
		cmdNames = append(cmdNames, name)
	}
	slices.Sort(cmdNames)
	for _, name := range cmdNames {
		lines = append(lines, fmt.Sprintf("  %s: %s", name, strings.Join(parsed.Commands[name].Argv, " ")))
	}
	for _, sec := range []struct {
		hdr   string
		items []string
		force bool
	}{{"read_roots:", parsed.ReadRoots, true}, {"protected:", parsed.Protected, false}, {"deny_read:", parsed.DenyRead, false}} {
		if sec.force || len(sec.items) > 0 {
			lines = append(lines, sec.hdr)
			cp := slices.Clone(sec.items)
			slices.Sort(cp)
			for _, item := range cp {
				lines = append(lines, "  "+item)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func buildOnboardingProfileDraft(row store.OnboardingActionRow, pol onboardingValidatedPolicy) (onboardingPreparedDraft, error) {
	return buildOnboardingProfileDraftWithChain(row, pol, nil)
}

func buildOnboardingProfileDraftWithChain(row store.OnboardingActionRow, pol onboardingValidatedPolicy, wantChain []approval.OnboardingFileID) (out onboardingPreparedDraft, _ error) {
	wantDigest := onboardingInputDigest(row.Kind, row.Basename, row.Input)
	var in onboardingProfileDraftInput
	if row.Kind != approval.OnboardingProfilePropose || row.Store != pol.Store || pol.ProfilesID.Ino == 0 ||
		row.DestDev != strconv.FormatUint(pol.ProfilesID.Dev, 10) || row.DestIno != strconv.FormatUint(pol.ProfilesID.Ino, 10) ||
		len(row.InputDigest) != 32 || !bytes.Equal(row.InputDigest, wantDigest[:]) ||
		strictOnboardingJSON(row.Input, approval.MaxOnboardingActionBytes, &in) != nil ||
		approval.DecodeOperatorObject(row.Input, &in, "checkout", "project") != nil {
		return out, refuseOnboardingDraft("invalid draft binding, digest or JSON")
	}
	wantProposed, wantActive := in.Project+".proposed.json", in.Project+".json"
	if !broker.ExecProjectOk(in.Project) || !verbs.EpisodeIDPattern.MatchString(in.Project) || row.Basename != wantProposed ||
		pol.Health.Status != "ok" || pol.Health.Build.ExecutableSHA256 != pol.Service.Build {
		return out, refuseOnboardingDraft("invalid project, target or daemon health")
	}
	for _, ep := range pol.Health.ExecProfiles {
		if strings.EqualFold(ep.Project, in.Project) || strings.EqualFold(ep.File, wantActive) || strings.EqualFold(ep.File, wantProposed) {
			return out, refuseOnboardingDraft("project %s already loaded", in.Project)
		}
	}
	for _, ex := range pol.Health.ExecProfilesExcluded {
		if strings.EqualFold(ex.Project, in.Project) || strings.EqualFold(ex.File, wantActive) || strings.EqualFold(ex.File, wantProposed) {
			return out, refuseOnboardingDraft("project %s excluded", in.Project)
		}
	}
	destDir, destID, err := openOnboardingDirExact(pol.ProfilesDir)
	if err != nil || destID != pol.ProfilesID {
		if err == nil {
			_ = destDir.Close()
		}
		return out, refuseOnboardingDraft("profiles directory identity drifted")
	}
	defer destDir.Close()
	destEntries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return out, refuseOnboardingDraft("profiles directory unreadable: %v", err)
	}
	var st unix.Stat_t
	if slices.ContainsFunc(destEntries, func(e string) bool { return strings.EqualFold(e, wantProposed) || strings.EqualFold(e, wantActive) }) ||
		!errors.Is(unix.Fstatat(int(destDir.Fd()), wantProposed, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) ||
		!errors.Is(unix.Fstatat(int(destDir.Fd()), wantActive, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return out, refuseOnboardingDraft("destination target collision")
	}
	walk, err := walkOnboardingCheckout(pol.Roots, in.Checkout, wantChain)
	if err != nil {
		return out, refuseOnboardingDraft("%v", err)
	}
	defer walk.Close()
	gomod1, gomodID1, err := readOnboardingRegularAt(walk.CheckoutDir(), "go.mod", int64(previewReadCap))
	if err != nil {
		return out, refuseOnboardingDraft("marker go.mod: %v", err)
	}
	markerSHA := serviceHash(gomod1)
	draft, err := collectOnboardingGoProposal(walk, in.Project, pol.Go)
	if err != nil {
		return out, refuseOnboardingDraft("%v", err)
	}
	gomod2, gomodID2, err2 := readOnboardingRegularAt(walk.CheckoutDir(), "go.mod", int64(previewReadCap))
	parsed, pErr := broker.ParseExecProfile(draft.Bytes)
	if err2 != nil || gomodID2 != gomodID1 || serviceHash(gomod2) != markerSHA || pErr != nil ||
		parsed.Project != in.Project || parsed.Root != "." || draft.Root != "." || len(draft.Bytes) == 0 ||
		len(draft.Bytes) > previewReadCap || !bytes.HasSuffix(draft.Bytes, []byte("\n")) || parsed.Digest != draft.Artifact || draft.Artifact != serviceHash(draft.Bytes) {
		return out, refuseOnboardingDraft("marker changed or generated profile invalid")
	}
	toolchains := slices.Clone(draft.Toolchains)
	slices.Sort(toolchains)
	action := approval.OnboardingAction{
		Schema: approval.OnboardingActionSchema, ID: row.ID, Kind: approval.OnboardingProfilePropose,
		Store: pol.Store, Service: pol.Service, Policy: pol.Digest, Checkout: walk.Checkout, CheckoutChain: slices.Clone(walk.Chain),
		Destination: pol.ProfilesDir, DestinationID: pol.ProfilesID, Target: row.Basename, Artifact: draft.Artifact,
		Profile: &approval.OnboardingProfileIntent{Project: in.Project, Root: ".", Toolchains: toolchains},
		Review:  renderOnboardingProfileReview(walk.Checkout, markerSHA, pol.ProfilesDir, row.Basename, parsed),
	}
	canonical, cErr := approval.CanonicalOnboardingAction(action)
	if decoded, dErr := approval.DecodeOnboardingAction(canonical); cErr != nil || dErr != nil || !reflect.DeepEqual(decoded, action) {
		return out, refuseOnboardingDraft("canonical action round-trip failed")
	}
	return onboardingPreparedDraft{Action: action, Canonical: canonical, File: draft.Bytes, MarkerSHA: markerSHA}, nil
}

func recheckOnboardingProfileDraft(row store.OnboardingActionRow, pol onboardingValidatedPolicy) error {
	frozen, err := approval.DecodeOnboardingAction(row.Envelope.V)
	if !row.Envelope.Valid || !row.Artifact.Valid || len(row.Digest.V) != 32 || err != nil {
		return refuseOnboardingDraft("invalid frozen envelope or artifact")
	}
	fresh, err := buildOnboardingProfileDraftWithChain(row, pol, frozen.CheckoutChain)
	if sum := sha256.Sum256(fresh.Canonical); err != nil || !bytes.Equal(fresh.Canonical, row.Envelope.V) || !bytes.Equal(fresh.File, row.Artifact.V) || !bytes.Equal(sum[:], row.Digest.V) {
		return refuseOnboardingDraft("host or marker facts drifted")
	}
	return nil
}
