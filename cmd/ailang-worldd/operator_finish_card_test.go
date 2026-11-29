package main

// Row 243 V4 S10b M1 (S10 plan §1.5 premises 2 and 4): the runner's V3 card uses the V3 CLI's
// canonical argv for the same command, read through the CLI's own flag set, and renders its PR
// body from the journal exactly as the terminal renders it from its own check results.

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

func TestOperatorFinishVerbArgv(t *testing.T) {
	const ep = "ep-argv"
	for _, tc := range []struct {
		name string
		o    approval.OperatorOptions
		args []string // another spelling of the same command
	}{
		{"surface", approval.OperatorOptions{Preset: "sol", ConfirmOnSurface: true}, []string{"--confirm-on-surface", ep, "--preset=sol"}},
		{"surface-ready", approval.OperatorOptions{Preset: "sol", ConfirmOnSurface: true, Ready: true}, []string{"--ready", "--preset", "sol", ep, "--confirm-on-surface"}},
		{"typed", approval.OperatorOptions{Preset: "sol"}, []string{ep, "--preset", "sol"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reviewed := approval.OperatorArgv("finish", ep, tc.o)
			got := operatorFinishVerbArgv(ep, tc.o)
			for _, args := range [][]string{reviewed[3:], tc.args} {
				fs := cliEpisodeFlagSet(t, "finish")
				pos, err := verbs.ParseInterleaved(fs, args)
				if err != nil || !slices.Equal(pos, []string{ep}) {
					t.Fatalf("CLI parse of %q: %v %v", args, pos, err)
				}
				if want := canonicalFinishArgv(fs, nil, ep); !slices.Equal(got, want) {
					t.Fatalf("runner argv %q, CLI canonical %q", got, want)
				}
			}
			if tc.o.ConfirmOnSurface && slices.Equal(got, reviewed) {
				t.Fatalf("premise 2 changed: the review argv is the V3 argv %q", got)
			}
		})
	}
}

func TestOperatorFinishBodyChecks(t *testing.T) {
	rep := daemon.EpisodeReport{Episode: "ep-body", Entries: [2]int64{3, 9}, TotalCalls: 4,
		Start: &store.EpisodeStart{Episode: "ep-body", Agent: "codex", Model: "fixture"}}
	pinned := []store.StartCheck{{Name: "unit", Argv: []string{"go", "test"}, Cwd: ".", TimeoutS: 30, Sandbox: "workspace-exec"},
		{Name: "lint", Argv: []string{"go", "vet"}, Cwd: ".", TimeoutS: 30, Sandbox: "workspace-exec"}}
	// Each side builds its rows the way its own path does: the terminal's finishCheckResult
	// (episode_finish.go) and the runner's observed journal receipt (operator_finish_local.go).
	var terminal []finishCheckResult
	var journal []store.OperatorFinishCheck
	for i, check := range pinned {
		passed := i == 0
		outcome := finishOutcome(rep, check, checkrun.Result{ExitCode: map[bool]int{true: 0, false: 1}[passed]}, passed)
		raw, _ := json.Marshal(outcome)
		canonical, _, err := parseTaskOutcome(raw)
		if err != nil {
			t.Fatal(err)
		}
		entry := int64(11 + i)
		terminal = append(terminal, finishCheckResult{check.Name, check.Unsandboxed, passed, entry, taskOutcomeObject(canonical).Hash})
		class := map[bool]string{true: "passed", false: "failed"}[passed]
		journal = append(journal, store.OperatorFinishCheck{Name: check.Name, Result: class, Ref: taskOutcomeObject(canonical).Hash, Entry: entry})
	}
	got, err := operatorFinishBodyChecks(journal, pinned)
	if err != nil || !reflect.DeepEqual(got, terminal) {
		t.Fatalf("journal rows %+v %v, terminal rows %+v", got, err, terminal)
	}
	db := filepath.Join(t.TempDir(), "world.db")
	sha := strings.Repeat("a", 40)
	want, wantErr := renderReportMarkdown(rep, db, reportAdditions{Checks: terminal, Commit: sha, Finish: true})
	body, bodyErr := renderReportMarkdown(rep, db, reportAdditions{Checks: got, Commit: sha, Finish: true})
	if wantErr != nil || bodyErr != nil || body != want || !strings.Contains(body, "- lint: FAILED (sandboxed), outcome entry 12") {
		t.Fatalf("PR body differs from the terminal's: %v %v\n%s", wantErr, bodyErr, body)
	}
	for _, tc := range []struct {
		name string
		edit func([]store.OperatorFinishCheck, []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck)
	}{
		{"missing-receipt", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
			return j[:1], p
		}},
		{"extra-receipt", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
			return j, p[:1]
		}},
		{"renamed", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
			j[1].Name = "other"
			return j, p
		}},
		{"unknown-result", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
			j[1].Result = "skipped"
			return j, p
		}},
		{"unsandboxed-pin", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
			p[0].Unsandboxed = true
			return j, p
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j, p := tc.edit(slices.Clone(journal), slices.Clone(pinned))
			if rows, err := operatorFinishBodyChecks(j, p); !errors.Is(err, errOperatorFinishJournalBody) || rows != nil {
				t.Fatalf("adapter accepted %s: %+v %v", tc.name, rows, err)
			}
		})
	}
}
