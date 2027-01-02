package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

var onboardingProposalSubtests []struct {
	name string
	fn   func(*testing.T)
}

func TestOnboardingProposal(t *testing.T) {
	t.Run("recheck", testOnboardingProposalRecheck)
	for _, sub := range onboardingProposalSubtests {
		t.Run(sub.name, sub.fn)
	}
}

const (
	testOnboardingOrigin = "http://localhost:7644"
	testOnboardingRPID   = "localhost"
)

type onboardingPublishRig struct {
	*onboardingPolicyFixture
	ctx       context.Context
	clock     *atomic.Int64
	passkey   *approvaltest.Passkey
	nextCount uint32
	pol       onboardingValidatedPolicy
	polPath   string
	lock      *os.File
	owner     store.OperatorOwner
}

func newOnboardingPublishRig(t *testing.T) *onboardingPublishRig {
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
	pol, polPath, err := fx.env.installOnboardingPolicy(cfgRaw)
	if err != nil {
		t.Fatal(err)
	}
	ctx := activationTestContext(t)
	pk := approvaltest.NewPasskey(approval.AlgEdDSA, 71)
	key := pk.Key()
	if err := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		return wr.EnrolPasskey(ctx,
			store.ApproverRow{Name: "mark-mac", Format: approval.FormatWebAuthn, PublicKey: key.Canonical(), EnrolledAt: 900},
			store.PasskeyRow{Name: "mark-mac", RPID: testOnboardingRPID, Origin: testOnboardingOrigin, CredentialID: pk.CredentialID(), AAGUID: make([]byte, 16), Alg: key.Alg, SignCount: 1},
		)
	}); err != nil {
		t.Fatal(err)
	}

	src := operatorStartSource{presets: fx.presets, profiles: fx.profiles, clock: fx.env.terminal.now}
	fx.env.runnerProcesses = func() ([]worldProcess, error) { return []worldProcess{{os.Getpid(), "ailang-worldd"}}, nil }
	fx.env.operatorCatalogue = func(rc runnerConfig) []byte { return fx.env.readOperatorCatalogue(rc, src) }
	lock, err := runnerKernelLock(fx.config.Credentials + ".operator-runner.lock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close() })
	h := fx.heartbeat
	if err := fx.env.runnerTick(fx.config, &h); err != nil {
		t.Fatal(err)
	}
	fx.heartbeat = h
	return &onboardingPublishRig{
		onboardingPolicyFixture: fx,
		ctx:                     ctx,
		clock:                   &clock,
		passkey:                 pk,
		nextCount:               2,
		pol:                     pol,
		polPath:                 polPath,
		lock:                    lock,
		owner:                   h.Owner,
	}
}

func (r *onboardingPublishRig) beat(t *testing.T) store.OperatorOwner {
	t.Helper()
	h := r.heartbeat
	if err := r.env.runnerTick(r.config, &h); err != nil {
		t.Fatal(err)
	}
	r.heartbeat = h
	r.owner = h.Owner
	return h.Owner
}

func (r *onboardingPublishRig) replaceOwner(t *testing.T, nonce string) store.OperatorOwner {
	t.Helper()
	next := r.heartbeat
	next.Owner = store.OperatorOwner{Nonce: nonce}
	if err := r.env.runnerTick(r.config, &next); err != nil {
		t.Fatal(err)
	}
	return next.Owner
}

func (r *onboardingPublishRig) requestAndConfirm(t *testing.T, idx int, checkout, project string) store.OnboardingActionRow {
	t.Helper()
	var draft store.OnboardingActionRow
	if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) (err error) {
		draft, err = wr.RequestOnboardingDraft(r.ctx, store.OnboardingRequest{
			ID:            fmt.Sprintf("oa-%032x", idx),
			OperationID:   fmt.Sprintf("%032x", idx),
			Kind:          approval.OnboardingProfilePropose,
			Store:         r.pol.Store,
			DestinationID: r.pol.ProfilesID,
			Target:        project + ".proposed.json",
			Input:         []byte(fmt.Sprintf(`{"checkout":%q,"project":%q}`, checkout, project)),
		}, r.clock.Load())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	r.clock.Add(1)
	var cur string
	if did, err := r.env.runOnboardingDraftTurn(r.ctx, &cur, nil); err != nil || !did {
		t.Fatalf("freeze draft %s: did=%t err=%v", draft.ID, did, err)
	}
	frozen := r.readAction(t, draft.ID)
	if frozen.State != "requested" {
		t.Fatalf("expected requested, got %s", frozen.State)
	}
	r.clock.Add(1)
	assertion := r.signRow(t, frozen)
	var confirmed store.OnboardingActionRow
	if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) (err error) {
		confirmed, err = wr.ConfirmOnboarding(r.ctx, store.OperatorCAS{
			ID:         frozen.ID,
			Digest:     [32]byte(frozen.Digest.V),
			Generation: frozen.Generation,
		}, assertion, r.clock.Load())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	r.beat(t)
	return confirmed
}

func (r *onboardingPublishRig) signRow(t *testing.T, row store.OnboardingActionRow) []byte {
	t.Helper()
	h, err := approval.OnboardingActionMessageHash(sha256.Sum256(row.Envelope.V), [32]byte(row.Challenge.V), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	cnt := r.nextCount
	r.nextCount++
	return r.passkey.Assert(testOnboardingOrigin, testOnboardingRPID, h, cnt)
}

func (r *onboardingPublishRig) readAction(t *testing.T, id string) store.OnboardingActionRow {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	row, err := ro.ReadOnboardingAction(r.ctx, id, r.clock.Load())
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func (r *onboardingPublishRig) readEffect(t *testing.T, id string) (store.OnboardingEffectRow, int) {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	eff, n, err := ro.ReadOnboardingEffect(r.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return eff, n
}

func (r *onboardingPublishRig) passkeyCount(t *testing.T) int64 {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	_, p, ok, err := ro.PasskeyByCredentialID(r.ctx, r.passkey.CredentialID())
	if err != nil || !ok {
		t.Fatalf("passkey lookup: ok=%t err=%v", ok, err)
	}
	return p.SignCount
}

func testOnboardingProposalRecheck(t *testing.T) {
	// Positive baseline: valid confirmed action publishes exact reviewed LF bytes at 0600 once.
	t.Run("positive_and_flag_only_refusal", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		confirmed := r.requestAndConfirm(t, 1, r.repo, "fxnew")
		countBefore := r.passkeyCount(t)
		if err := r.env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); err != nil {
			t.Fatalf("positive publish: %v", err)
		}
		if gotCount := r.passkeyCount(t); gotCount != countBefore {
			t.Fatalf("recheck advanced passkey counter: %d -> %d", countBefore, gotCount)
		}
		row := r.readAction(t, confirmed.ID)
		eff, effN := r.readEffect(t, confirmed.ID)
		if row.State != "succeeded" || row.Owner.Valid || effN != 1 || eff.Phase != "observed" || !eff.HasStagingIno || !eff.HasInstalledIno || eff.StagingIno != eff.InstalledIno {
			t.Fatalf("bad row/effect after publish: row=%+v eff=%+v (%d)", row, eff, effN)
		}
		targetPath := filepath.Join(r.profiles, "fxnew.proposed.json")
		var st unix.Stat_t
		if err := unix.Lstat(targetPath, &st); err != nil || st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || st.Ino != eff.InstalledIno {
			t.Fatalf("installed stat mismatch: st=%+v err=%v wantIno=%d", st, err, eff.InstalledIno)
		}
		gotBytes, err := os.ReadFile(targetPath)
		if err != nil || !bytes.Equal(gotBytes, confirmed.Artifact.V) || !bytes.HasSuffix(gotBytes, []byte("\n")) {
			t.Fatalf("installed bytes mismatch: err=%v", err)
		}
		entries, _ := os.ReadDir(r.profiles)
		if len(entries) != 1 || entries[0].Name() != "fxnew.proposed.json" {
			t.Fatalf("unexpected profile dir entries: %v", entries)
		}

		// Flag-only dispatch refusal: SQL row marked confirmed with bad signature bytes refuses before reservation.
		repo2 := filepath.Join(r.root.Path, "repo2")
		_ = os.MkdirAll(repo2, 0700)
		_ = os.WriteFile(filepath.Join(repo2, "go.mod"), []byte("module example.com/repo2\n\ngo 1.26\n"), 0600)
		forged := r.requestAndConfirm(t, 2, repo2, "forged")
		badSig := bytes.Clone(forged.Assertion.V)
		badSig = bytes.Replace(badSig, []byte(`"type":"public-key"`), []byte(`"type":"public-key"`), 1)
		credSQL(t, r.pol.Store, fmt.Sprintf("UPDATE onboarding_actions SET assertion = x'7b7d' WHERE id = '%s'", forged.ID))
		if err := r.env.publishOnboardingProfile(r.ctx, forged.ID, r.owner); err == nil {
			t.Fatal("flag-only forged assertion published")
		}
		fRow := r.readAction(t, forged.ID)
		_, fEffN := r.readEffect(t, forged.ID)
		if fRow.State != "failed" || fEffN != 0 {
			t.Fatalf("forged pre-reserve state=%s effects=%d, want failed and 0", fRow.State, fEffN)
		}
		if _, err := os.Lstat(filepath.Join(r.profiles, "forged.proposed.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("forged proposal created target: %v", err)
		}
	})

	// Every post-claim gate boundary must recheck passkey revocation, expiry, owner replacement and host/service drift,
	// stopping that step's mutation immediately (kills D1.1 omitted gate call and D1.2 ignored owner/service change).
	allGates := []onboardingPublishGate{
		gateBeforeReserve,
		gateBeforeCreate,
		gateBeforeChmod,
		gateBeforeWrite,
		gateBeforeSyncStage,
		gateBeforePinStage,
		gateBeforeLink,
		gateBeforeSyncLink,
		gateBeforeCleanup,
		gateBeforeSyncClean,
		gateBeforeObserve,
	}

	shared := newOnboardingPublishRig(t)
	origGomod, err := os.ReadFile(filepath.Join(shared.repo, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	origBuild := shared.health.Build.ExecutableSHA256
	resetShared := func(st *testing.T, actionID string) {
		st.Helper()
		_ = os.WriteFile(filepath.Join(shared.repo, "go.mod"), origGomod, 0600)
		shared.health.Build.ExecutableSHA256 = origBuild
		shared.health.ExecProfiles = nil
		shared.health.ExecProfilesExcluded = nil
		if entries, err := os.ReadDir(shared.profiles); err == nil {
			for _, e := range entries {
				_ = os.Remove(filepath.Join(shared.profiles, e.Name()))
			}
		}
		credSQL(st, shared.pol.Store, fmt.Sprintf("UPDATE approvers SET revoked_at = NULL WHERE name = 'mark-mac'; DELETE FROM onboarding_effects WHERE action_id = '%s'; DELETE FROM onboarding_actions WHERE id = '%s'", actionID, actionID))
		shared.heartbeat.Owner = store.OperatorOwner{Nonce: fmt.Sprintf("reset-owner-%s", actionID)}
		shared.beat(st)
	}

	seq := 100
	for _, gate := range allGates {
		for _, mode := range []string{"revoke", "expire", "owner", "service", "marker"} {
			if mode != "revoke" && gate != gateBeforeReserve && gate != gateBeforeLink && gate != gateBeforeObserve {
				continue
			}
			seq++
			idx := seq
			t.Run(string(gate)+"/"+mode, func(t *testing.T) {
				proj := fmt.Sprintf("g%d", idx)
				confirmed := shared.requestAndConfirm(t, idx, shared.repo, proj)
				defer resetShared(t, confirmed.ID)
				startOwner := shared.owner
				var stepCalls atomic.Int32
				env := shared.env
				env.onboardingOps = &onboardingFileOps{
					openat: func(dirfd int, path string, flags int, perm uint32) (int, error) {
						if gate == gateBeforeCreate {
							stepCalls.Add(1)
						}
						return unix.Openat(dirfd, path, flags, perm)
					},
					fchmod: func(fd int, perm uint32) error {
						if gate == gateBeforeChmod {
							stepCalls.Add(1)
						}
						return unix.Fchmod(fd, perm)
					},
					write: func(f *os.File, b []byte) (int, error) {
						if gate == gateBeforeWrite {
							stepCalls.Add(1)
						}
						return f.Write(b)
					},
					fsyncFile: func(fd int) error {
						if gate == gateBeforeSyncStage {
							stepCalls.Add(1)
						}
						return unix.Fsync(fd)
					},
					linkat: func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
						if gate == gateBeforeLink {
							stepCalls.Add(1)
						}
						return unix.Linkat(olddirfd, oldpath, newdirfd, newpath, flags)
					},
					fsyncDir: func(fd int) error {
						if gate == gateBeforeSyncLink || gate == gateBeforeSyncClean {
							stepCalls.Add(1)
						}
						return unix.Fsync(fd)
					},
					unlinkat: func(dirfd int, path string, flags int) error {
						if gate == gateBeforeCleanup {
							stepCalls.Add(1)
						}
						return unix.Unlinkat(dirfd, path, flags)
					},
				}
				fired := false
				savedClock := shared.clock.Load()
				env.onboardingBeforeGate = func(g onboardingPublishGate) error {
					if g != gate || fired {
						return nil
					}
					fired = true
					stepCalls.Store(0)
					switch mode {
					case "revoke":
						shared.clock.Add(1)
						return runnerWrite(shared.pol.Store, func(wr *store.Credentials) error {
							return wr.RevokeApprover(shared.ctx, "mark-mac", shared.clock.Load())
						})
					case "expire":
						shared.clock.Store(confirmed.ExpiresAt)
					case "owner":
						shared.replaceOwner(t, fmt.Sprintf("foreign-%d", idx))
					case "service":
						shared.health.Build.ExecutableSHA256 = "sha256:" + fmt.Sprintf("%064x", 0xff)
					case "marker":
						return os.WriteFile(filepath.Join(shared.repo, "go.mod"), []byte("module example.com/drifted\n\ngo 1.26\n"), 0600)
					}
					return nil
				}

				err := env.publishOnboardingProfile(shared.ctx, confirmed.ID, startOwner)
				if err == nil || !fired {
					t.Fatalf("gate %s mode %s did not refuse: fired=%t err=%v", gate, mode, fired, err)
				}
				if stepCalls.Load() != 0 {
					t.Fatalf("gate %s mode %s executed guarded syscall (%d times) after loss", gate, mode, stepCalls.Load())
				}
				after := shared.readAction(t, confirmed.ID)
				eff, effN := shared.readEffect(t, confirmed.ID)
				if mode == "expire" {
					shared.clock.Store(savedClock + 2)
				}
				if gate == gateBeforeReserve {
					if effN != 0 {
						t.Fatalf("pre-reserve refusal reserved an effect: %+v", eff)
					}
					switch mode {
					case "expire":
						if after.State != "expired" {
							t.Fatalf("pre-reserve expire state=%s, want expired", after.State)
						}
					case "revoke", "marker":
						if after.State != "failed" {
							t.Fatalf("pre-reserve refusal (%s) state=%s, want failed", mode, after.State)
						}
					case "owner", "service":
						if after.State != "claimed" {
							t.Fatalf("pre-reserve %s loss state=%s, want claimed", mode, after.State)
						}
					}
				} else {
					if effN != 1 || eff.Phase != "reserved" || eff.HasInstalledIno {
						t.Fatalf("post-reserve %s/%s corrupted effect: n=%d eff=%+v", gate, mode, effN, eff)
					}
					if gate == gateBeforePinStage && eff.HasStagingIno {
						t.Fatalf("pin_stage gate wrote staging_ino after loss: %+v", eff)
					}
					if mode == "owner" {
						if after.State != "running" && after.State != "uncertain" {
							t.Fatalf("post-reserve owner replacement state=%s", after.State)
						}
					} else if after.State != "uncertain" {
						t.Fatalf("post-reserve %s/%s state=%s, want uncertain", gate, mode, after.State)
					}
				}
			})
		}
	}

	// Link-boundary health and competing-name checks (loaded, excluded, active name, proposed name, case alias).
	for _, kind := range []string{"loaded", "excluded", "active_file", "proposed_link", "case_alias"} {
		seq++
		idx := seq
		t.Run("link_boundary/"+kind, func(t *testing.T) {
			confirmed := shared.requestAndConfirm(t, idx, shared.repo, "linkchk")
			defer resetShared(t, confirmed.ID)
			env := shared.env
			env.onboardingBeforeGate = func(g onboardingPublishGate) error {
				if g != gateBeforeLink {
					return nil
				}
				switch kind {
				case "loaded":
					shared.health.ExecProfiles = []daemon.HealthExecProfile{{Project: "linkchk", File: "linkchk.json"}}
				case "excluded":
					shared.health.ExecProfilesExcluded = []daemon.HealthExecExclusion{{File: "linkchk.json", Reason: "bad"}}
				case "active_file":
					return os.WriteFile(filepath.Join(shared.profiles, "linkchk.json"), []byte("{}\n"), 0600)
				case "proposed_link":
					return os.Symlink("/nonexistent", filepath.Join(shared.profiles, "linkchk.proposed.json"))
				case "case_alias":
					return os.WriteFile(filepath.Join(shared.profiles, "LINKCHK.proposed.json"), []byte("{}\n"), 0600)
				}
				return nil
			}
			if err := env.publishOnboardingProfile(shared.ctx, confirmed.ID, shared.owner); err == nil {
				t.Fatalf("link boundary %s succeeded", kind)
			}
			if got := shared.readAction(t, confirmed.ID); got.State != "uncertain" {
				t.Fatalf("link boundary %s state=%s, want uncertain", kind, got.State)
			}
		})
	}
}
