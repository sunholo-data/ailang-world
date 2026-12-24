package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

var onboardingProposalSubtests []struct {
	name string
	fn   func(*testing.T)
}

func TestOnboardingProposal(t *testing.T) {
	for _, st := range onboardingProposalSubtests {
		t.Run(st.name, st.fn)
	}
}

func init() {
	onboardingProposalSubtests = append(onboardingProposalSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"recheck", testOnboardingProposalRecheck})
}

type onboardingPublishRig struct {
	fx         *onboardingPolicyFixture
	pol        onboardingValidatedPolicy
	policyPath string
	lock       *os.File
	hb         store.OperatorHeartbeat
	passkey    *approvaltest.Passkey
	signCount  uint32
	clock      *atomic.Int64
	healthMod  func(*daemon.HealthResponse)
	nextIdx    int
}

const (
	onboardingTestOrigin = "http://127.0.0.1:7644"
	onboardingTestRPID   = "127.0.0.1"
	onboardingTestSigner = "mark-mac"
)

func newOnboardingPublishRig(t *testing.T) *onboardingPublishRig {
	t.Helper()
	fx := newOnboardingPolicyFixture(t, true)
	fx.mustInstall(t)
	_ = os.Chmod(filepath.Dir(fx.env.runnerPaths().Record), 0700)
	clock := new(atomic.Int64)
	clock.Store(1000)
	fx.env.terminal.now = clock.Load
	rig := &onboardingPublishRig{
		fx: fx, passkey: approvaltest.NewPasskey(approval.AlgEdDSA, 79), signCount: 1, clock: clock,
	}
	origTr := fx.env.client.Transport
	fx.env.client = &http.Client{
		Timeout: fx.env.client.Timeout,
		Transport: serviceTransport(func(req *http.Request) (*http.Response, error) {
			res, err := origTr.RoundTrip(req)
			if err != nil || rig.healthMod == nil || req.URL.Path != "/v1/health" {
				return res, err
			}
			defer res.Body.Close()
			var h daemon.HealthResponse
			_ = json.NewDecoder(res.Body).Decode(&h)
			rig.healthMod(&h)
			raw, _ := json.Marshal(h)
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(raw))}, nil
		}),
	}
	cfgRaw, _ := json.Marshal(onboardingInstallConfig{
		Schema: onboardingConfigSchema,
		Roots:  []onboardingRootSpec{{Name: "code", Path: fx.root.Path}},
		Go:     []onboardingGoSpec{{Version: fx.pin.Version, Goroot: fx.pin.Goroot, ModCache: fx.pin.ModCache}},
	})
	pol, polPath, err := fx.env.installOnboardingPolicy(cfgRaw)
	if err != nil {
		t.Fatal(err)
	}
	rig.pol, rig.policyPath = pol, polPath
	lock, err := runnerKernelLock(pol.Store + ".operator-runner.lock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close() })
	rig.lock = lock
	ctx := activationTestContext(t)
	key := rig.passkey.Key()
	if err := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		return wr.EnrolPasskey(ctx,
			store.ApproverRow{Name: onboardingTestSigner, Format: approval.FormatWebAuthn, PublicKey: key.Canonical(), EnrolledAt: 900},
			store.PasskeyRow{Name: onboardingTestSigner, RPID: onboardingTestRPID, Origin: onboardingTestOrigin, CredentialID: rig.passkey.CredentialID(), AAGUID: make([]byte, 16), Alg: key.Alg, SignCount: 1},
		)
	}); err != nil {
		t.Fatal(err)
	}
	src := operatorStartSource{presets: fx.presets, profiles: fx.profiles, clock: fx.env.terminal.now}
	fx.env.operatorCatalogue = func(runnerConfig) []byte { return fx.env.readOperatorCatalogue(fx.config, src) }
	rig.hb = fx.heartbeat
	rig.beat(t)
	return rig
}

func (r *onboardingPublishRig) beat(t *testing.T) {
	t.Helper()
	if err := r.fx.env.runnerTick(r.fx.config, &r.hb); err != nil {
		t.Fatal(err)
	}
}

func (r *onboardingPublishRig) readRow(t *testing.T, id string) store.OnboardingActionRow {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	row, err := ro.ReadOnboardingAction(activationTestContext(t), id, r.clock.Load())
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func (r *onboardingPublishRig) readEffect(t *testing.T, id string) (store.OnboardingEffectRow, bool) {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	eff, ok, err := ro.ReadOnboardingEffect(activationTestContext(t), id)
	if err != nil {
		t.Fatal(err)
	}
	return eff, ok
}

func (r *onboardingPublishRig) prepareConfirmed(t *testing.T, project string) store.OnboardingActionRow {
	t.Helper()
	r.nextIdx++
	idx := r.nextIdx
	ctx := activationTestContext(t)
	if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
		_, err := wr.RequestOnboardingDraft(ctx, store.OnboardingRequest{
			ID: fmt.Sprintf("oa-%032x", idx), OperationID: fmt.Sprintf("%032x", idx),
			Kind: approval.OnboardingProfilePropose, Store: r.pol.Store, DestinationID: r.pol.ProfilesID,
			Target: project + ".proposed.json",
			Input:  []byte(fmt.Sprintf(`{"checkout":%q,"project":%q}`, r.fx.repo, project)),
		}, r.clock.Load())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var cursor string
	if did, err := r.fx.env.runOnboardingDraftTurn(ctx, &cursor, nil); err != nil || !did {
		t.Fatalf("draft turn: did=%t err=%v", did, err)
	}
	reqRow := r.readRow(t, fmt.Sprintf("oa-%032x", idx))
	r.signCount++
	msgHash, err := approval.OnboardingActionMessageHash(sha256.Sum256(reqRow.Envelope.V), [32]byte(reqRow.Challenge.V), reqRow.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	rawAssert := r.passkey.Assert(onboardingTestOrigin, onboardingTestRPID, msgHash, r.signCount)
	var confirmed store.OnboardingActionRow
	if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) (cerr error) {
		confirmed, cerr = wr.ConfirmOnboarding(ctx, store.OperatorCAS{
			ID: reqRow.ID, Generation: reqRow.Generation, Digest: [32]byte(reqRow.Digest.V),
		}, rawAssert, r.clock.Load())
		return cerr
	}); err != nil {
		t.Fatal(err)
	}
	r.beat(t)
	return confirmed
}

func testOnboardingProposalRecheck(t *testing.T) {
	ctx := activationTestContext(t)
	// Positive control: uninterrupted publish succeeds and loader ignores *.proposed.json.
	rig := newOnboardingPublishRig(t)
	okRow := rig.prepareConfirmed(t, "goodproj")
	var seenGates []string
	if err := rig.fx.env.publishOnboardingProposal(ctx, okRow, rig.hb.Owner, rig.lock, nil, func(b string) error {
		seenGates = append(seenGates, b)
		return nil
	}); err != nil {
		t.Fatalf("positive publish failed: %v", err)
	}
	wantGates := []string{"claim", "reserve", "stage-open", "stage-chmod", "stage-write", "stage-sync", "stage-pin", "link", "dir-sync-1", "stage-unlink", "dir-sync-2", "receipt"}
	if !slices.Equal(seenGates, wantGates) {
		t.Fatalf("gates = %v, want %v", seenGates, wantGates)
	}
	got := rig.readRow(t, okRow.ID)
	eff, hasEff := rig.readEffect(t, okRow.ID)
	outBytes, rErr := os.ReadFile(filepath.Join(rig.fx.profiles, "goodproj.proposed.json"))
	if rErr != nil || got.State != "succeeded" || !hasEff || eff.Phase != "observed" || !eff.HasInstalledIno ||
		eff.InstalledIno != eff.StagingIno || !bytes.Equal(outBytes, okRow.Artifact.V) {
		t.Fatalf("published state=%s eff=%+v err=%v", got.State, eff, rErr)
	}
	parsed, lErr := broker.ParseExecProfile(outBytes)
	if lErr != nil || parsed.Project != "goodproj" {
		t.Fatalf("published profile failed parse: parsed=%+v err=%v", parsed, lErr)
	}
	if _, statAct := os.Lstat(filepath.Join(rig.fx.profiles, "goodproj.json")); !os.IsNotExist(statAct) {
		t.Fatalf("active profile must not exist: %v", statAct)
	}

	// Revocation at EVERY boundary (kills D1.1: omitting RecheckOnboardingAction at any single boundary).
	recheckGates := []string{"reserve", "stage-open", "stage-chmod", "stage-write", "stage-sync", "stage-pin", "link", "dir-sync-1", "stage-unlink", "dir-sync-2"}
	for i, targetGate := range recheckGates {
		t.Run("revoke-at-"+targetGate, func(t *testing.T) {
			r := newOnboardingPublishRig(t)
			proj := fmt.Sprintf("rev%d", i)
			row := r.prepareConfirmed(t, proj)
			var afterTarget []string
			hit := false
			err := r.fx.env.publishOnboardingProposal(ctx, row, r.hb.Owner, r.lock, nil, func(b string) error {
				if hit {
					afterTarget = append(afterTarget, b)
				}
				if b == targetGate {
					hit = true
					return runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
						return wr.RevokeApprover(ctx, onboardingTestSigner, r.clock.Load())
					})
				}
				return nil
			})
			if err == nil || len(afterTarget) != 0 {
				t.Fatalf("revoke at %s: err=%v, ran later gates=%v", targetGate, err, afterTarget)
			}
			after := r.readRow(t, row.ID)
			effRow, has := r.readEffect(t, row.ID)
			if targetGate == "reserve" {
				if after.State != "failed" || has {
					t.Fatalf("pre-reserve revocation: state=%s hasEffect=%t", after.State, has)
				}
			} else if after.State != "uncertain" || !has || effRow.Phase != "reserved" {
				t.Fatalf("post-reserve revocation at %s: state=%s eff=%+v", targetGate, after.State, effRow)
			}
		})
	}

	// Expiry, owner replacement, service/policy drift, checkout/marker drift, and health/name collision (kills D1.2).
	faults := []struct {
		name, gate, wantState string
		mutate                func(t *testing.T, r *onboardingPublishRig, row store.OnboardingActionRow)
	}{
		{"expire-pre-reserve", "reserve", "expired", func(_ *testing.T, r *onboardingPublishRig, row store.OnboardingActionRow) {
			r.clock.Store(row.ExpiresAt)
		}},
		{"expire-at-link", "link", "uncertain", func(_ *testing.T, r *onboardingPublishRig, row store.OnboardingActionRow) {
			r.clock.Store(row.ExpiresAt)
		}},
		{"owner-replaced", "stage-write", "uncertain", func(t *testing.T, r *onboardingPublishRig, _ store.OnboardingActionRow) {
			other := r.hb
			other.Owner = store.OperatorOwner{Nonce: "foreign-runner"}
			other.SeenAt = r.clock.Load()
			if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
				_, err := wr.PutOperatorHeartbeat(ctx, other)
				return err
			}); err != nil {
				t.Fatal(err)
			}
		}},
		{"service-record-drift", "stage-pin", "uncertain", func(t *testing.T, r *onboardingPublishRig, _ store.OnboardingActionRow) {
			raw, _ := os.ReadFile(r.fx.env.paths.Record)
			_ = os.WriteFile(r.fx.env.paths.Record, append(raw, '\n'), 0600)
		}},
		{"policy-mode-drift", "stage-open", "uncertain", func(_ *testing.T, r *onboardingPublishRig, _ store.OnboardingActionRow) {
			_ = os.Chmod(r.policyPath, 0644)
		}},
		{"marker-drift-at-link", "link", "uncertain", func(_ *testing.T, r *onboardingPublishRig, _ store.OnboardingActionRow) {
			_ = os.WriteFile(filepath.Join(r.fx.repo, "go.mod"), []byte("module example.com/changed\n\ngo 1.26\n"), 0600)
		}},
		{"health-loaded-at-link", "link", "uncertain", func(_ *testing.T, r *onboardingPublishRig, _ store.OnboardingActionRow) {
			r.healthMod = func(h *daemon.HealthResponse) {
				h.ExecProfiles = append(h.ExecProfiles, daemon.HealthExecProfile{Project: "healthloaded", File: "healthloaded.json"})
			}
		}},
		{"active-name-at-link", "link", "uncertain", func(_ *testing.T, r *onboardingPublishRig, _ store.OnboardingActionRow) {
			_ = os.WriteFile(filepath.Join(r.fx.profiles, "activename.json"), []byte("{}\n"), 0600)
		}},
	}
	for _, tc := range faults {
		t.Run(tc.name, func(t *testing.T) {
			r := newOnboardingPublishRig(t)
			proj := "fxproj"
			if tc.name == "health-loaded-at-link" {
				proj = "healthloaded"
			} else if tc.name == "active-name-at-link" {
				proj = "activename"
			}
			row := r.prepareConfirmed(t, proj)
			var later []string
			fired := false
			err := r.fx.env.publishOnboardingProposal(ctx, row, r.hb.Owner, r.lock, nil, func(b string) error {
				if fired {
					later = append(later, b)
				}
				if b == tc.gate {
					fired = true
					tc.mutate(t, r, row)
				}
				return nil
			})
			if err == nil || len(later) != 0 {
				t.Fatalf("%s: err=%v later=%v", tc.name, err, later)
			}
			if got := r.readRow(t, row.ID); got.State != tc.wantState {
				t.Fatalf("%s: state=%s, want %s", tc.name, got.State, tc.wantState)
			}
			if _, statErr := os.Lstat(filepath.Join(r.fx.profiles, proj+".proposed.json")); !os.IsNotExist(statErr) {
				t.Fatalf("%s: target unexpectedly created (%v)", tc.name, statErr)
			}
		})
	}

	// Stored passkey counter regressed/zeroed after confirmation must refuse at publish recheck before any file effect.
	t.Run("zero-counter-refused", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		confRow := r.prepareConfirmed(t, "zerocnt")
		rawDB, err := sql.Open("sqlite", runnerDB(r.pol.Store))
		if err != nil {
			t.Fatal(err)
		}
		defer rawDB.Close()
		if _, err := rawDB.ExecContext(ctx, "UPDATE webauthn_credentials SET sign_count = 0 WHERE name = ?", onboardingTestSigner); err != nil {
			t.Fatal(err)
		}
		if err := r.fx.env.publishOnboardingProposal(ctx, confRow, r.hb.Owner, r.lock, nil, nil); err == nil {
			t.Fatal("zeroed stored counter unexpectedly published")
		}
		_, has := r.readEffect(t, confRow.ID)
		if got := r.readRow(t, confRow.ID); got.State != "failed" || has {
			t.Fatalf("zero-counter state=%s hasEffect=%t, want failed & false", got.State, has)
		}
	})
}
