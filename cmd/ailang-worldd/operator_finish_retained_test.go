package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func seedRetainedFinishHistory(t *testing.T, path string, rep daemon.EpisodeReport, check store.StartCheck, head string, output ...checkrun.Result) []byte {
	t.Helper()
	ctx := activationTestContext(t)
	result := checkrun.Result{}
	if len(output) != 0 {
		result = output[0]
	}
	raw := recordFixtureJSON(t, finishOutcome(rep, check, result, true))
	canonical, _, err := parseTaskOutcome(raw)
	if err != nil {
		t.Fatal(err)
	}
	wire := makeOneObjectCommit(taskOutcomeObject(canonical), 2, 1, head, head, head, taskOutcomeWrittenBy)
	parse := func(s string) hashref.HashRef {
		t.Helper()
		h, err := hashref.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	w, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	prior := store.World{Ref: parse(wire.ObservedHead), Revision: 1, StateRoot: parse(wire.ObservedHead), LogHead: parse(wire.Entry.Header.PrevEntryHash)}
	if err := w.PutWorld(ctx, prior); err != nil {
		t.Fatal(err)
	}
	if err := w.SelectHead(ctx, prior.Ref); err != nil {
		t.Fatal(err)
	}
	o, next, hdr := wire.Objects[0], wire.NextWorld, wire.Entry.Header
	obj := store.Object{Hash: parse(o.Hash), InterfaceHash: parse(o.InterfaceHash), SemanticID: o.SemanticID, Provenance: o.Provenance, Payload: o.Payload}
	if err := w.Commit(ctx, store.Commit{ObservedHead: prior.Ref, Objects: []store.Object{obj},
		NextWorld: store.World{Ref: parse(next.Ref), Revision: next.Revision, StateRoot: parse(next.StateRoot), LogHead: parse(next.LogHead)},
		Entry: store.LogEntry{EntryHash: parse(wire.Entry.EntryHash), TransitionRef: parse(wire.Entry.TransitionRef),
			Header: store.LogHeader{EntryIndex: hdr.EntryIndex, SemanticsEpoch: hdr.SemanticsEpoch, TransitionFn: parse(hdr.TransitionFn),
				Interpreter: parse(hdr.Interpreter), PrevEntryHash: parse(hdr.PrevEntryHash), WrittenBy: hdr.WrittenBy}}}); err != nil {
		t.Fatal(err)
	}
	return recordFixtureJSON(t, wire)
}

func TestOperatorFinishRetainedWalkthrough(t *testing.T) {
	x := newFinishRouteWithHistory(t, true)
	f, ctx, start, request := x.f, x.ctx, x.start, x.request
	var draws byte
	f.env.terminal.random = func(out []byte) error {
		draws++
		for i := range out {
			out[i] = draws
		}
		return nil
	}
	key := approvaltest.NewSigner(73)
	seedApprover(t, f.creds, "retained-operator", key.PublicKey(), f.now-1)
	read := func(id string) store.OperatorActionRow {
		t.Helper()
		row, err := f.db.OperatorAction(ctx, id, f.now)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	type testStatus struct {
		ID, Href, StatusHref, State, ConfirmHref, Reason, LocalCommit string
		Checks                                                        []struct{ Name, Result string }
	}
	review := func(command, headline string) ([]string, int64) {
		t.Helper()
		var out struct {
			Outcome, Text       string
			Argv                []string
			CatalogueGeneration int64
		}
		request("GET", "/surface/verb.json?q="+url.QueryEscape(command), nil, &out)
		if out.Outcome != "review" || !strings.HasPrefix(out.Text, headline) {
			t.Fatalf("review: %+v", out)
		}
		return out.Argv, out.CatalogueGeneration
	}
	submit := func(payload map[string]any) testStatus {
		t.Helper()
		var out testStatus
		request("POST", "/surface/operator-actions", payload, &out)
		return out
	}
	prepare := func(status testStatus) {
		t.Helper()
		row := read(status.ID)
		if row.State != "requested" || row.V3ID != "" || row.ApprovedBy != "" {
			t.Fatalf("action was not inert: %s v3=%q", row.State, row.V3ID)
		}
		*x.activeID, *x.statusHref = row.ID, status.StatusHref
		msg, err := approval.OperatorActionMessage([32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		request("POST", status.Href+"/confirm", map[string]any{"v": 1, "digest": hex.EncodeToString(row.Digest), "sshsig": string(key.Sign(approval.OperatorActionNamespace, msg))}, nil)
	}
	turn := func() error {
		bound, stop := f.env.operatorContext(activationTestBudget)
		defer stop()
		return f.env.consumeFinish(bound, f.c, f.h, f.src)
	}
	advance := func() {
		t.Helper()
		if err := turn(); err != nil {
			t.Fatal(err)
		}
	}
	card := func(action store.OperatorActionRow) store.OperatorFinishCard {
		t.Helper()
		card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(action))
		if err != nil {
			t.Fatal(err)
		}
		return card
	}
	journal := func(action store.OperatorActionRow) store.OperatorFinishJournal {
		t.Helper()
		j, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(action))
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	git := func(args ...string) string { return presetGit(t, x.repo, append([]string{"-C", f.path()}, args...)...) }
	admin := git("rev-parse", "--absolute-git-dir")
	probe := finishRechecks{f: f, start: start, bare: x.bare, trace: x.trace, effectTrace: x.effectTrace, checks: x.checks, outcomes: x.outcomes}
	snapshot := func(status testStatus) [6]string {
		t.Helper()
		refs := presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
		filePaths := []string{filepath.Join(f.path(), ".git"), filepath.Join(admin, "HEAD"),
			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"), filepath.Join(f.home, "gh-call-log"),
			filepath.Join(f.path(), "extra-change"), filepath.Join(f.path(), x.filename), filepath.Join(admin, "logs", "HEAD"),
			filepath.Join(x.repo.repo, ".git", "config"), filepath.Join(x.repo.repo, ".git", "packed-refs"),
			filepath.Join(x.repo.repo, ".git", "refs", "heads", start.Base.Branch)}
		files := make([]string, len(filePaths))
		for i, path := range filePaths {
			data, err := os.ReadFile(path)
			switch {
			case err == nil:
				info, err := os.Lstat(path)
				if err != nil {
					t.Fatal(err)
				}
				files[i] = fmt.Sprintf("%o:%d:%s", info.Mode(), bytes.Count(data, []byte{'\n'}), serviceHash(data))
			case errors.Is(err, os.ErrNotExist):
				files[i] = "absent"
			default:
				t.Fatal(err)
			}
		}
		state := probe.state(t)
		db := finishRecordFixtureFiles(t, f.creds, f.c.World)
		return [6]string{strings.Join(state[:], "|"), probe.cardRows(t), strings.Join(files, " ") + git("rev-parse", "HEAD"), refs,
			request("GET", status.StatusHref, nil, nil), hex.EncodeToString(db[:])}
	}
	command := "episode finish " + start.Episode + " --preset " + start.Preset.Name + " --confirm-on-surface"
	payload := func(cmd, headline, operation string) map[string]any {
		argv, generation := review(cmd, headline)
		return map[string]any{"argv": argv, "operationId": operation, "catalogueGeneration": generation, "task": ""}
	}
	priorPayload := payload(command, "Prepare local commit", strings.Repeat("3", 32))
	priorStatus := submit(priorPayload)
	prepare(priorStatus)
	advance()
	// The real MCP workspace-exec adds its invocation to the report after
	// the original signed review. The World outcome above retains its original bytes.
	x.rep.TotalCalls++
	x.rep.CallsByTool = map[string]int{"workspace-exec": 1}
	advance()
	oldCard := card(read(priorStatus.ID))
	localEffects := serviceFileHash(x.effectTrace)
	f.now = oldCard.ExpiresAt
	if f.now >= f.self.ExpiresAt {
		t.Fatalf("fixture session expired with card %d >= %d", f.now, f.self.ExpiresAt)
	}
	advance()
	prior := read(priorStatus.ID)
	kept := journal(prior)
	if prior.State != "expired" || len(kept.Checks) != 1 || !finishWorldEvidence(ctx, f.c.World, kept.Checks[0]) || git("rev-parse", "HEAD") != oldCard.SHA {
		t.Fatalf("retained World and Git evidence missing: %s %+v", prior.State, kept)
	}
	refresh := func() {
		t.Helper()
		f.h.Catalogue = f.env.readOperatorCatalogue(f.c, f.src)
		if err := f.env.touchRunner(f.c, &f.h); err != nil {
			t.Fatal(err)
		}
	}
	ro := f.db
	in, err := f.env.finishInputs(ctx, f.c, f.src, ro, start.Episode, nil)
	if err != nil {
		t.Fatal(err)
	}
	ref, source, evidence, err := ro.OperatorFinishRetained(ctx, start.Episode)
	if err != nil {
		t.Fatal(err)
	}
	refuse := func(name string, want error, test func() error) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			before := snapshot(priorStatus)
			if err := test(); !errors.Is(err, want) || snapshot(priorStatus) != before {
				t.Fatalf("retained review refusal changed state: %v, want %v", err, want)
			}
		})
	}
	t.Run("post-check-report", func(t *testing.T) {
		_, previous, _, err := finishManifestForRow(f.c, source)
		if err != nil || previous.Report == in.manifest.Report {
			t.Fatalf("the post-check report must differ from the predecessor's review: %v", err)
		}
		before := snapshot(priorStatus)
		reviewed, err := in.retainedReview(ctx, f.c, ref, source, evidence)
		if err != nil || reviewed.Report != in.manifest.Report || snapshot(priorStatus) != before {
			t.Fatalf("fresh review did not sign the current report with retained checks: %v", err)
		}
	})
	t.Run("dirty-worktree", func(t *testing.T) {
		path := filepath.Join(f.path(), "extra-change")
		seedStartFixtureFile(t, path, []byte("unreviewed\n"))
		defer os.Remove(path)
		before := snapshot(priorStatus)
		_, err := in.retainedReview(ctx, f.c, ref, source, evidence)
		after := snapshot(priorStatus)
		if !errors.Is(err, errOperatorFinishFence) || after != before {
			for n := range after {
				if after[n] != before[n] {
					t.Logf("changed snapshot field %d", n)
				}
			}
			t.Fatalf("dirty worktree refusal changed state: %v", err)
		}
	})
	t.Run("conflicting-dirty-boundary", func(t *testing.T) {
		const state = "UPDATE operator_actions SET state=? WHERE id=?"
		f.exec(t, state, "failed", prior.ID) // no definitive no-send push reservation
		defer f.exec(t, state, "expired", prior.ID)
		original := readStartFixtureFile(t, x.change)
		seedStartFixtureFile(t, x.change, []byte("another attributed change\n"))
		defer seedStartFixtureFile(t, x.change, original)
		before := snapshot(priorStatus)
		if _, _, _, err := ro.OperatorFinishRetained(ctx, start.Episode); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("want a committed conflicting boundary: %v", err)
		}
		if ordinary, err := in.frozen(ctx); err != nil || len(ordinary.Commit.Snapshot.Paths) != 1 ||
			len(ordinary.Unattributed)+len(ordinary.Protected) != 0 {
			t.Fatalf("ordinary fallback would not admit this attributed change: %+v %v", ordinary, err)
		}
		if _, err := in.freshReview(ctx, f.c, ro); !errors.Is(err, errOperatorFinishReview) ||
			!errors.Is(err, store.ErrOperatorConflict) || snapshot(priorStatus) != before {
			t.Fatalf("conflicting boundary reached ordinary review or changed evidence: %v", err)
		}
	})
	t.Run("moved-base", func(t *testing.T) {
		baseRef := "refs/heads/" + start.Base.Branch
		if git("rev-parse", "--verify", baseRef) != start.Base.SHA || ref.SHA == start.Base.SHA {
			t.Fatal("fixture requires distinct existing base and retained commits")
		}
		git("update-ref", baseRef, ref.SHA, start.Base.SHA)
		defer git("update-ref", baseRef, start.Base.SHA, ref.SHA)
		before := snapshot(priorStatus)
		if _, err := in.retainedReview(ctx, f.c, ref, source, evidence); !errors.Is(err, errOperatorFinishFence) ||
			snapshot(priorStatus) != before {
			t.Fatalf("retained review with a moved base: %v", err)
		}
	})
	changeConfig := func(t *testing.T) {
		t.Helper()
		path := filepath.Join(in.git.common, "config")
		raw := readStartFixtureFile(t, path)
		// An allowed config change preserves semantics but invalidates the signed digest.
		seedStartFixtureFile(t, path, append(raw, []byte("\n# fixture drift\n")...))
		t.Cleanup(func() { seedStartFixtureFile(t, path, raw) })
	}
	t.Run("review-config", func(t *testing.T) {
		changeConfig(t)
		clean, _, err := in.git.snapshot(ctx, start)
		_, signed, _, decodeErr := finishManifestForRow(f.c, source)
		if err != nil || decodeErr != nil || clean.Config == signed.Commit.Snapshot.Config ||
			len(clean.Paths) != 0 || !in.baseMatches(ctx) {
			t.Fatalf("config fixture crossed a different fence: %v %v", err, decodeErr)
		}
		before := snapshot(priorStatus)
		if _, err := in.retainedReview(ctx, f.c, ref, source, evidence); !errors.Is(err, errOperatorFinishFence) ||
			snapshot(priorStatus) != before {
			t.Fatalf("retained review accepted config drift or changed evidence: %v", err)
		}
	})
	for _, arm := range []struct{ name, mode string }{{"tracked-deletion", "0"}, {"tracked-mode", "100755"}} {
		t.Run(arm.name, func(t *testing.T) {
			stat, err := os.Stat(x.change)
			if err != nil || stat.Mode()&0111 != 0 || git("ls-files", "--", x.filename) != x.filename {
				t.Fatalf("need an existing nonexecutable tracked file: %v", err)
			}
			cleanTree, _, err := in.git.snapshot(ctx, start)
			if err != nil || len(cleanTree.Paths) != 0 {
				t.Fatalf("ordinary signed snapshot was not clean: %v", err)
			}
			raw := readStartFixtureFile(t, x.change)
			restore := func() {
				if err := os.WriteFile(x.change, raw, stat.Mode().Perm()); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(x.change, stat.Mode().Perm()); err != nil {
					t.Fatal(err)
				}
			}
			t.Cleanup(restore)
			if arm.mode == "0" {
				err = os.Remove(x.change)
			} else {
				err = os.Chmod(x.change, stat.Mode().Perm()|0100)
			}
			if err != nil {
				t.Fatal(err)
			}
			before := snapshot(priorStatus)
			_, refusal := in.retainedReview(ctx, f.c, ref, source, evidence)
			dirty, _, snapErr := in.git.snapshot(ctx, start)
			if !errors.Is(refusal, errOperatorFinishFence) || snapErr != nil || len(dirty.Paths) != 1 ||
				dirty.Paths[0].Path != x.filename || dirty.Paths[0].Mode != arm.mode || snapshot(priorStatus) != before {
				t.Fatalf("tracked-only change passed retained review or changed evidence: %v, %v, %+v", refusal, snapErr, dirty.Paths)
			}
			ordinary, err := in.frozen(ctx)
			if err != nil || !reflect.DeepEqual(ordinary.Commit.Snapshot, dirty) || len(ordinary.Unattributed)+len(ordinary.Protected) != 0 ||
				snapshot(priorStatus) != before {
				t.Fatalf("ordinary review did not describe the deliberate tracked change: %v", err)
			}
			restore()
			afterRestore := snapshot(priorStatus)
			work := operatorFinishWork{git: in.git, report: in.report, manifest: ordinary}
			if _, err := work.inputs(ctx); !errors.Is(err, errOperatorFinishReview) || snapshot(priorStatus) != afterRestore {
				t.Fatalf("ordinary preparation accepted drift from its approved tracked change: %v", err)
			}
		})
	}
	t.Run("head", func(t *testing.T) {
		_, m, _, err := finishManifestForRow(f.c, source)
		if err != nil {
			t.Fatal(err)
		}
		g := in.git
		g.bin = x.repo.git
		name, email, _ := strings.Cut(m.Commit.Committer, " <")
		env := []string{"GIT_AUTHOR_NAME=" + start.Agent + " via AILANG World", "GIT_AUTHOR_EMAIL=ailang-world@invalid",
			"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + strings.TrimSuffix(email, ">"),
			"GIT_AUTHOR_DATE=2002-01-02T03:04:05Z", "GIT_COMMITTER_DATE=2002-01-02T03:04:05Z"}
		tree := strings.TrimPrefix(evidence.CommitKey.Identity, source.ID+":")
		raw, err := g.git(ctx, strings.NewReader(m.Commit.Message), env,
			"-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit-tree", tree, "-p", m.Commit.Snapshot.Head, "-F", "-")
		other := strings.TrimSpace(raw)
		if err != nil || other == ref.SHA {
			t.Fatalf("wanted another matching commit identity: %q %v", other, err)
		}
		git("update-ref", m.Commit.Snapshot.Branch, other, ref.SHA)
		defer git("update-ref", m.Commit.Snapshot.Branch, ref.SHA, other)
		if got, err := in.git.inspectCommit(ctx, m.Commit, tree, start.Agent); err != nil || got != other {
			t.Fatalf("the alternate commit must otherwise pass inspection: %q %v", got, err)
		}
		before := snapshot(priorStatus)
		_, err = in.retainedReview(ctx, f.c, ref, source, evidence)
		if !errors.Is(err, errOperatorFinishFence) || snapshot(priorStatus) != before {
			t.Fatalf("HEAD refusal changed state: %v", err)
		}
	})
	refuse("check-digest", errOperatorFinishReview, func() error {
		changed := in
		changed.manifest.Checks = slices.Clone(in.manifest.Checks)
		changed.manifest.Checks[0].Exec += "-different"
		_, err := changed.retainedReview(ctx, f.c, ref, source, evidence)
		return err
	})
	refuse("world-entry", errOperatorFinishJournalBody, func() error {
		j := evidence
		j.Checks = slices.Clone(j.Checks)
		j.Checks[0].Entry++
		_, err := in.retainedReview(ctx, f.c, ref, source, j)
		return err
	})
	refresh()
	doc := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
	_, example, found := strings.Cut(doc, "<!-- operator-finish-successor-fixture -->\n```text\n")
	example, _, closed := strings.Cut(example, "\n```")
	lines := strings.Split(strings.NewReplacer("EPISODE", start.Episode, "PRESET", start.Preset.Name, "COMMIT-SHA", oldCard.SHA,
		"CHECK-NAME", kept.Checks[0].Name, "OLD-REQUEST-ID", oldCard.Request).Replace(example), "\n")
	if !found || !closed || len(lines) != 9 || lines[0] != store.OperatorFinishRetryRemedy {
		t.Fatalf("the successor walkthrough has unexpected lines: %q", example)
	}
	var out, errOut syncBuffer
	if rc := runServiceRunner([]string{"finish-status", prior.ID}, &out, &errOut, f.env); rc != exitOK ||
		!strings.Contains(out.String(), lines[0]+"\n") || !strings.Contains(request("GET", priorStatus.Href, nil, nil), lines[0]) {
		t.Fatalf("successor remedy missing from CLI or card: %d %q %q", rc, &out, &errOut)
	}
	nextPayload := payload(lines[1], lines[2], strings.Repeat("5", 32))
	nextStatus := submit(nextPayload)
	if !strings.Contains(request("GET", nextStatus.Href, nil, nil), lines[3]) {
		t.Fatalf("unexpected action approval step: %q", lines[3])
	}
	prepare(nextStatus)
	advance()
	claimed := read(nextStatus.ID)
	if claimed.ID == prior.ID || claimed.State != "claimed" || claimed.V3ID != "" || reflect.DeepEqual(claimed.Artifact, prior.Artifact) ||
		reflect.DeepEqual(claimed.Challenge, prior.Challenge) || journal(claimed).Commit != kept.Commit {
		t.Fatalf("successor claim did not carry only the local checkpoint: %+v", claimed)
	}
	t.Run("issue-report-drift", func(t *testing.T) {
		_, signed, _, err := finishManifestForRow(f.c, claimed)
		if err != nil {
			t.Fatal(err)
		}
		x.rep.TotalCalls++
		t.Cleanup(func() { x.rep.TotalCalls-- })
		current, err := f.env.finishInputs(ctx, f.c, f.src, ro, start.Episode, nil)
		if err != nil || current.manifest.Report == signed.Report || !finishReviewInputsMatch(current.manifest, signed) {
			t.Fatalf("signed successor did not encounter isolated report drift: %v", err)
		}
		before := snapshot(nextStatus)
		if err := turn(); !errors.Is(err, errOperatorFinishReview) || snapshot(nextStatus) != before {
			t.Fatalf("issue accepted drift or changed evidence: %v", err)
		}
	})
	t.Run("carried-owner", func(t *testing.T) {
		const query = "UPDATE operator_action_steps SET owner=? WHERE action_id=? AND kind='commit'"
		f.exec(t, query, "unexpected-carried-owner", claimed.ID)
		t.Cleanup(func() { f.exec(t, query, claimed.Owner, claimed.ID) })
		before := snapshot(nextStatus)
		if err := turn(); !errors.Is(err, errOperatorFinishJournalBody) || snapshot(nextStatus) != before {
			t.Fatalf("issue accepted a different commit owner or changed evidence: %v", err)
		}
	})
	t.Run("carried-open-check", func(t *testing.T) {
		identity := claimed.ID + ":01"
		f.exec(t, "INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at) VALUES('checks',?,?,'reserved',1,?,?)",
			identity, claimed.ID, claimed.Owner, f.now)
		t.Cleanup(func() { f.exec(t, "DELETE FROM operator_action_steps WHERE kind='checks' AND identity=?", identity) })
		before := snapshot(nextStatus)
		if err := turn(); !errors.Is(err, errOperatorFinishJournalBody) || snapshot(nextStatus) != before {
			t.Fatalf("issue accepted an extra open check or changed evidence: %v", err)
		}
	})
	for _, arm := range []string{"local-receipt-sha", "local-reserved-phase"} {
		t.Run(arm, func(t *testing.T) {
			action, manifest, generation, err := finishManifestForRow(f.c, claimed)
			if err != nil {
				t.Fatal(err)
			}
			prep, err := verifyOperatorFinishPrep(ctx, ro, action, f.now, operatorPreparationCAS(claimed), claimed.Owner)
			if err != nil || !prep.claimed() || manifest.Successor == nil {
				t.Fatalf("need the verified successor claim: %v", err)
			}
			receipt := recordFixtureJSON(t, kept.Commit)
			const change = "UPDATE operator_action_steps SET phase=?,receipt=? WHERE action_id=? AND kind='commit'"
			t.Cleanup(func() { f.exec(t, change, "observed", receipt, claimed.ID) })
			if arm == "local-receipt-sha" {
				wrong := kept.Commit
				wrong.SHA = start.Base.SHA // another real commit, distinct from the retained HEAD
				f.exec(t, change, "observed", recordFixtureJSON(t, wrong), claimed.ID)
			} else {
				f.exec(t, change, "reserved", nil, claimed.ID)
			}
			w := operatorFinishWork{prep: prep, generation: generation, manifest: manifest, report: in.report, read: ro}
			before := snapshot(nextStatus)
			if err := runEpisodeFinishWithPrep(ctx, w); !errors.Is(err, errOperatorFinishUncertain) || snapshot(nextStatus) != before {
				t.Fatalf("successor accepted the changed local receipt or changed state: %v", err)
			}
		})
	}
	t.Run("carried-receipt", func(t *testing.T) {
		const update = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'"
		mutated := kept.Checks[0]
		mutated.Entry++
		f.exec(t, update, recordFixtureJSON(t, mutated), claimed.ID)
		defer f.exec(t, update, recordFixtureJSON(t, kept.Checks[0]), claimed.ID)
		before := snapshot(nextStatus)
		if err := turn(); !errors.Is(err, errOperatorFinishJournalBody) || snapshot(nextStatus) != before {
			t.Fatalf("changed carry checkpoint issued a card or wrote evidence: %v", err)
		}
	})
	t.Run("duplicate-operation", func(t *testing.T) {
		before := snapshot(nextStatus)
		if got := submit(nextPayload); got.ID != nextStatus.ID || got.StatusHref != nextStatus.StatusHref ||
			submit(priorPayload).ID != priorStatus.ID || snapshot(nextStatus) != before {
			t.Fatal("duplicate operation changed either action's durable identity or evidence")
		}
	})
	t.Run("old-card", func(t *testing.T) {
		// Isolate the linkage from clock/outcome checks while the old V3 row is
		// still pending and before the fresh card supersedes it.
		now := f.now
		f.now = oldCard.ExpiresAt - 1
		defer func() { f.now = now }()
		before := snapshot(nextStatus)
		assertStaleFinishCard(t, x, key, oldCard, lines[7], "belongs to a World app finish that no longer awaits it")
		if snapshot(nextStatus) != before || journal(read(nextStatus.ID)).Push != "" || !reflect.DeepEqual(read(prior.ID), prior) {
			t.Fatal("old card affected successor or predecessor authorization")
		}
	})
	advance()
	next := read(nextStatus.ID)
	fresh := card(next)
	j := journal(next)
	requestLine := strings.ReplaceAll(lines[6], "NEW-REQUEST-ID", fresh.Request)
	request("GET", nextStatus.StatusHref, nil, &nextStatus)
	if next.State != "awaiting-pr-confirmation" || next.V3ID != fresh.Request || fresh.Request == oldCard.Request ||
		fresh.Challenge == oldCard.Challenge || fresh.SHA != oldCard.SHA || j.Commit != kept.Commit || !reflect.DeepEqual(j.Checks, kept.Checks) ||
		j.Push != "" || *x.checks != 1 || *x.outcomes != 1 || git("rev-list", "--count", start.Base.SHA+"..HEAD") != "1" ||
		serviceFileHash(x.effectTrace) != localEffects || nextStatus.ConfirmHref != requestLine || len(nextStatus.Checks) != 1 || nextStatus.Checks[0].Name != kept.Checks[0].Name ||
		nextStatus.Checks[0].Result != kept.Checks[0].Result || !reflect.DeepEqual(read(prior.ID), prior) {
		t.Fatalf("successor changed local work or reused authority: %s, %+v", next.State, nextStatus)
	}
	out, errOut = syncBuffer{}, syncBuffer{}
	argv := strings.Fields(strings.ReplaceAll(lines[4], "NEW-ACTION-ID", next.ID))
	refusal, validRefusal := strings.CutPrefix(lines[8], "Conflict: ")
	if !validRefusal {
		t.Fatalf("printed refusal has no Conflict class: %q", lines[8])
	}
	if len(argv) < 4 || runServiceRunner(argv[3:], &out, &errOut, f.env) != exitOK || !strings.Contains(out.String(), "\n"+lines[5]+"\n") {
		t.Fatalf("printed retained check was not displayed: %q %q", &out, &errOut)
	}
	request("GET", requestLine, nil, nil)
	before := snapshot(nextStatus)
	assertStaleFinishCard(t, x, key, oldCard, lines[7], refusal)
	if snapshot(nextStatus) != before {
		t.Fatal("the printed stale card attempt changed state")
	}
	t.Run("duplicate-delivery", func(t *testing.T) {
		oldDraws, before, state := draws, snapshot(nextStatus), probe.state(t)
		f.exec(t, "DELETE FROM verb_requests WHERE request_id=?", fresh.Request)
		advance()
		stored, found, err := f.db.VerbRequest(ctx, fresh.Request)
		after, observed := snapshot(nextStatus), probe.state(t)
		if err != nil || !found || !reflect.DeepEqual(stored, fresh.Row(start.Episode)) || draws != oldDraws ||
			!slices.Equal(after[1:5], before[1:5]) || !slices.Equal(observed[1:], state[1:]) ||
			!reflect.DeepEqual(card(read(next.ID)), fresh) || !reflect.DeepEqual(read(next.ID), next) {
			t.Fatalf("restart did not deliver the one frozen successor card: %v", err)
		}
	})
	finishFixtureRow(t, "new-card-authorized", func(t *testing.T) {
		probe.request, probe.objects = request, x.objects
		probe.signVerb = func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }
		verb, _ := probe.confirmFinishCard(t, next, fresh)
		f.now = fresh.CreatedAt + 20
		t.Run("dirty-before-readback", func(t *testing.T) {
			path := filepath.Join(f.path(), "extra-change")
			seedStartFixtureFile(t, path, []byte("late unreviewed change\n"))
			defer os.Remove(path)
			before := snapshot(nextStatus)
			if err := turn(); !errors.Is(err, errOperatorFinishPreDispatch) || snapshot(nextStatus) != before {
				t.Fatalf("dirty successor crossed F6 or changed evidence: %v", err)
			}
		})
		t.Run("config-before-readback", func(t *testing.T) {
			changeConfig(t)
			before := snapshot(nextStatus)
			if err := turn(); !errors.Is(err, errOperatorFinishPreDispatch) || snapshot(nextStatus) != before {
				t.Fatalf("config drift crossed F6 or changed evidence: %v", err)
			}
		})
		advance()
		reserved := journal(read(next.ID))
		if reserved.Push != fresh.Request+"@"+verb.DecisionRef || reserved.PushKey.Version != store.OperatorFinishPushAdmitted ||
			journal(prior).Push != "" || !reflect.DeepEqual(read(prior.ID), prior) {
			t.Fatalf("fresh approval did not bind only its own reservation: %+v", reserved)
		}
	})
	t.Run("newest-terminal-remedy", func(t *testing.T) {
		f.now = fresh.ExpiresAt
		advance()
		latest := read(next.ID)
		if latest.State != "expired" || prior.State != "expired" {
			t.Fatalf("need both cards terminal: %s %s", prior.State, latest.State)
		}
		refresh()
		beforeOld, beforeNew := snapshot(priorStatus), snapshot(nextStatus)
		for _, display := range []struct {
			status testStatus
			offer  bool
		}{{priorStatus, false}, {nextStatus, true}} {
			var out, errOut syncBuffer
			rc := runServiceRunner([]string{"finish-status", display.status.ID}, &out, &errOut, f.env)
			if rc != exitOK || strings.Contains(out.String(), store.OperatorFinishRetryRemedy) != display.offer ||
				strings.Contains(request("GET", display.status.Href, nil, nil), store.OperatorFinishRetryRemedy) != display.offer {
				t.Fatalf("action %s remedy want %t: %d %q %q", display.status.ID, display.offer, rc, &out, &errOut)
			}
		}
		if snapshot(priorStatus) != beforeOld || snapshot(nextStatus) != beforeNew {
			t.Fatal("terminal card and CLI reads changed finish evidence")
		}
	})
}

func assertStaleFinishCard(t *testing.T, x *finishRoute, key *approvaltest.Signer, card store.OperatorFinishCard, path, reason string) {
	t.Helper()
	digest, _ := hex.DecodeString(card.Digest)
	challenge, _ := hex.DecodeString(card.Challenge)
	msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	raw := recordFixtureJSON(t, map[string]any{"v": 1, "digest": card.Digest, "sshsig": string(key.Sign(approval.VerbNamespace, msg))})
	req, err := http.NewRequestWithContext(x.ctx, "POST", x.srv.URL+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", x.origin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	res, err := x.srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusConflict || !strings.Contains(string(body), `"error":"Conflict"`) || !strings.Contains(string(body), reason) {
		t.Fatalf("stale signed V3 card: %s %s (%v)", res.Status, body, err)
	}
}
