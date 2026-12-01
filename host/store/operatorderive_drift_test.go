package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 follow-up B (coding-standards S3, D-WORLD-127): the operator runner's derivations are
// bound to design_docs/sketches/operatoraction.ail by replaying the sketch's own rows through
// OperatorHeartbeat.Available, OperatorLaunchSnapshot.ProcessStatus, OperatorHeartbeat.StartReview,
// OperatorHeartbeat.FinishReview, OperatorFinishJournal.RemoteStatus, OperatorFinishPRNumber,
// OperatorMintInput.Resolution, OperatorStartReview.Action and OperatorFinishReview.Action.

var lowerHex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

func pick(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

func factNames(a approval.OperatorAction) string {
	names := make([]string, 0, len(a.Resolution))
	for _, f := range a.Resolution {
		names = append(names, f.Name)
	}
	return strings.Join(names, ",")
}

func oversizeCatalogue() []byte {
	return append([]byte(`{"x":"`), bytes.Repeat([]byte("x"), 16*approval.MaxOperatorActionBytes)...)
}

func TestOperatorDerivationLaws(t *testing.T) {
	all := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "operatoraction.ail"), "sketches/operatoraction")
	laws := sketchtest.Pick(t, all, "runnerAvailable", "launchProcessStatus", "startReviewFound", "finishReviewFound",
		"finishPushLine", "finishRemoteLine", "finishPRNumber", "mintResolution", "startActionShape", "finishActionShape")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"runnerAvailable": func(tb testing.TB, a []any) any {
			h := OperatorHeartbeat{Protocol: int(sketchtest.Int(tb, a, 0)), Build: "build-1",
				Owner:  OperatorOwner{Generation: sketchtest.Int(tb, a, 2), Nonce: pick(sketchtest.Bool(tb, a, 3), "nonce", "")},
				SeenAt: sketchtest.Int(tb, a, 4), Readiness: sketchtest.Str(tb, a, 6)}
			return h.Available(pick(sketchtest.Bool(tb, a, 1), "build-1", "build-2"), sketchtest.Str(tb, a, 7), sketchtest.Int(tb, a, 5))
		},
		"launchProcessStatus": func(tb testing.TB, a []any) any {
			s := OperatorLaunchSnapshot{NoSpawn: sketchtest.Bool(tb, a, 0), Phase: sketchtest.Str(tb, a, 1),
				Receipt: OperatorLaunchReceipt{Status: sketchtest.Str(tb, a, 2), PID: 42, Birth: "t0"}}
			return s.ProcessStatus(func(pid int) (string, bool) {
				if pid != 42 {
					tb.Fatalf("read pid %d, want the receipt's 42", pid)
				}
				return pick(sketchtest.Bool(tb, a, 4), "t0", "t1"), sketchtest.Bool(tb, a, 3)
			})
		},
		"startReviewFound": func(tb testing.TB, a []any) any {
			const preset = "codex-preset"
			var h OperatorHeartbeat
			switch {
			case sketchtest.Bool(tb, a, 0):
				h.Catalogue = oversizeCatalogue()
			case !sketchtest.Bool(tb, a, 1):
				h.Catalogue = []byte("not json")
			default:
				key := pick(sketchtest.Bool(tb, a, 2), preset, "other")
				v := OperatorStartReview{Start: EpisodeStart{Preset: StartPreset{Name: pick(sketchtest.Bool(tb, a, 3), preset, "other")},
					Agent: sketchtest.Str(tb, a, 4)}}
				h.Catalogue, _ = json.Marshal(map[string]OperatorStartReview{key: v})
			}
			v, err := h.StartReview(preset)
			if (err == nil) != (v.Start.Preset.Name == preset) {
				tb.Fatalf("StartReview returned %+v, %v", v.Start.Preset, err)
			}
			return err == nil
		},
		"finishReviewFound": func(tb testing.TB, a []any) any {
			const episode, preset = "ep-1", "p-1"
			var h OperatorHeartbeat
			switch {
			case sketchtest.Bool(tb, a, 0):
				h.Catalogue = oversizeCatalogue()
			case !sketchtest.Bool(tb, a, 1):
				h.Catalogue = []byte("not json")
			case !sketchtest.Bool(tb, a, 2):
				h.Catalogue = []byte(`{"other":{}}`)
			default:
				entry := OperatorFinishReview{Episode: pick(sketchtest.Bool(tb, a, 4), episode, "other"),
					Preset: pick(sketchtest.Bool(tb, a, 5), preset, "other")}
				h.Catalogue, _ = json.Marshal(map[string]map[string]OperatorFinishReview{
					OperatorFinishCatalogueKey: {pick(sketchtest.Bool(tb, a, 3), episode, "ep-2"): entry}})
			}
			_, err := h.FinishReview(episode, preset)
			return err == nil
		},
		"finishPushLine": func(tb testing.TB, a []any) any {
			j := OperatorFinishJournal{
				Commit:    OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
				PushPhase: sketchtest.Str(tb, a, 2),
				PushKey:   OperatorStepKey{Version: sketchtest.Int(tb, a, 3)},
			}
			return j.PushStatus(sketchtest.Str(tb, a, 1), sketchtest.Bool(tb, a, 4), sketchtest.Bool(tb, a, 5))
		},
		"finishRemoteLine": func(tb testing.TB, a []any) any {
			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
				Pushed:    OperatorFinishPushed{Ref: sketchtest.Str(tb, a, 1)},
				PR:        OperatorFinishPR{State: sketchtest.Str(tb, a, 4), ID: pick(sketchtest.Bool(tb, a, 7), "PR_id", "")},
				RecordRef: pick(sketchtest.Bool(tb, a, 5), "sha256:rec", ""), PRPending: sketchtest.Bool(tb, a, 6)}
			return j.RemoteStatus(sketchtest.Str(tb, a, 2), sketchtest.Str(tb, a, 3), sketchtest.Int(tb, a, 8), sketchtest.Int(tb, a, 9), sketchtest.Bool(tb, a, 10))
		},
		"finishPRNumber": func(tb testing.TB, a []any) any {
			return int64(OperatorFinishPRNumber(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1)))
		},
		"mintResolution": func(tb testing.TB, a []any) any {
			in := OperatorMintInput{Attempt: OperatorMintAttempt{Catalogue: sketchtest.Int(tb, a, 0)},
				Profile:   approval.ProfileRef{Digest: sketchtest.Str(tb, a, 2), Project: sketchtest.Str(tb, a, 3)},
				TokenPath: sketchtest.Str(tb, a, 4), Start: EpisodeStart{Episode: "ep-1", StartedAt: "2026-11-30T10:00:00Z"}}
			if err := json.Unmarshal([]byte(sketchtest.Str(tb, a, 1)), &in.Grants); err != nil {
				tb.Fatalf("grants %q: %v", sketchtest.Str(tb, a, 1), err)
			}
			facts, err := in.Resolution()
			if err != nil {
				tb.Fatal(err)
			}
			// StartedAt never moves the digest; any other start field does.
			later, moved := in, in
			later.Start.StartedAt = "2026-12-01T00:00:00Z"
			moved.Start.Agent = "codex"
			lf, _ := later.Resolution()
			mf, _ := moved.Resolution()
			lines := make([]string, 0, len(facts))
			for i, f := range facts {
				if f.Name == "mint_start" {
					if !lowerHex64.MatchString(f.Value) || lf[i].Value != f.Value || mf[i].Value == f.Value {
						tb.Fatalf("mint_start %q (later %q, moved %q): want a StartedAt-blind sha256 of the start", f.Value, lf[i].Value, mf[i].Value)
					}
					lines = append(lines, "mint_start=*")
					continue
				}
				lines = append(lines, f.Name+"="+f.Value)
			}
			return strings.Join(lines, "|")
		},
		"startActionShape": func(tb testing.TB, a []any) any {
			episode := sketchtest.Str(tb, a, 0)
			v := OperatorStartReview{Start: EpisodeStart{Preset: StartPreset{Name: "p-1"}, Agent: "codex"},
				Sessions: sketchtest.Str(tb, a, 1), Workspace: sketchtest.Str(tb, a, 2)}
			act, err := v.Action(episode, "# task\n", sketchtest.Int(tb, a, 3))
			if err != nil {
				tb.Fatal(err)
			}
			branch := ""
			for _, line := range strings.Split(act.Review, "\n") {
				if rest, ok := strings.CutPrefix(line, "New worktree "); ok {
					wt, br, _ := strings.Cut(rest, " on ")
					if wt != mintFact(act, "worktree_path") {
						tb.Fatalf("review worktree %q, fact %q", wt, mintFact(act, "worktree_path"))
					}
					branch = br
				}
			}
			return strings.Join([]string{"kind=" + act.Kind, fmt.Sprintf("headless=%t", act.Options.Headless), "branch=" + branch,
				"worktree=" + mintFact(act, "worktree_path"), "token=" + mintFact(act, "mint_token_path"),
				"catalogue=" + mintFact(act, "mint_catalogue"), "facts=" + factNames(act)}, "|")
		},
		"finishActionShape": func(tb testing.TB, a []any) any {
			v := OperatorFinishReview{Episode: sketchtest.Str(tb, a, 0), Preset: "p-1", Store: "/s/world.db"}
			act, err := v.Action(sketchtest.Int(tb, a, 1), sketchtest.Bool(tb, a, 2))
			if err != nil {
				tb.Fatal(err)
			}
			first, _, _ := strings.Cut(act.Review, "\n")
			return strings.Join([]string{"kind=" + act.Kind, fmt.Sprintf("confirm=%t", act.Options.ConfirmOnSurface),
				fmt.Sprintf("ready=%t", act.Options.Ready), "catalogue=" + mintFact(act, "finish_catalogue"),
				"facts=" + factNames(act), "review=" + first}, "|")
		},
	}, 57)
	t.Logf("evaluated %d operator derivation rows", n)
}
