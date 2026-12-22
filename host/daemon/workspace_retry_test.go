package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestReprobeAbortClearsOutOfTimeProfiles(t *testing.T) {
	p := execProfile(t)
	sb := stubExecSandbox(t, canonicalTemp(t))
	state, err := broker.NewExecToolState(broker.ExecToolStateConfig{Sandbox: sb})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(state.Close)
	x := broker.ExecProfileExclusion{Project: "proj", File: "proj.json", Reason: "startup deadline", OutOfTime: true}
	e := &workspaceExec{toolState: state, outOfTimeDeadlineUnix: 300, outOfTimeProfiles: []*broker.ExecProfile{p}, outOfTimeSources: map[string]string{"proj": x.File}, excluded: []broker.ExecProfileExclusion{x}, excludedWhy: map[string]string{"proj": x.Reason}}
	calls := 0
	e.probeEach = func(_ context.Context, _ broker.ExecProbeConfig, profiles []*broker.ExecProfile) ([]error, error) {
		calls++
		if len(profiles) != 1 || profiles[0] != p {
			t.Fatalf("wrong pending batch: %v", profiles)
		}
		return []error{nil}, errors.New("batch failed")
	}
	log := &lockedLog{}
	d := &Daemon{workspace: &workspaceTools{exec: e}, errLog: log, approveNow: func() int64 { return 1 }}
	d.reprobeOutOfTimeProfiles()
	if d.execProfileRetryPending("proj", 1) || calls != 1 || e.outOfTimeProfiles != nil || e.outOfTimeSources != nil || e.byProject["proj"] != nil || len(e.excluded) != 1 || e.excluded[0] != x || e.excludedWhy["proj"] != x.Reason || log.String() != "ailang-worldd: background exec re-probe aborted: batch failed\n" {
		t.Fatalf("abort: calls=%d pending=%v sources=%v loaded=%v excluded=%v reasons=%v log=%q", calls, e.outOfTimeProfiles, e.outOfTimeSources, e.byProject, e.excluded, e.excludedWhy, log.String())
	}
	// The same staged profile can be promoted when the batch succeeds.
	e.outOfTimeProfiles = []*broker.ExecProfile{p}
	e.outOfTimeSources = map[string]string{"proj": x.File}
	e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
		return []error{nil}, nil
	}
	d.reprobeOutOfTimeProfiles()
	if e.byProject["proj"] != p || e.sources["proj"] != x.File || len(e.excluded) != 0 || len(e.excludedWhy) != 0 || e.outOfTimeProfiles != nil || e.outOfTimeSources != nil {
		t.Fatalf("successful control: loaded=%v sources=%v exclusions=%v", e.byProject, e.sources, e.excluded)
	}
}

func TestReprobePreservesResultsAfterBudget(t *testing.T) {
	passed, slow := execProfile(t), execProfile(t)
	slow.Project = "slow"
	state, err := broker.NewExecToolState(broker.ExecToolStateConfig{Sandbox: stubExecSandbox(t, canonicalTemp(t))})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(state.Close)
	x := broker.ExecProfileExclusion{Project: passed.Project, File: "proj.json", Reason: "load failed"}
	y := broker.ExecProfileExclusion{Project: slow.Project, File: "slow.json", Reason: "load failed"}
	e := &workspaceExec{
		toolState:         state,
		outOfTimeProfiles: []*broker.ExecProfile{passed, slow},
		outOfTimeSources:  map[string]string{x.Project: x.File, y.Project: y.File},
		excluded:          []broker.ExecProfileExclusion{x, y},
		excludedWhy:       map[string]string{x.Project: x.Reason, y.Project: y.Reason},
		retryLoads:        map[string]retryLoad{x.Project: {x, 100}, y.Project: {y, 100}},
	}
	synctest.Test(t, func(t *testing.T) {
		d := &Daemon{workspace: &workspaceTools{exec: e}, approveNow: func() int64 { return 10 }, aguiStop: make(chan struct{})}
		e.probeEach = func(ctx context.Context, _ broker.ExecProbeConfig, ps []*broker.ExecProfile) ([]error, error) {
			if len(ps) != 2 || ps[0] != passed || ps[1] != slow {
				t.Fatal("wrong probe batch")
			}
			<-ctx.Done()
			if ctx.Err() != context.DeadlineExceeded {
				t.Fatalf("probe budget did not expire: %v", ctx.Err())
			}
			return []error{nil, ctx.Err()}, nil
		}
		d.reprobeOutOfTimeProfiles()
		loaded, excluded := d.workspace.healthProfiles()
		if len(loaded) != 1 || loaded[0].Project != passed.Project || loaded[0].File != x.File || e.byProject[passed.Project] != passed || state.Accepted()["/bin/sh"] == "" {
			t.Fatalf("passed profile was not promoted after budget expired: %v", loaded)
		}
		want := HealthExecExclusion{Project: slow.Project, File: y.File, Reason: context.DeadlineExceeded.Error()}
		if len(excluded) != 1 || excluded[0] != want || len(e.excludedWhy) != 1 || e.excludedWhy[slow.Project] != want.Reason {
			t.Fatalf("slow profile's probe failure was not recorded: health=%v reasons=%v", excluded, e.excludedWhy)
		}
		if len(e.retryLoads) != 0 || e.outOfTimeProfiles != nil || e.outOfTimeSources != nil {
			t.Fatal("retry or staging retained after budget expired")
		}
	})
}

func TestRetryPassTerminalProbe(t *testing.T) {
	for _, mode := range []string{"probe", "abort", "register", "success"} {
		t.Run(mode, func(t *testing.T) {
			p := execProfile(t)
			sb := stubExecSandbox(t, canonicalTemp(t))
			state, err := broker.NewExecToolState(broker.ExecToolStateConfig{Sandbox: sb})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(state.Close)
			if mode == "register" {
				state.Close()
			}
			x := broker.ExecProfileExclusion{Project: "proj", File: "proj.json", Reason: "load failed"}
			e := &workspaceExec{toolState: state, excluded: []broker.ExecProfileExclusion{x}, excludedWhy: map[string]string{"proj": x.Reason}, retryLoads: map[string]retryLoad{"proj": {x, 100}}, outOfTimeProfiles: []*broker.ExecProfile{p}, outOfTimeSources: map[string]string{"proj": x.File}}
			d := &Daemon{workspace: &workspaceTools{exec: e}, approveNow: func() int64 { return 10 }}
			calls := 0
			e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
				calls++
				if !d.execProfileRetryPending("proj", 10) {
					t.Error("pending lost during probe")
				}
				switch mode {
				case "probe":
					return []error{errors.New("probe failed")}, nil
				case "abort":
					return nil, errors.New("aborted")
				}
				return []error{nil}, nil
			}
			d.reprobeOutOfTimeProfiles()
			d.reprobeOutOfTimeProfiles()
			if calls != 1 || len(e.retryLoads) != 0 || e.outOfTimeProfiles != nil || e.outOfTimeSources != nil || d.execProfileRetryPending("proj", 10) {
				t.Fatal("retry or staging retained")
			}
			if mode == "success" {
				if e.byProject["proj"] != p || len(e.excluded) != 0 || len(e.excludedWhy) != 0 {
					t.Fatal("success did not promote")
				}
			} else if e.byProject["proj"] != nil || len(e.excluded) != 1 || e.excludedWhy["proj"] != e.excluded[0].Reason || (mode != "abort" && e.excluded[0].Reason == x.Reason) {
				t.Fatal("terminal reason or admission wrong")
			}
		})
	}
}

func retryConfig(t *testing.T) (Config, string, *lockedLog) {
	t.Helper()
	cfg, log := loadRig(t, false)
	root := filepath.Join(filepath.Dir(cfg.ExecProfilesDir), "missing")
	file := filepath.Join(cfg.ExecProfilesDir, "proj.json")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	doc["read_roots"] = []string{root}
	data, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, file, string(data))
	cfg.ApprovalClock = func() int64 { return 1000 }
	return cfg, root, log
}

func retryFixture(t *testing.T) (*Daemon, string, *lockedLog) {
	t.Helper()
	cfg, root, log := retryConfig(t)
	return manualRetryDaemon(t, cfg), root, log
}

func manualRetryDaemon(t *testing.T, cfg Config) *Daemon {
	t.Helper()
	base := cfg
	base.ExecProfilesDir, base.ExecSandbox, base.ExecNode, base.ExecEpisodeProjects = "", "", "", nil
	d := mustWSDaemon(t, base)
	if err := d.workspace.configureExec(boundedTestContext(t), cfg); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRetryExcludedLoadsPromotesWithoutRestart(t *testing.T) {
	for _, forbidden := range []bool{false, true} {
		t.Run(fmt.Sprint(forbidden), func(t *testing.T) {
			d, root, log := retryFixture(t)
			e := d.workspace.exec
			if len(e.retryLoads) != 1 || !d.execProfileRetryPending("proj", 1000) {
				t.Fatal("missing startup retry")
			}
			if forbidden {
				if err := os.Symlink(d.workspace.root, root); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Mkdir(root, 0700); err != nil {
					t.Fatal(err)
				}
			}
			file := e.retryLoads["proj"].x.File
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(filepath.Dir(file), "sibling.json"), strings.Replace(string(data), `"project":"proj"`, `"project":"sibling"`, 1))
			calls := 0
			e.probeEach = func(_ context.Context, _ broker.ExecProbeConfig, p []*broker.ExecProfile) ([]error, error) {
				calls++
				if len(p) != 1 || p[0].Project != "proj" {
					t.Fatal("wrong probe batch")
				}
				return []error{nil}, nil
			}
			if d.retryExcludedLoads() || d.retryExcludedLoads() {
				t.Fatal("retry not finished")
			}
			loaded, excluded := d.workspace.healthProfiles()
			if forbidden {
				if calls != 0 || len(loaded) != 0 || len(excluded) != 1 || !strings.Contains(excluded[0].Reason, "workspace") {
					t.Fatalf("forbidden root admitted: %v %v", loaded, excluded)
				}
				return
			}
			p, why := e.profileFor("ep1", execBinding{})
			if calls != 1 || len(loaded) != 1 || loaded[0].Project != "proj" || loaded[0].File != file || len(excluded) != 0 || len(e.excludedWhy) != 0 || p == nil || why != "" || d.execProfileRetryPending("proj", 1000) || e.toolState.Accepted()["sh"] == "" || !strings.Contains(log.String(), "loaded on retry; probing") {
				t.Fatalf("promotion: loaded=%v excluded=%v mapped=%v reason=%s probes=%d", loaded, excluded, p, why, calls)
			}
		})
	}
}

func TestRetryPassRefusesRepairedWrongStem(t *testing.T) {
	cfg, root, _ := retryConfig(t)
	cfg.ExecEpisodeProjects = nil
	file := filepath.Join(cfg.ExecProfilesDir, "proj.json")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(cfg.ExecProfilesDir, "foo.json"), strings.Replace(string(data), `"project":"proj"`, `"project":"bar"`, 1))
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(cfg.ExecProfilesDir, "wrong.json"), strings.Replace(string(data), `"read_roots":["`+root+`"]`, `"read_roots":[]`, 1))
	if err := os.Symlink(filepath.Join(root, "gone"), filepath.Join(cfg.ExecProfilesDir, "gone.json")); err != nil {
		t.Fatal(err)
	}
	d := manualRetryDaemon(t, cfg)
	e := d.workspace.exec
	if len(e.retryLoads) != 1 || e.retryLoads["foo"].x.Project != "foo" {
		t.Fatalf("seeded %v", e.retryLoads)
	}
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
		t.Fatal("mismatched stem probed")
		return nil, nil
	}
	if d.retryExcludedLoads() || len(e.byProject) != 0 || len(e.retryLoads) != 0 || !strings.Contains(e.excludedWhy["foo"], "file name") {
		t.Fatalf("wrong stem: %v %v", e.byProject, e.excludedWhy)
	}
}

func TestHotAdmittedProfileIsNeverDefault(t *testing.T) {
	for _, sibling := range []bool{false, true} {
		t.Run(fmt.Sprint(sibling), func(t *testing.T) {
			d, root, _ := retryFixture(t)
			e := d.workspace.exec
			if sibling {
				other := execProfile(t)
				other.Project = "other"
				if err := e.toolState.RegisterProfile(other); err != nil {
					t.Fatal(err)
				}
				e.byProject["other"] = other
			}
			if err := os.Mkdir(root, 0700); err != nil {
				t.Fatal(err)
			}
			e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
				return []error{nil}, nil
			}
			if d.retryExcludedLoads() {
				t.Fatal("pending after promotion")
			}
			p := e.byProject["proj"]
			if p == nil {
				t.Fatal("not promoted")
			}
			if got, why := e.profileFor("unmapped", execBinding{}); got != nil || why == "" {
				t.Fatal("hot admission became default")
			}
			if got, why := e.profileFor("unmapped", execBinding{Project: p.Project, Digest: p.Digest}); got != p || why != "" {
				t.Fatal("explicit binding refused")
			}
		})
	}
}

func awaitRetry(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("retry worker did not reach expected state")
	}
}

func TestReprobeStartupPendingDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := &workspaceExec{outOfTimeProfiles: []*broker.ExecProfile{{Project: "proj"}}}
		d := &Daemon{workspace: &workspaceTools{exec: e}, approveNow: func() int64 { return 1000 }, aguiStop: make(chan struct{})}
		done := d.startOutOfTimeReprobe()
		if done == nil {
			t.Fatal("startup reprobe not started")
		}
		defer func() { close(d.aguiStop); awaitRetry(t, done) }()
		if e.outOfTimeDeadlineUnix != 1300 || !d.execProfileRetryPending("proj", 1299) || d.execProfileRetryPending("proj", 1300) {
			t.Fatalf("startup pending deadline = %d, want 1300 with exclusive cutoff", e.outOfTimeDeadlineUnix)
		}
	})
}

func TestRetryPassConcurrentPendingLookup(t *testing.T) {
	d, _, _ := retryFixture(t)
	e := d.workspace.exec
	entered, release, passDone, lookupDone := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	e.retryOne = func(broker.ExecProfileExclusion, broker.ExecLoadInputs, map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
		close(entered)
		<-release
		return nil, "", errors.New("terminal")
	}
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	go func() {
		defer close(passDone)
		if d.retryExcludedLoads() {
			t.Error("terminal retry remained queued")
		}
	}()
	defer func() { unblock(); awaitRetry(t, passDone) }()
	awaitRetry(t, entered)
	if !d.execProfileRetryPending("proj", 1000) {
		t.Fatal("retry was not pending in the pass")
	}
	// The lookup and deletion must share the mutex. Do not order them via
	// channels, so the race detector can catch an unlocked lookup.
	go func() {
		defer close(lookupDone)
		d.execProfileRetryPending("proj", 1000)
	}()
	unblock()
	awaitRetry(t, lookupDone)
	awaitRetry(t, passDone)
	if d.execProfileRetryPending("proj", 1000) {
		t.Fatal("retry remained pending after the pass")
	}
}

func TestReprobeShutdown(t *testing.T) {
	t.Run("stuck-read", func(t *testing.T) {
		d, root, _ := retryFixture(t)
		e := d.workspace.exec
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		entered, release, done, closed := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
		orig := e.retryOne
		e.retryOne = func(x broker.ExecProfileExclusion, in broker.ExecLoadInputs, loaded map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
			if e.reprobeMu.TryLock() {
				e.reprobeMu.Unlock()
				t.Error("load pass mutex not held")
			}
			close(entered)
			<-release
			return orig(x, in, loaded)
		}
		e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
			t.Error("probe after Close")
			return []error{nil}, nil
		}
		go func() { defer close(done); d.retryExcludedLoads() }()
		defer func() { close(release); awaitRetry(t, done) }()
		awaitRetry(t, entered)
		go func() {
			defer close(closed)
			if err := d.Close(); err != nil {
				t.Error(err)
			}
		}()
		awaitRetry(t, closed)
		if len(e.byProject) != 0 {
			t.Fatal("stuck read promoted profile")
		}
	})

	previous := outOfTimeReprobeDelay
	outOfTimeReprobeDelay = 0
	defer func() { outOfTimeReprobeDelay = previous }()
	for _, cancelProbe := range []bool{false, true} {
		t.Run(fmt.Sprint(cancelProbe), func(t *testing.T) {
			d, root, _ := retryFixture(t)
			e := d.workspace.exec
			if err := os.Mkdir(root, 0700); err != nil {
				t.Fatal(err)
			}
			startup := execProfile(t)
			startup.Project = "startup"
			e.outOfTimeProfiles = []*broker.ExecProfile{startup}
			e.outOfTimeSources = map[string]string{"startup": "startup.json"}
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			e.probeEach = func(ctx context.Context, _ broker.ExecProbeConfig, ps []*broker.ExecProfile) ([]error, error) {
				if e.reprobeMu.TryLock() {
					e.reprobeMu.Unlock()
					t.Error("probe mutex not held")
				}
				if ps[0].Project == "startup" {
					close(entered)
					if cancelProbe {
						<-ctx.Done()
					} else {
						<-release
					}
				} else {
					// A second probe may return success after the daemon has stopped.
					d.aguiStopOnce.Do(func() { close(d.aguiStop) })
				}
				return make([]error, len(ps)), nil
			}
			orig := e.retryOne
			e.retryOne = func(x broker.ExecProfileExclusion, in broker.ExecLoadInputs, loaded map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
				if e.reprobeMu.TryLock() {
					e.reprobeMu.Unlock()
					t.Error("load pass mutex not held")
				}
				select {
				case <-release:
				default:
					t.Error("load pass entered before one-shot released")
				}
				return orig(x, in, loaded)
			}
			done := d.startOutOfTimeReprobe()
			defer func() { unblock(); d.aguiStopOnce.Do(func() { close(d.aguiStop) }); awaitRetry(t, done) }()
			awaitRetry(t, entered)
			if cancelProbe {
				if err := d.Close(); err != nil {
					t.Fatal(err)
				}
				awaitRetry(t, done)
				if len(e.byProject) != 0 {
					t.Fatal("promoted after Close")
				}
				return
			}
			pass := make(chan struct{})
			go func() { defer close(pass); d.retryExcludedLoads() }()
			defer func() { unblock(); awaitRetry(t, pass) }()
			// The health read must complete while the first probe owns the pass lock.
			d.workspace.healthProfiles()
			unblock()
			awaitRetry(t, done)
			awaitRetry(t, pass)
			if e.byProject["startup"] == nil || e.byProject["proj"] != nil || len(e.retryLoads) != 0 || len(e.outOfTimeProfiles) != 0 {
				t.Fatal("shutdown published a late load or lost startup promotion")
			}
		})
	}
}

func TestExcludedLoadRetryGivesUpAfterMaxPending(t *testing.T) {
	for _, limit := range []time.Duration{24 * time.Hour, 17 * time.Second} {
		t.Run(limit.String(), func(t *testing.T) {
			old := excludedLoadRetryMaxPending
			if limit != 24*time.Hour {
				excludedLoadRetryMaxPending = limit
			}
			defer func() { excludedLoadRetryMaxPending = old }()
			cfg, _, log := retryConfig(t)
			var clock atomic.Int64
			clock.Store(1000)
			cfg.ApprovalClock = clock.Load
			d := manualRetryDaemon(t, cfg)
			e := d.workspace.exec
			load := e.retryLoads["proj"]
			deadline := 1000 + int64(limit/time.Second)
			if load.deadlineUnix != deadline || load.x.StartupSHA256 == "" {
				t.Fatal("wrong startup deadline")
			}
			calls := 0
			orig := e.retryOne
			e.retryOne = func(x broker.ExecProfileExclusion, in broker.ExecLoadInputs, loaded map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
				calls++
				return orig(x, in, loaded)
			}
			clock.Store(deadline - 1)
			if !d.retryExcludedLoads() || calls != 1 || e.retryLoads["proj"].deadlineUnix != deadline || !d.execProfileRetryPending("proj", clock.Load()) {
				t.Fatal("retry expired or renewed early")
			}
			clock.Store(deadline)
			if d.execProfileRetryPending("proj", clock.Load()) || d.retryExcludedLoads() || d.retryExcludedLoads() || calls != 1 || len(e.retryLoads) != 0 || len(e.excluded) != 1 || e.excludedWhy["proj"] != load.x.Reason || strings.Count(log.String(), "load retry given up") != 1 {
				t.Fatal("retry did not expire exactly once without reading")
			}
			due, launches := profileTickRig(t, d)
			assertProfileCounted(t, d, due, launches)
		})
	}
}

func TestRetryPassReasons(t *testing.T) {
	for _, mode := range []string{"changed", "gone", "loaded", "permanent", "transient"} {
		t.Run(mode, func(t *testing.T) {
			d, root, log := retryFixture(t)
			e := d.workspace.exec
			load := e.retryLoads["proj"]
			switch mode {
			case "changed":
				raw, err := os.ReadFile(load.x.File)
				scheduleTestOK(t, err)
				writeFile(t, load.x.File, string(raw)+" ")
			case "gone":
				scheduleTestOK(t, os.Remove(load.x.File))
			case "loaded":
				e.byProject["proj"] = execProfile(t)
			case "permanent":
				scheduleTestOK(t, os.Symlink(d.workspace.root, root))
			case "transient":
				scheduleTestOK(t, os.Symlink(root, root))
			}
			calls := 0
			orig := e.retryOne
			e.retryOne = func(x broker.ExecProfileExclusion, in broker.ExecLoadInputs, loaded map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
				calls++
				return orig(x, in, loaded)
			}
			e.probeEach = func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error) {
				t.Error("terminal or transient failure was probed")
				return []error{nil}, nil
			}
			more1, more2 := d.retryExcludedLoads(), d.retryExcludedLoads()
			if len(e.excluded) != 1 || e.excludedWhy["proj"] != e.excluded[0].Reason {
				t.Fatal("exclusion reason views disagree")
			}
			if mode == "transient" {
				if !more1 || !more2 || calls != 2 || e.retryLoads["proj"].deadlineUnix != load.deadlineUnix || e.excluded[0].Reason == load.x.Reason || strings.Count(log.String(), "load retry failed:") != 1 {
					t.Fatal("transient retry or deduplication wrong")
				}
			} else {
				if more1 || more2 || calls != 1 || len(e.retryLoads) != 0 || d.execProfileRetryPending("proj", 1000) || strings.Count(log.String(), "load retry stopped:") != 1 {
					t.Fatal("terminal retry or deduplication wrong")
				}
				if mode != "loaded" && e.excluded[0].Reason == load.x.Reason {
					t.Fatal("terminal reason unchanged")
				}
				if (mode == "changed" || mode == "gone") && e.excluded[0].Reason != "changed since startup; restart serve to load it" {
					t.Fatal("wrong edited/gone reason")
				}
			}
		})
	}
}

func TestExcludedLoadLoop(t *testing.T) {
	for _, stopEarly := range []bool{false, true} {
		t.Run(fmt.Sprint(stopEarly), func(t *testing.T) {
			rig, _, _ := retryFixture(t)
			synctest.Test(t, func(t *testing.T) {
				d := &Daemon{workspace: rig.workspace, errLog: &lockedLog{}, approveNow: rig.approveNow, aguiStop: make(chan struct{})}
				e := d.workspace.exec
				var calls atomic.Int32
				entered := make(chan struct{})
				e.retryOne = func(broker.ExecProfileExclusion, broker.ExecLoadInputs, map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error) {
					if calls.Add(1) == 1 {
						close(entered)
					}
					return nil, "", errors.New("terminal")
				}
				done := d.startExcludedLoadRetry()
				if done == nil {
					t.Fatal("loop not started")
				}
				defer func() { d.aguiStopOnce.Do(func() { close(d.aguiStop) }); <-done }()
				synctest.Wait()
				time.Sleep(excludedLoadRetryInterval - time.Second)
				synctest.Wait()
				if calls.Load() != 0 {
					t.Fatal("read before first interval")
				}
				if stopEarly {
					d.aguiStopOnce.Do(func() { close(d.aguiStop) })
					synctest.Wait()
					select {
					case <-done:
					default:
						t.Error("stopped retry loop waited for the next tick")
					}
				}
				time.Sleep(time.Second)
				synctest.Wait()
				if !stopEarly {
					select {
					case <-entered:
					default:
						t.Error("first interval did not enter retry")
					}
				}
				select {
				case <-done:
				default:
					t.Error("loop did not exit")
				}
				time.Sleep(2 * excludedLoadRetryInterval)
				synctest.Wait()
				want := int32(1)
				if stopEarly {
					want = 0
				}
				if calls.Load() != want {
					t.Fatalf("calls=%d want=%d", calls.Load(), want)
				}
			})
		})
	}
	t.Run("startup-wiring", func(t *testing.T) {
		cfg, _, log := retryConfig(t)
		synctest.Test(t, func(t *testing.T) {
			d := mustWSDaemon(t, cfg)
			if !d.execProfileRetryPending("proj", cfg.ApprovalClock()) {
				t.Fatal("startup did not seed retry")
			}
			file := filepath.Join(cfg.ExecProfilesDir, "proj.json")
			writeFile(t, file, "{}")
			time.Sleep(excludedLoadRetryInterval)
			synctest.Wait()
			if d.execProfileRetryPending("proj", cfg.ApprovalClock()) || strings.Count(log.String(), "load retry stopped:") != 1 {
				t.Fatal("startup retry loop did not run")
			}
			scheduleTestOK(t, d.Close())
		})
	})
}
