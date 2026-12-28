package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/store"
)

var onboardingProposalSubtests []struct {
	name string
	fn   func(*testing.T)
}

func TestOnboardingProposal(t *testing.T) {
	t.Run("recheck", testOnboardingProposalRecheck)
	for _, st := range onboardingProposalSubtests {
		t.Run(st.name, st.fn)
	}
}

type onboardingPublishFixture struct {
	*onboardingPolicyFixture
	ctx     context.Context
	clock   *atomic.Int64
	pol     onboardingValidatedPolicy
	key     *approvaltest.Passkey
	owner   store.OperatorOwner
	lock    *os.File
	seq     int
	counter uint32
}

func newOnboardingPublishFixture(t *testing.T) *onboardingPublishFixture {
	t.Helper()
	fx := newOnboardingPolicyFixture(t, true)
	fx.mustInstall(t)
	_ = os.Chmod(filepath.Dir(fx.env.runnerPaths().Record), 0700)
	var clock atomic.Int64
	clock.Store(1000)
	fx.env.terminal.now = clock.Load
	cfgRaw, _ := json.Marshal(onboardingInstallConfig{
		Schema: onboardingConfigSchema,
		Roots:  []onboardingRootSpec{{Name: "code", Path: fx.root.Path}},
		Go:     []onboardingGoSpec{{Version: fx.pin.Version, Goroot: fx.pin.Goroot, ModCache: fx.pin.ModCache}},
	})
	pol, _, err := fx.env.installOnboardingPolicy(cfgRaw)
	if err != nil {
		t.Fatal(err)
	}
	ctx := activationTestContext(t)
	key := approvaltest.NewPasskey(approval.AlgEdDSA, 71)
	if err := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		return wr.EnrolPasskey(ctx,
			store.ApproverRow{Name: "mark-mac", Format: approval.FormatWebAuthn, PublicKey: key.Key().Canonical(), EnrolledAt: 900},
			store.PasskeyRow{Name: "mark-mac", CredentialID: key.CredentialID(), RPID: "localhost", Origin: "http://localhost:7644",
				Alg: approval.AlgEdDSA, AAGUID: make([]byte, 16), SignCount: 1},
		)
	}); err != nil {
		t.Fatal(err)
	}
	lock, err := runnerKernelLock(pol.Store + ".operator-runner.lock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close() })
	pf := &onboardingPublishFixture{
		onboardingPolicyFixture: fx, ctx: ctx, clock: &clock, pol: pol, key: key,
		owner: store.OperatorOwner{Nonce: "runner-a", Generation: 0}, lock: lock, counter: 1,
	}
	pf.beat(t, "runner-a")
	return pf
}

func (pf *onboardingPublishFixture) beat(t *testing.T, nonce string) store.OperatorOwner {
	t.Helper()
	cat, _ := json.Marshal(map[string]any{
		store.OperatorOnboardingCatalogueKey: store.OperatorOnboardingCapability{
			Kind:   approval.OnboardingProfilePropose,
			Policy: pf.pol.Digest,
		},
	})
	hb := store.OperatorHeartbeat{
		Owner:     store.OperatorOwner{Nonce: nonce},
		Protocol:  store.OperatorRunnerProtocol,
		Build:     pf.pol.Service.Build,
		Readiness: "start",
		SeenAt:    pf.clock.Load(),
		Catalogue: cat,
	}
	if err := runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
		gen, err := wr.PutOperatorHeartbeat(pf.ctx, hb)
		if err == nil {
			hb.Owner.Generation = gen
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pf.owner = hb.Owner
	return hb.Owner
}

func (pf *onboardingPublishFixture) prepareConfirmed(t *testing.T, project string) store.OnboardingActionRow {
	t.Helper()
	pf.seq++
	repoDir := filepath.Join(pf.root.Path, project)
	_ = os.MkdirAll(repoDir, 0700)
	_ = os.WriteFile(filepath.Join(repoDir, "go.mod"), []byte("module example.com/"+project+"\n\ngo 1.26\n"), 0600)
	id := fmt.Sprintf("oa-%032x", pf.seq)
	opID := fmt.Sprintf("%032x", pf.seq)
	if err := runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
		_, err := wr.RequestOnboardingDraft(pf.ctx, store.OnboardingRequest{
			ID: id, OperationID: opID, Kind: approval.OnboardingProfilePropose,
			Store: pf.pol.Store, DestinationID: pf.pol.ProfilesID,
			Target: project + ".proposed.json",
			Input:  []byte(fmt.Sprintf(`{"checkout":%q,"project":%q}`, repoDir, project)),
		}, pf.clock.Load())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var cur string
	for range 16 {
		_, err := pf.env.runOnboardingDraftTurn(pf.ctx, &cur, io.Discard)
		if err != nil {
			t.Fatalf("draft turn: %v", err)
		}
		if pf.readRow(t, id).State == "requested" {
			break
		}
	}
	row := pf.readRow(t, id)
	if row.State != "requested" {
		t.Fatalf("state=%q want requested", row.State)
	}
	pf.counter++
	digest := [32]byte(row.Digest.V)
	msgHash, err := approval.OnboardingActionMessageHash(digest, [32]byte(row.Challenge.V), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	assertion := pf.key.Assert("http://localhost:7644", "localhost", msgHash, pf.counter)
	var confirmed store.OnboardingActionRow
	if err := runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
		var cerr error
		confirmed, cerr = wr.ConfirmOnboarding(pf.ctx, store.OperatorCAS{ID: row.ID, Generation: row.Generation, Digest: digest}, assertion, pf.clock.Load())
		return cerr
	}); err != nil {
		t.Fatal(err)
	}
	return confirmed
}

func (pf *onboardingPublishFixture) readRow(t *testing.T, id string) store.OnboardingActionRow {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pf.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	row, err := ro.ReadOnboardingAction(pf.ctx, id, pf.clock.Load())
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func (pf *onboardingPublishFixture) readEffect(t *testing.T, id string) (store.OnboardingEffectRow, error) {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pf.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	return ro.ReadOnboardingEffect(pf.ctx, id)
}

func (pf *onboardingPublishFixture) passkeySignCount(t *testing.T) uint32 {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pf.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	_, pk, ok, err := ro.PasskeyByCredentialID(pf.ctx, pf.key.CredentialID())
	if err != nil || !ok {
		t.Fatalf("passkey lookup: ok=%t err=%v", ok, err)
	}
	return uint32(pk.SignCount)
}

func testOnboardingProposalRecheck(t *testing.T) {
	t.Run("positive_control", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "okproj")
		var gates []string
		hooks := &onboardingPublishHooks{
			beforeGate: func(g string) error {
				gates = append(gates, g)
				return nil
			},
		}
		if err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, hooks); err != nil {
			t.Fatalf("publish failed: %v", err)
		}
		wantGates := []string{"claim", "reserve", "create", "chmod", "write", "fsync_stage", "stage_pin", "link", "fsync_dir_link", "unlink_stage", "fsync_dir_clean"}
		if len(gates) != len(wantGates) {
			t.Fatalf("gates=%v, want %v", gates, wantGates)
		}
		got := pf.readRow(t, row.ID)
		if got.State != "succeeded" || got.Owner.Valid || !got.TerminalAt.Valid {
			t.Fatalf("final row: %+v", got)
		}
		eff, err := pf.readEffect(t, row.ID)
		if err != nil || eff.Phase != "observed" || !eff.StagingIno.Valid || eff.InstalledIno != eff.StagingIno {
			t.Fatalf("final effect: %+v (%v)", eff, err)
		}
		targetPath := filepath.Join(pf.profiles, "okproj.proposed.json")
		raw, err := os.ReadFile(targetPath)
		if err != nil || !bytes.Equal(raw, row.Artifact.V) {
			t.Fatalf("target bytes mismatch: %v", err)
		}
		st, err := os.Lstat(targetPath)
		if err != nil || st.Mode().Perm() != 0600 {
			t.Fatalf("target mode=%v err=%v", st.Mode(), err)
		}
		entries, _ := os.ReadDir(pf.profiles)
		if len(entries) != 1 || entries[0].Name() != "okproj.proposed.json" {
			t.Fatalf("unexpected entries in profiles dir: %v", entries)
		}
	})

	allGates := []string{"claim", "reserve", "create", "chmod", "write", "fsync_stage", "stage_pin", "link", "fsync_dir_link", "unlink_stage", "fsync_dir_clean"}
	modes := []string{"revoke", "expire", "owner", "drift"}

	for _, gate := range allGates {
		for _, mode := range modes {
			if mode == "owner" && gate == "claim" {
				continue // no owner exists before claim
			}
			t.Run(gate+"/"+mode, func(t *testing.T) {
				pf := newOnboardingPublishFixture(t)
				row := pf.prepareConfirmed(t, "gateproj")
				var linkCalled, unlinkCalled bool
				hooks := &onboardingPublishHooks{
					beforeGate: func(g string) error {
						if g != gate {
							return nil
						}
						switch mode {
						case "revoke":
							_ = runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
								return wr.RevokeApprover(pf.ctx, "mark-mac", pf.clock.Load())
							})
						case "expire":
							pf.clock.Store(row.ExpiresAt)
						case "owner":
							pf.beat(t, "foreign-runner")
						case "drift":
							if gate == "claim" || gate == "reserve" || gate == "link" {
								_ = os.WriteFile(filepath.Join(pf.root.Path, "gateproj", "go.mod"), []byte("module example.com/drifted\n\ngo 1.26\n"), 0600)
							} else {
								_ = os.Chmod(filepath.Join(filepath.Dir(pf.env.runnerPaths().Record), onboardingPolicyFile), 0644)
							}
						}
						return nil
					},
					fileOps: onboardingFileOps{
						linkat: func(od int, op string, nd int, np string, fl int) error {
							linkCalled = true
							return defaultOnboardingFileOps(onboardingFileOps{}).linkat(od, op, nd, np, fl)
						},
						unlinkat: func(d int, p string, fl int) error {
							unlinkCalled = true
							return defaultOnboardingFileOps(onboardingFileOps{}).unlinkat(d, p, fl)
						},
					},
				}
				err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, hooks)
				if err == nil {
					t.Fatalf("gate=%s mode=%s unexpectedly succeeded", gate, mode)
				}
				got := pf.readRow(t, row.ID)
				if got.State == "succeeded" {
					t.Fatalf("gate=%s mode=%s reported succeeded", gate, mode)
				}
				switch gate {
				case "claim":
					if _, eErr := pf.readEffect(t, row.ID); !errors.Is(eErr, store.ErrOperatorMissing) {
						t.Fatalf("claim refusal created effect: %v", eErr)
					}
					if entries, _ := os.ReadDir(pf.profiles); len(entries) != 0 {
						t.Fatalf("claim refusal wrote files: %v", entries)
					}
				case "reserve":
					if _, eErr := pf.readEffect(t, row.ID); !errors.Is(eErr, store.ErrOperatorMissing) {
						t.Fatalf("reserve refusal created effect: %v", eErr)
					}
					if entries, _ := os.ReadDir(pf.profiles); len(entries) != 0 {
						t.Fatalf("reserve refusal wrote files: %v", entries)
					}
					if mode == "expire" && got.State != "expired" {
						t.Fatalf("reserve expire state=%q, want expired", got.State)
					}
					if (mode == "revoke" || mode == "drift") && got.State != "failed" {
						t.Fatalf("reserve %s state=%q, want failed", mode, got.State)
					}
				case "create", "chmod", "write", "fsync_stage", "stage_pin", "link":
					if linkCalled {
						t.Fatalf("gate=%s mode=%s called linkat after refusal", gate, mode)
					}
					if got.State != "uncertain" {
						t.Fatalf("post-reserve gate=%s mode=%s state=%q, want uncertain", gate, mode, got.State)
					}
				case "fsync_dir_link", "unlink_stage":
					if unlinkCalled {
						t.Fatalf("gate=%s mode=%s called unlinkat after refusal", gate, mode)
					}
					if got.State != "uncertain" {
						t.Fatalf("post-link gate=%s mode=%s state=%q, want uncertain", gate, mode, got.State)
					}
				case "fsync_dir_clean":
					if got.State != "uncertain" {
						t.Fatalf("post-unlink gate=%s mode=%s state=%q, want uncertain", gate, mode, got.State)
					}
				}
			})
		}
	}
}
