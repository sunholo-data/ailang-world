package main

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

type hookRandReader struct {
	before func()
}

func (h hookRandReader) Read(p []byte) (int, error) {
	if h.before != nil {
		h.before()
	}
	return rand.Read(p)
}

func TestOnboardingDraftTurn(t *testing.T) {
	fx := newOnboardingPolicyFixture(t, true)
	fx.mustInstall(t)
	_ = os.Chmod(filepath.Dir(fx.env.runnerPaths().Record), 0700)
	var clockNow atomic.Int64
	clockNow.Store(1000)
	fx.env.terminal.now = clockNow.Load
	repo2, badRepo := filepath.Join(fx.root.Path, "repo2"), filepath.Join(fx.root.Path, "badrepo")
	_ = os.MkdirAll(repo2, 0700)
	_ = os.WriteFile(filepath.Join(repo2, "go.mod"), []byte("module example.com/repo2\n\ngo 1.26\n"), 0600)
	_ = os.MkdirAll(badRepo, 0700)

	cfgRaw, _ := json.Marshal(onboardingInstallConfig{Schema: onboardingConfigSchema, Roots: []onboardingRootSpec{{Name: "code", Path: fx.root.Path}}, Go: []onboardingGoSpec{{Version: fx.pin.Version, Goroot: fx.pin.Goroot, ModCache: fx.pin.ModCache}}})
	pol, _, err := fx.env.installOnboardingPolicy(cfgRaw)
	if err != nil {
		t.Fatal(err)
	}
	ctx := activationTestContext(t)
	checkEmpty := func() {
		for _, dir := range []string{fx.profiles, fx.presets} {
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
				t.Fatalf("dir %s not empty: %v (%v)", dir, entries, err)
			}
		}
	}
	enqueue := func(idx int, checkout, project string) (row store.OnboardingActionRow) {
		if err := runnerWrite(pol.Store, func(wr *store.Credentials) (rerr error) {
			row, rerr = wr.RequestOnboardingDraft(ctx, store.OnboardingRequest{
				ID: fmt.Sprintf("oa-%032x", idx), OperationID: fmt.Sprintf("%032x", idx),
				Kind: approval.OnboardingProfilePropose, Store: pol.Store, DestinationID: pol.ProfilesID,
				Target: project + ".proposed.json", Input: []byte(fmt.Sprintf(`{"checkout":%q,"project":%q}`, checkout, project)),
			}, clockNow.Load())
			return rerr
		}); err != nil {
			t.Fatal(err)
		}
		return row
	}
	readRow := func(id string) store.OnboardingActionRow {
		ro, err := store.OpenCredentialsReadOnly(runnerDB(pol.Store))
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		row, err := ro.ReadOnboardingAction(ctx, id, clockNow.Load())
		if err != nil {
			t.Fatal(err)
		}
		return row
	}

	d1, d2 := enqueue(1, fx.repo, "app1"), enqueue(2, repo2, "app2")
	var cursor string
	var logBuf bytes.Buffer
	for i, tc := range []struct {
		id, repo, proj string
	}{{d1.ID, fx.repo, "app1"}, {d2.ID, repo2, "app2"}} {
		if did, err := fx.env.runOnboardingDraftTurn(ctx, &cursor, &logBuf); err != nil || !did {
			t.Fatalf("turn %d: did=%t err=%v", i, did, err)
		}
		got := readRow(tc.id)
		wantBytes, err := previewGoProposal(newPreviewCheck(), tc.repo, tc.proj, pinnedGo{fx.pin.Goroot, fx.pin.ModCache, fx.pin.Version})
		if err != nil || got.State != "requested" || got.Generation != 2 || !bytes.Equal(got.Artifact.V, wantBytes) ||
			len(got.Challenge.V) != 32 || bytes.Equal(got.Challenge.V, make([]byte, 32)) {
			t.Fatalf("turn %d bad frozen row: state=%s gen=%d err=%v", i, got.State, got.Generation, err)
		}
		if _, err := approval.DecodeOnboardingAction(got.Envelope.V); err != nil {
			t.Fatal(err)
		}
	}
	if bytes.Equal(readRow(d1.ID).Challenge.V, readRow(d2.ID).Challenge.V) {
		t.Fatal("distinct drafts received identical challenges")
	}
	if did, err := fx.env.runOnboardingDraftTurn(ctx, &cursor, &logBuf); err != nil || did {
		t.Fatalf("idle turn: did=%t err=%v", did, err)
	}
	checkEmpty()
	rawDBConn, _ := sql.Open("sqlite", runnerDB(pol.Store))
	defer rawDBConn.Close()
	var effects int
	if err := rawDBConn.QueryRowContext(ctx, "SELECT count(*) FROM onboarding_effects").Scan(&effects); err != nil || effects != 0 {
		t.Fatalf("effects before confirmation: %d (%v)", effects, err)
	}
	dBad := enqueue(3, badRepo, "broken")
	logBuf.Reset()
	if did, err := fx.env.runOnboardingDraftTurn(ctx, &cursor, &logBuf); err != nil || !did {
		t.Fatalf("refused draft turn: did=%t err=%v", did, err)
	}
	if got := readRow(dBad.ID); got.State != "failed" || !strings.Contains(logBuf.String(), dBad.ID) || !strings.Contains(logBuf.String(), "go.mod") {
		t.Fatalf("failed draft mismatch: state=%s log=%q", got.State, logBuf.String())
	}
	dStale := enqueue(4, fx.repo, "staleapp")
	did, err := fx.env.runOnboardingDraftTurnWithRand(ctx, &cursor, &logBuf, hookRandReader{before: func() {
		_ = runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.CancelOnboarding(ctx, dStale.ID, dStale.Generation, clockNow.Load())
		})
	}})
	if got := readRow(dStale.ID); err != nil || did || got.State != "cancelled" || got.Artifact.Valid {
		t.Fatalf("stale/cancelled draft froze: did=%t err=%v row=%+v", did, err, got)
	}
	for round := range 8 {
		clockNow.Store(2000 + int64(round*1000))
		dRace := enqueue(10+round, fx.repo, fmt.Sprintf("race%d", round))
		var wg sync.WaitGroup
		start := make(chan struct{})
		var turnErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			var cur string
			_, turnErr = fx.env.runOnboardingDraftTurn(ctx, &cur, nil)
		}()
		go func() {
			defer wg.Done()
			<-start
			clockNow.Store(dRace.ExpiresAt)
		}()
		close(start)
		wg.Wait()
		if got := readRow(dRace.ID); turnErr != nil || (got.State != "requested" && got.State != "expired") {
			t.Fatalf("race %d: err=%v state=%q", round, turnErr, got.State)
		}
		checkEmpty()
	}
}
