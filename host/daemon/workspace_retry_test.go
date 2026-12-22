package daemon

import (
	"context"
	"errors"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestReprobeAbortClearsOutOfTimeProfiles(t *testing.T) {
	p := &broker.ExecProfile{Project: "proj"}
	x := broker.ExecProfileExclusion{Project: "proj", File: "proj.json", Reason: "startup deadline", OutOfTime: true}
	e := &workspaceExec{outOfTimeProfiles: []*broker.ExecProfile{p}, outOfTimeSources: map[string]string{"proj": x.File}, excluded: []broker.ExecProfileExclusion{x}, excludedWhy: map[string]string{"proj": x.Reason}}
	calls := 0
	e.probeEach = func(_ context.Context, _ broker.ExecProbeConfig, profiles []*broker.ExecProfile) ([]error, error) {
		calls++
		if len(profiles) != 1 || profiles[0] != p {
			t.Fatalf("wrong pending batch: %v", profiles)
		}
		return []error{nil}, errors.New("batch failed")
	}
	log := &lockedLog{}
	d := &Daemon{workspace: &workspaceTools{exec: e}, errLog: log}
	d.reprobeOutOfTimeProfiles()
	if calls != 1 || e.outOfTimeProfiles != nil || e.outOfTimeSources != nil || e.byProject["proj"] != nil || len(e.excluded) != 1 || e.excluded[0] != x || e.excludedWhy["proj"] != x.Reason || log.String() != "ailang-worldd: background exec re-probe aborted: batch failed\n" {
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
