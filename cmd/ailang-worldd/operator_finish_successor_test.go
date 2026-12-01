package main

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

// A clean worktree can contain an exact retained commit. Unless successor
// evidence is explicitly admitted, neither review nor the signed private
// preparation entry may treat it as a new finish.
func TestOperatorFinishSuccessorAdmissionRefused(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	f := newFinishFixture(t)
	ctx := activationTestContext(t)
	world, err := store.Open(f.db)
	if err != nil {
		t.Fatal(err)
	}
	if err := world.Close(); err != nil {
		t.Fatal(err)
	}
	f.gitOutput("-C", f.wt, "branch", f.rep.Start.Base.Branch, f.before)
	f.gitOutput("-C", f.wt, "add", "--", "a.go", "b.go", "gen.txt")
	f.gitOutput("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "retained")
	g, clean := operatorFinishFixtureSnapshot(t, f)
	if clean.Head == f.before || len(clean.Paths) != 0 {
		t.Fatalf("want clean retained HEAD different from the start: %+v", clean)
	}
	bare := filepath.Join(f.root, "remote.git")
	f.gitOutput("clone", "-q", "--local", "--bare", "--", filepath.Join(f.root, "repo"), bare)
	refs := func() string {
		return f.gitOutput("--git-dir="+bare, "for-each-ref", "--format=%(refname) %(objectname)")
	}
	remoteBefore := refs()
	if remoteBefore == "" {
		t.Fatal("fixture bare remote has no refs")
	}
	snapshot := func(t *testing.T) [32]byte {
		t.Helper()
		return finishRecordFixtureFiles(t, f.db, f.health.CredentialsDB,
			filepath.Join(f.wt, ".git"), filepath.Join(g.admin, "HEAD"), filepath.Join(g.admin, "index"),
			filepath.Join(g.admin, "gitdir"), filepath.Join(g.admin, "commondir"), filepath.Join(g.common, "config"),
			filepath.Join(g.common, "refs", "heads", f.rep.Start.Branch))
	}
	assertUnchanged := func(t *testing.T, before [32]byte) {
		t.Helper()
		if snapshot(t) != before || strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-parse", "HEAD")) != clean.Head ||
			refs() != remoteBefore || f.checks != 0 || f.outcomes != 0 || len(f.seam.calls)+len(f.requests)+len(f.scopes)+len(f.finishRecords) != 0 {
			t.Fatal("refusal changed the retained commit or finish evidence")
		}
	}
	t.Run("empty-review", func(t *testing.T) {
		in := operatorFinishInputs{report: f.rep, git: g, world: f.db, profile: &broker.ExecProfile{},
			manifest: store.OperatorFinishReview{Base: f.rep.Start.Base, Commit: store.OperatorLocalCommit{Message: "Fresh review"}}}
		before := snapshot(t)
		if _, err := in.frozen(ctx); !errors.Is(err, errOperatorFinishReview) {
			t.Fatalf("clean retained HEAD: want the review refusal, got %v", err)
		}
		assertUnchanged(t, before)
	})
	t.Run("signed-empty-preparation", func(t *testing.T) {
		// If a later caller were to bypass review, an otherwise valid
		// signed action over this clean snapshot still cannot run checks.
		_, w, _ := operatorLocalFinishOn(t, f, g, clean, nil)
		if !w.prep.claimed() || !w.boundManifest(w.generation) {
			t.Fatal("fixture did not enter with a verified claimed action")
		}
		before, j := snapshot(t), operatorFinishJournal(t, w)
		if err := runEpisodeFinishWithPrep(ctx, w); !errors.Is(err, errOperatorFinishFence) {
			t.Fatalf("signed empty preparation: want the worktree fence, got %v", err)
		}
		if !reflect.DeepEqual(j, operatorFinishJournal(t, w)) {
			t.Fatal("refusal changed the signed action's journal")
		}
		assertUnchanged(t, before)
	})
}
