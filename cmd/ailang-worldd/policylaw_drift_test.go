package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Row 275 S5 (coding-standards S3, D-WORLD-127): the preset, finish-check, launch, session-grant
// and finish-outcome policy is bound to design_docs/sketches/policylaw.ail by replaying the
// sketch's own rows through validateGraderChecks, pinPresetChecks, validateFinishChecks,
// launchMode, sessionNewGrants and finishOutcome. The sketch's journal laws are replayed in
// host/store/policylaw_drift_test.go.

func policyLawSketch(t *testing.T, names ...string) map[string][]sketchtest.Row {
	path := filepath.Join("..", "..", "design_docs", "sketches", "policylaw.ail")
	return sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/policylaw"), names...)
}

// graders runs validateGraderChecks over the given entries.
func graders(tb testing.TB, entries ...map[string]any) ([]store.StartCheck, error) {
	tb.Helper()
	raw := make([]json.RawMessage, 0, len(entries))
	for _, e := range entries {
		b, err := json.Marshal(e)
		if err != nil {
			tb.Fatal(err)
		}
		raw = append(raw, b)
	}
	return validateGraderChecks(raw, "ep")
}

func oneGrader(tb testing.TB, e map[string]any) store.StartCheck {
	tb.Helper()
	out, err := graders(tb, e)
	if err != nil || len(out) != 1 {
		tb.Fatalf("grader %v: %v %v", e, out, err)
	}
	return out[0]
}

func graderRefusalCode(tb testing.TB, err error) string {
	tb.Helper()
	switch {
	case err == nil:
		return ""
	case strings.Contains(err.Error(), "argv must be a non-empty list of strings"):
		return "argv"
	case strings.Contains(err.Error(), "duplicate grader name"):
		return "duplicate"
	case strings.Contains(err.Error(), "must be relative inside the worktree"):
		return "cwd"
	}
	tb.Fatalf("unmapped grader refusal: %v", err)
	return ""
}

func finishRefusalCode(tb testing.TB, err error) string {
	tb.Helper()
	switch {
	case err == nil:
		return ""
	case strings.Contains(err.Error(), "empty or duplicate check name"):
		return "name"
	case strings.Contains(err.Error(), "argv needs"):
		return "argv"
	case strings.Contains(err.Error(), "field must have"):
		return "field"
	case strings.Contains(err.Error(), "invalid cwd or timeout_s"):
		return "cwd-timeout"
	case strings.Contains(err.Error(), "missing pinned exec"):
		return "exec"
	}
	tb.Fatalf("unmapped finish-check refusal: %v", err)
	return ""
}

// pinFixture is preset_test.go's go-test profile with the row's timeouts.
func pinFixture(timeoutMS, longTimeoutMS int) *broker.ExecProfile {
	return &broker.ExecProfile{Project: "fixture", Root: ".", TimeoutMS: timeoutMS, Commands: map[string]broker.ExecProfileCommand{
		"go-test": {ExecCommand: broker.ExecCommand{Argv: []string{"go", "test"}, Flags: map[string]string{"-run": broker.ExecClassRegex}, Positional: broker.ExecPositionalPkgPattern, MaxArgs: 16, LongTimeoutMS: longTimeoutMS}},
	}}
}

func outcomeFor(first, last int64, c store.StartCheck, passed bool) taskOutcome {
	rep := daemon.EpisodeReport{Episode: "ep", Entries: [2]int64{first, last}, Start: &store.EpisodeStart{Agent: "codex"}}
	return finishOutcome(rep, c, checkrun.Result{}, passed)
}

func TestPolicyLawSketchRows(t *testing.T) {
	laws := policyLawSketch(t, "graderCheckRefusal", "graderName", "graderCwd", "graderTimeout",
		"graderClass", "presetPinFits", "presetPinUsesLong", "finishCheckRefusal", "launchModeOf", "launchWallSeconds",
		"sessionGrantsText", "outcomeClass", "outcomeCategory", "entriesFrom", "entriesTo", "outcomeRule")
	wt := t.TempDir()
	plainCheck := store.StartCheck{Name: "c", Argv: []string{"go", "test"}, Cwd: "."}
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"graderCheckRefusal": func(tb testing.TB, a []any) any {
			argv := []string{}
			for i := int64(0); i < sketchtest.Int(tb, a, 0); i++ {
				argv = append(argv, "tool")
			}
			if sketchtest.Bool(tb, a, 1) {
				argv = append(argv, "")
			}
			e := map[string]any{"name": "g", "argv": argv}
			switch {
			case sketchtest.Bool(tb, a, 3):
				e["cwd"] = "/abs"
			case sketchtest.Bool(tb, a, 4):
				e["cwd"] = "../out"
			}
			entries := []map[string]any{e}
			if sketchtest.Bool(tb, a, 2) {
				entries = append([]map[string]any{{"name": "g", "argv": []string{"tool"}}}, e)
			}
			_, err := graders(tb, entries...)
			return graderRefusalCode(tb, err)
		},
		"graderName": func(tb testing.TB, a []any) any {
			e := map[string]any{"argv": []string{sketchtest.Str(tb, a, 1)}}
			if name := sketchtest.Str(tb, a, 0); name != "" {
				e["name"] = name
			}
			return oneGrader(tb, e).Name
		},
		"graderCwd": func(tb testing.TB, a []any) any {
			e := map[string]any{"argv": []string{"t"}}
			if cwd := sketchtest.Str(tb, a, 0); cwd != "" {
				e["cwd"] = cwd
			}
			return oneGrader(tb, e).Cwd
		},
		"graderTimeout": func(tb testing.TB, a []any) any {
			return int64(oneGrader(tb, map[string]any{"argv": []string{"t"}, "timeout_s": sketchtest.Int(tb, a, 0)}).TimeoutS)
		},
		"graderClass": func(tb testing.TB, a []any) any {
			return oneGrader(tb, map[string]any{"argv": []string{"t"}, "unsandboxed": sketchtest.Bool(tb, a, 0)}).Sandbox
		},
		"presetPinFits": func(tb testing.TB, a []any) any {
			argv := []string{"make", "test"}
			if sketchtest.Bool(tb, a, 1) {
				argv = []string{"go", "test"}
			}
			if sketchtest.Bool(tb, a, 2) {
				argv = append(argv, "./...")
			} else {
				argv = append(argv, "-bad")
			}
			cwd := "backend"
			if sketchtest.Bool(tb, a, 3) {
				cwd = "."
			}
			c := []store.StartCheck{{Name: "c", Argv: argv, Cwd: cwd, TimeoutS: float64(sketchtest.Int(tb, a, 4)), Unsandboxed: sketchtest.Bool(tb, a, 0)}}
			return pinPresetChecks(c, pinFixture(int(sketchtest.Int(tb, a, 5)), int(sketchtest.Int(tb, a, 6))), sketchtest.Bool(tb, a, 7)) == nil
		},
		"presetPinUsesLong": func(tb testing.TB, a []any) any {
			c := []store.StartCheck{{Name: "c", Argv: []string{"go", "test", "./..."}, Cwd: ".", TimeoutS: float64(sketchtest.Int(tb, a, 0))}}
			err := pinPresetChecks(c, pinFixture(int(sketchtest.Int(tb, a, 1)), int(sketchtest.Int(tb, a, 2))), sketchtest.Bool(tb, a, 3))
			return err == nil && c[0].ExecLong
		},
		"finishCheckRefusal": func(tb testing.TB, a []any) any {
			name := "c"
			if sketchtest.Bool(tb, a, 0) {
				name = ""
			}
			count, fieldMin, fieldMax := sketchtest.Int(tb, a, 2), sketchtest.Int(tb, a, 3), sketchtest.Int(tb, a, 4)
			argv := make([]string, count)
			for i := range argv {
				argv[i] = "x"
			}
			if count >= 1 {
				argv[0] = strings.Repeat("a", int(fieldMin))
			}
			if count >= 2 {
				argv[1] = strings.Repeat("b", int(fieldMax))
			} else if count == 1 && fieldMin != fieldMax {
				tb.Fatalf("a one-item argv has one field length, row gives %d and %d", fieldMin, fieldMax)
			}
			cwd := "../out"
			if sketchtest.Bool(tb, a, 5) {
				cwd = "."
			}
			exec := ""
			if sketchtest.Bool(tb, a, 8) {
				exec = "go-test"
			}
			c := store.StartCheck{Name: name, Argv: argv, Cwd: cwd, TimeoutS: float64(sketchtest.Int(tb, a, 6)), Unsandboxed: sketchtest.Bool(tb, a, 7), Exec: exec}
			checks := []store.StartCheck{c}
			if sketchtest.Bool(tb, a, 1) {
				checks = append([]store.StartCheck{{Name: name, Argv: []string{"x"}, Cwd: ".", TimeoutS: 60, Exec: "go-test"}}, c)
			}
			return finishRefusalCode(tb, validateFinishChecks(checks, nil, wt))
		},
		"launchModeOf": func(tb testing.TB, a []any) any {
			p := launchPreset{}
			if m := sketchtest.Str(tb, a, 0); m != "" {
				p.Launch = &presetLaunch{Mode: m}
			}
			mode, _, err := launchMode(p, sketchtest.Bool(tb, a, 1), sketchtest.Bool(tb, a, 2))
			if err != nil {
				if strings.Contains(err.Error(), "mutually exclusive") {
					return "conflict"
				}
				tb.Fatalf("unmapped launch refusal: %v", err)
			}
			return mode
		},
		"launchWallSeconds": func(tb testing.TB, a []any) any {
			p := launchPreset{Launch: &presetLaunch{Mode: sketchtest.Str(tb, a, 0), DeadlineS: float64(sketchtest.Int(tb, a, 1))}}
			_, wall, err := launchMode(p, false, false)
			if err != nil {
				if strings.Contains(err.Error(), "launch deadline is too large") {
					return int64(-1)
				}
				tb.Fatalf("unmapped launch refusal: %v", err)
			}
			return int64(wall / time.Second)
		},
		"sessionGrantsText": func(tb testing.TB, a []any) any {
			list, ok := a[2].([]any)
			if !ok {
				tb.Fatalf("extra grants are %T, want a list", a[2])
			}
			specs := []string{}
			for _, item := range list {
				rec, ok := item.(map[string]any)
				if !ok {
					tb.Fatalf("grant %v is not a record", item)
				}
				specs = append(specs, fmt.Sprintf("%s=%s:%d", sketchtest.Field[string](tb, rec, "effect"),
					sketchtest.Field[string](tb, rec, "scope"), sketchtest.Field[int64](tb, rec, "budget")))
			}
			gs, err := sessionNewGrants(sketchtest.Str(tb, a, 0), specs, sketchtest.Int(tb, a, 1))
			switch {
			case err == nil:
				return grantList(gs)
			case strings.Contains(err.Error(), "unknown --preset"):
				return "unknown-preset"
			case strings.Contains(err.Error(), "no grants"):
				return "no-grants"
			}
			tb.Fatalf("unmapped session grant refusal: %v", err)
			return nil
		},
		"outcomeClass": func(tb testing.TB, a []any) any {
			return outcomeFor(1, 2, plainCheck, sketchtest.Bool(tb, a, 0)).Outcome.Class
		},
		"outcomeCategory": func(tb testing.TB, a []any) any {
			return outcomeFor(1, 2, plainCheck, sketchtest.Bool(tb, a, 0)).Outcome.ErrorCategory
		},
		"entriesFrom": func(tb testing.TB, a []any) any {
			first := sketchtest.Int(tb, a, 0)
			return outcomeFor(first, first, plainCheck, true).Entries.From
		},
		"entriesTo": func(tb testing.TB, a []any) any {
			return outcomeFor(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1), plainCheck, true).Entries.To
		},
		"outcomeRule": func(tb testing.TB, a []any) any {
			quoted := sketchtest.Str(tb, a, 0)
			argv := strings.Fields(quoted)
			words := make([]string, len(argv))
			for i, w := range argv {
				words[i] = shellQuote(w)
			}
			if strings.Join(words, " ") != quoted {
				tb.Fatalf("row argv %q is not shell-safe words; quoting stays Go", quoted)
			}
			c := store.StartCheck{Name: "c", Argv: argv, Cwd: sketchtest.Str(tb, a, 2), Unsandboxed: sketchtest.Bool(tb, a, 1)}
			return outcomeFor(1, 2, c, true).Grading.Rule
		},
	}, 85)
	t.Logf("evaluated %d policy-law rows", n)
}
