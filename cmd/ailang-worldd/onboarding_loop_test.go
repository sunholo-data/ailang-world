package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

func init() {
	onboardingProposalSubtests = append(onboardingProposalSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"once", testOnboardingProposalOnce})
}

func runOneLoopTick(t *testing.T, env serviceEnv, cfg runnerConfig, h store.OperatorHeartbeat, src operatorStartSource, lock *os.File) int {
	t.Helper()
	ticks := make(chan time.Time)
	close(ticks)
	return env.runOperatorPreparationLoop(io.Discard, cfg, h, src, nil, ticks, lock)
}

func testOnboardingProposalOnce(t *testing.T) {
	r := newOnboardingPublishRig(t)
	src := operatorStartSource{presets: r.presets, profiles: r.profiles, clock: r.env.terminal.now}
	clean := func(st *testing.T, actionID string) {
		st.Helper()
		if entries, err := os.ReadDir(r.profiles); err == nil {
			for _, e := range entries {
				_ = os.Remove(filepath.Join(r.profiles, e.Name()))
			}
		}
		if actionID != "" {
			credSQL(st, r.pol.Store, fmt.Sprintf("DELETE FROM onboarding_effects WHERE action_id = '%s'; DELETE FROM onboarding_actions WHERE id = '%s'", actionID, actionID))
		}
		r.heartbeat.Owner = store.OperatorOwner{Nonce: fmt.Sprintf("loop-clean-%s", actionID)}
		r.beat(st)
	}

	t.Run("default_off_and_stop_drain", func(t *testing.T) {
		confirmed := r.requestAndConfirm(t, 801, r.repo, "offproj")
		defer clean(t, confirmed.ID)

		offEnv := r.env
		offEnv.onboardingEnabled = false
		if rc := runOneLoopTick(t, offEnv, r.config, r.heartbeat, src, r.lock); rc != exitOK {
			t.Fatalf("off loop rc=%d", rc)
		}
		if got := r.readAction(t, confirmed.ID); got.State != "confirmed" {
			t.Fatalf("default-off loop touched confirmed row: %s", got.State)
		}

		onEnv := r.env
		onEnv.onboardingEnabled = true
		stops := make(chan os.Signal, 1)
		stops <- syscall.SIGTERM
		ticks := make(chan time.Time)
		close(ticks)
		if rc := onEnv.runOperatorPreparationLoop(io.Discard, r.config, r.heartbeat, src, stops, ticks, r.lock); rc != exitOK {
			t.Fatalf("draining loop rc=%d", rc)
		}
		if got := r.readAction(t, confirmed.ID); got.State != "confirmed" {
			t.Fatalf("draining loop touched confirmed row: %s", got.State)
		}
	})
	testOnboardingProposalOnceSubcases(t, r, src, clean)
}

func testOnboardingProposalOnceSubcases(t *testing.T, r *onboardingPublishRig, src operatorStartSource, clean func(*testing.T, string)) {
	t.Run("double_taps_lost_replies_v4_alongside_exact_once", func(t *testing.T) {
		id := fmt.Sprintf("oa-%032x", 810)
		opID := fmt.Sprintf("%032x", 810)
		defer clean(t, id)

		v4ID := fmt.Sprintf("oa-%032x", 811)
		v4Op := fmt.Sprintf("%032x", 811)
		defer credSQL(t, r.pol.Store, fmt.Sprintf("DELETE FROM operator_action_steps WHERE action_id = '%s'; DELETE FROM operator_actions WHERE id = '%s'", v4ID, v4ID))
		v4 := approval.OperatorAction{
			Schema: approval.OperatorActionSchema, ID: v4ID, Kind: "start", Episode: "ep811",
			Store: r.pol.Store, Review: "review", Task: "v4 alongside",
			Options:    approval.OperatorOptions{Preset: "sol", Headless: true},
			Resolution: []approval.OperatorResolved{{Name: "agent", Value: "codex"}},
		}
		v4.Argv = approval.OperatorArgv(v4.Kind, v4.Episode, v4.Options)
		now := r.clock.Load()
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
			_, err := wr.RequestOperatorAction(r.ctx, store.OperatorRequest{
				Action: v4, OperationID: v4Op, CreatedAt: now, ExpiresAt: now + 600,
			}, now)
			return err
		}); err != nil {
			t.Fatal(err)
		}

		req := store.OnboardingRequest{
			ID: id, OperationID: opID, Kind: approval.OnboardingProfilePropose,
			Store: r.pol.Store, DestinationID: r.pol.ProfilesID,
			Target: "onceapp.proposed.json",
			Input:  []byte(fmt.Sprintf(`{"checkout":%q,"project":"onceapp"}`, r.repo)),
		}
		var d1, d2 store.OnboardingActionRow
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) (err error) {
			d1, err = wr.RequestOnboardingDraft(r.ctx, req, r.clock.Load())
			return err
		}); err != nil {
			t.Fatal(err)
		}
		reqRetry := req
		reqRetry.ID = fmt.Sprintf("oa-%032x", 812)
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) (err error) {
			d2, err = wr.RequestOnboardingDraft(r.ctx, reqRetry, r.clock.Load())
			return err
		}); err != nil || d2.ID != d1.ID {
			t.Fatalf("double-tap draft minted distinct row: %s vs %s (%v)", d1.ID, d2.ID, err)
		}

		var realLinks, realWrites atomic.Int32
		env := r.env
		env.onboardingEnabled = true
		env.onboardingOps = &onboardingFileOps{
			write: func(f *os.File, b []byte) (int, error) {
				n, err := f.Write(b)
				if err == nil && n == len(b) {
					realWrites.Add(1)
				}
				return n, err
			},
			linkat: func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
				err := unix.Linkat(olddirfd, oldpath, newdirfd, newpath, flags)
				if err == nil {
					realLinks.Add(1)
				}
				return err
			},
		}

		r.clock.Add(1)
		if rc := runOneLoopTick(t, env, r.config, r.heartbeat, src, r.lock); rc != exitOK {
			t.Fatalf("draft tick rc=%d", rc)
		}
		frozen := r.readAction(t, d1.ID)
		if frozen.State != "requested" {
			t.Fatalf("after tick 1 state=%s, want requested", frozen.State)
		}

		countBefore := r.passkeyCount(t)
		r.clock.Add(1)
		assertion := r.signRow(t, frozen)
		cas := store.OperatorCAS{ID: frozen.ID, Digest: [32]byte(frozen.Digest.V), Generation: frozen.Generation}
		for tap := range 2 {
			if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
				_, err := wr.ConfirmOnboarding(r.ctx, cas, assertion, r.clock.Load())
				return err
			}); err != nil {
				t.Fatalf("confirm tap %d: %v", tap, err)
			}
		}
		if gotUses := r.passkeyCount(t) - countBefore; gotUses != 1 {
			t.Fatalf("passkey counter uses = %d, want 1", gotUses)
		}

		r.clock.Add(1)
		if rc := runOneLoopTick(t, env, r.config, r.heartbeat, src, r.lock); rc != exitOK {
			t.Fatalf("publish tick rc=%d", rc)
		}
		if rc := runOneLoopTick(t, env, r.config, r.heartbeat, src, r.lock); rc != exitOK {
			t.Fatalf("idle tick rc=%d", rc)
		}

		done := r.readAction(t, d1.ID)
		eff, effN := r.readEffect(t, d1.ID)
		if done.State != "succeeded" || done.Generation != 5 || realLinks.Load() != 1 || realWrites.Load() != 1 ||
			r.passkeyCount(t)-countBefore != 1 || effN != 1 || eff.Phase != "observed" || eff.InstalledIno != eff.StagingIno {
			t.Fatalf("exact-once counts mismatch: state=%s gen=%d links=%d writes=%d uses=%d eff=%+v (%d)",
				done.State, done.Generation, realLinks.Load(), realWrites.Load(), r.passkeyCount(t)-countBefore, eff, effN)
		}
		lockMatches, _ := filepath.Glob(filepath.Join(filepath.Dir(r.pol.Store), "*episode*lock*"))
		if len(lockMatches) != 0 {
			t.Fatalf("onboarding created episode lock files: %v", lockMatches)
		}
		ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
		if err != nil {
			t.Fatal(err)
		}
		v4Row, v4Err := ro.OperatorAction(r.ctx, v4ID, r.clock.Load())
		_ = ro.Close()
		if v4Err != nil || v4Row.State != "requested" {
			t.Fatalf("V4 alongside row disturbed: %+v (%v)", v4Row, v4Err)
		}
	})
	testOnboardingProposalOnceReconnectAndCancel(t, r, src, clean)
}

func testOnboardingProposalOnceReconnectAndCancel(t *testing.T, r *onboardingPublishRig, src operatorStartSource, clean func(*testing.T, string)) {
	t.Run("cancellation_before_reserve_and_refused_after_reserve", func(t *testing.T) {
		confirmed := r.requestAndConfirm(t, 820, r.repo, "cancelme")
		defer clean(t, confirmed.ID)
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
			return wr.ClaimOnboarding(r.ctx, store.OperatorCAS{
				ID: confirmed.ID, Digest: sha256.Sum256(confirmed.Envelope.V), Generation: confirmed.Generation,
			}, r.owner, r.clock.Load())
		}); err != nil {
			t.Fatal(err)
		}

		r.env.terminal.openTerminal = func() (io.ReadWriteCloser, error) { return &fakeTerm{r: strings.NewReader("y\n")}, nil }
		if code, _ := r.command("cancel", confirmed.ID); code == 0 {
			t.Fatal("closed switch cancelled onboarding action")
		}
		if got := r.readAction(t, confirmed.ID); got.State != "claimed" {
			t.Fatalf("closed switch changed state: %s", got.State)
		}

		onEnv := r.env
		onEnv.onboardingEnabled = true
		onEnv.terminal.openTerminal = func() (io.ReadWriteCloser, error) { return &fakeTerm{r: strings.NewReader("n\n")}, nil }
		var out, errBuf bytes.Buffer
		if code := runServiceRunner([]string{"cancel", confirmed.ID}, &out, &errBuf, onEnv); code != 1 || !strings.Contains(errBuf.String(), "aborted (not confirmed)") {
			t.Fatalf("declined onboarding cancel: code=%d err=%q", code, errBuf.String())
		}
		if got := r.readAction(t, confirmed.ID); got.State != "claimed" {
			t.Fatalf("declined cancel changed state: %s", got.State)
		}
		out.Reset()
		errBuf.Reset()
		onEnv.terminal.openTerminal = func() (io.ReadWriteCloser, error) { return &fakeTerm{r: strings.NewReader("y\n")}, nil }
		if code := runServiceRunner([]string{"cancel", confirmed.ID}, &out, &errBuf, onEnv); code != 0 {
			t.Fatalf("enabled cancel failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
		}
		if got := r.readAction(t, confirmed.ID); got.State != "cancelled" {
			t.Fatalf("state after cancel = %s, want cancelled", got.State)
		}
	})

	for _, faultAt := range []string{"after_openat", "after_write", "after_fsync", "lost_successful_link"} {
		idx := 830
		switch faultAt {
		case "after_write":
			idx = 831
		case "after_fsync":
			idx = 832
		case "lost_successful_link":
			idx = 833
		}
		t.Run("reconnect_"+faultAt, func(t *testing.T) {
			proj := fmt.Sprintf("rec%d", idx)
			confirmed := r.requestAndConfirm(t, idx, r.repo, proj)
			defer clean(t, confirmed.ID)
			countAfterConfirm := r.passkeyCount(t)

			var totalWrites, totalLinks atomic.Int32
			errLost := errors.New("lost syscall reply")
			env1 := r.env
			env1.onboardingEnabled = true
			env1.onboardingOps = &onboardingFileOps{
				openat: func(dirfd int, path string, flags int, mode uint32) (int, error) {
					fd, err := unix.Openat(dirfd, path, flags, mode)
					if err == nil && faultAt == "after_openat" {
						_ = unix.Close(fd)
						return -1, errLost
					}
					return fd, err
				},
				write: func(f *os.File, b []byte) (int, error) {
					n, err := f.Write(b)
					if err == nil {
						totalWrites.Add(1)
					}
					if faultAt == "after_write" {
						return n, errLost
					}
					return n, err
				},
				fsyncFile: func(fd int) error {
					err := unix.Fsync(fd)
					if faultAt == "after_fsync" {
						return errLost
					}
					return err
				},
				linkat: func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
					err := unix.Linkat(olddirfd, oldpath, newdirfd, newpath, flags)
					if err == nil {
						totalLinks.Add(1)
					}
					if faultAt == "lost_successful_link" {
						return errLost
					}
					return err
				},
			}
			r.clock.Add(1)
			if rc := runOneLoopTick(t, env1, r.config, r.heartbeat, src, r.lock); rc != exitOK {
				t.Fatalf("runner 1 tick rc=%d", rc)
			}

			h2 := r.heartbeat
			h2.Owner = store.OperatorOwner{Nonce: fmt.Sprintf("reconnected-%d", idx)}
			env2 := r.env
			env2.onboardingEnabled = true
			env2.onboardingOps = &onboardingFileOps{
				write: func(f *os.File, b []byte) (int, error) {
					totalWrites.Add(1)
					return f.Write(b)
				},
				linkat: func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
					totalLinks.Add(1)
					return unix.Linkat(olddirfd, oldpath, newdirfd, newpath, flags)
				},
			}
			r.clock.Add(1)
			if rc := runOneLoopTick(t, env2, r.config, h2, src, r.lock); rc != exitOK {
				t.Fatalf("runner 2 tick 1 rc=%d", rc)
			}
			if rc := runOneLoopTick(t, env2, r.config, h2, src, r.lock); rc != exitOK {
				t.Fatalf("runner 2 tick 2 rc=%d", rc)
			}

			got := r.readAction(t, confirmed.ID)
			eff, effN := r.readEffect(t, confirmed.ID)
			if r.passkeyCount(t) != countAfterConfirm {
				t.Fatalf("reconnect changed passkey counter: %d -> %d", countAfterConfirm, r.passkeyCount(t))
			}
			if faultAt != "lost_successful_link" {
				wantWrites := int32(1)
				if faultAt == "after_openat" {
					wantWrites = 0
				}
				if got.State != "uncertain" || totalWrites.Load() != wantWrites || totalLinks.Load() != 0 || effN != 1 || eff.Phase != "reserved" {
					t.Fatalf("%s reconnect redispatched: state=%s writes=%d links=%d eff=%+v", faultAt, got.State, totalWrites.Load(), totalLinks.Load(), eff)
				}
			} else {
				if got.State != "succeeded" || totalWrites.Load() != 1 || totalLinks.Load() != 1 || effN != 1 || eff.Phase != "observed" || eff.InstalledIno != eff.StagingIno {
					t.Fatalf("lost_successful_link reconnect mismatch: state=%s writes=%d links=%d eff=%+v", got.State, totalWrites.Load(), totalLinks.Load(), eff)
				}
				data, err := os.ReadFile(filepath.Join(r.profiles, proj+".proposed.json"))
				if err != nil || !bytes.Equal(data, confirmed.Artifact.V) {
					t.Fatalf("installed file after reconnect mismatch: %v", err)
				}
			}
		})
	}
}
