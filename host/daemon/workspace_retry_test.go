package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
			writeFile(t, filepath.Join(filepath.Dir(file), "sibling.json"), string(data))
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
