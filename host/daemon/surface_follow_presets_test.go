package daemon

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

func writePresetFile(t *testing.T, dir, filename, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, filename), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSurfaceFollowAutoIncludesPresetRepos(t *testing.T) {
	cfg, root := followFixture(t, 1) // explicit repo0 (branch: dev, charter: charter.md)
	presetsDir := filepath.Join(root, "presets")
	if err := os.Mkdir(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// Create two new preset repos: one with README.md and explicit base,
	// one without README.md and empty base (should default to "main").
	demosRepo := filepath.Join(root, "ailang-demos")
	if err := os.Mkdir(demosRepo, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demosRepo, "README.md"), []byte("# Demos\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	alphaRepo := filepath.Join(root, "Alpha_Tool")
	if err := os.Mkdir(alphaRepo, 0o700); err != nil {
		t.Fatal(err)
	}

	writePresetFile(t, presetsDir, "demos-agy.json", `{"name":"demos-agy","repo":`+mustJSON(t, demosRepo)+`,"base":"dev"}`)
	writePresetFile(t, presetsDir, "alpha-claude.json", `{"name":"alpha-claude","repo":`+mustJSON(t, alphaRepo)+`}`)

	cfg.PresetsDir = presetsDir
	d := newFollowDaemon(t, cfg)
	if d.follow == nil {
		t.Fatal("expected follow to be enabled")
	}

	repos := d.follow.config.Repos
	if len(repos) != 3 {
		t.Fatalf("got %d repos, want 3: %+v", len(repos), repos)
	}
	// Explicit surface-follow.json entry stays first with its exact settings.
	if repos[0].ID != "repo0" || repos[0].Branch != "dev" || repos[0].Charter != "charter.md" {
		t.Fatalf("explicit repo0 altered: %+v", repos[0])
	}
	// Auto-discovered preset repos are sorted deterministically by ID.
	if repos[1].ID != "ailang-demos" || repos[1].Repo != demosRepo || repos[1].Branch != "dev" || repos[1].Charter != "README.md" || repos[1].Limit != 200 {
		t.Fatalf("unexpected repos[1]: %+v", repos[1])
	}
	if repos[2].ID != "alpha-tool" || repos[2].Repo != alphaRepo || repos[2].Branch != "main" || repos[2].Charter != "" || repos[2].Limit != 200 {
		t.Fatalf("unexpected repos[2]: %+v", repos[2])
	}

	// Verify collector + publisher succeed end-to-end (including repo with empty Charter).
	startFollowTest(t, d, &followGit{})
	waitFollow(t, func() bool {
		e := d.follow.publisher.Snapshot().Envelope
		return len(e.Repos) == 3 && e.Open != nil
	})
	w := followRequest(d, "/surface/follow-status.json")
	if w.Code != 200 {
		t.Fatalf("follow-status: %d %s", w.Code, w.Body)
	}
	var status surfacefollow.StatusDocument
	if err := json.Unmarshal(w.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if len(status.Repos) != 3 || status.Repos[0].ID != "repo0" || status.Repos[1].ID != "ailang-demos" || status.Repos[2].ID != "alpha-tool" {
		t.Fatalf("unexpected status repos: %+v", status.Repos)
	}
}

func TestSurfaceFollowExplicitEntryTakesPrecedenceAndNoDuplicates(t *testing.T) {
	cfg, root := followFixture(t, 1) // explicit repo0 at <root>/repo0
	presetsDir := filepath.Join(root, "presets")
	if err := os.Mkdir(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}

	explicitRepo := filepath.Join(root, "repo0")
	// Symlink alias pointing to the exact same explicit repo directory.
	symlinkRepo := filepath.Join(root, "repo0-alias")
	if err := os.Symlink(explicitRepo, symlinkRepo); err != nil {
		t.Fatal(err)
	}

	// Preset pointing directly at repo0 with different branch/name.
	writePresetFile(t, presetsDir, "world-agy.json", `{"name":"world-agy","repo":`+mustJSON(t, explicitRepo)+`,"base":"main"}`)
	// Preset pointing at symlink alias of repo0.
	writePresetFile(t, presetsDir, "world-alias.json", `{"name":"world-alias","repo":`+mustJSON(t, symlinkRepo)+`,"base":"feature"}`)

	cfg.PresetsDir = presetsDir
	d := newFollowDaemon(t, cfg)
	if d.follow == nil {
		t.Fatal("expected follow to be enabled")
	}

	repos := d.follow.config.Repos
	if len(repos) != 1 {
		t.Fatalf("expected 1 deduplicated repo, got %d: %+v", len(repos), repos)
	}
	if repos[0].ID != "repo0" || repos[0].Branch != "dev" || repos[0].Charter != "charter.md" {
		t.Fatalf("explicit surface-follow.json settings did not win: %+v", repos[0])
	}
}

func TestSurfaceFollowMultiplePresetsSameRepoDeduplicated(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	presetsDir := filepath.Join(root, "presets")
	worldRepo := filepath.Join(root, "ailang-world")
	stateDir := filepath.Join(root, "state")
	for _, dir := range []string{presetsDir, worldRepo, stateDir} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	symlinkWorld := filepath.Join(root, "world-link")
	if err := os.Symlink(worldRepo, symlinkWorld); err != nil {
		t.Fatal(err)
	}

	// Multiple presets pointing at the same repo path (direct and via symlink).
	// Note: '-' (45) sorts before '.' (46), so world-agy-interactive.json is
	// scanned before world-agy.json; both map to the same canonical repo and
	// must collapse to a single followed entry.
	writePresetFile(t, presetsDir, "world-agy-interactive.json", `{"name":"world-agy-interactive","repo":`+mustJSON(t, worldRepo)+`,"base":"dev"}`)
	writePresetFile(t, presetsDir, "world-agy.json", `{"name":"world-agy","repo":`+mustJSON(t, worldRepo)+`,"base":"main"}`)
	writePresetFile(t, presetsDir, "world-codex.json", `{"name":"world-codex","repo":`+mustJSON(t, symlinkWorld)+`,"base":"main"}`)

	cfg := Config{
		DBPath:     filepath.Join(stateDir, "world.db"),
		BindHost:   DefaultBindHost,
		PresetsDir: presetsDir,
		ErrorLog:   &bytes.Buffer{},
	}
	d := newFollowDaemon(t, cfg)
	if d.follow == nil {
		t.Fatal("expected follow to be enabled from presetsDir alone")
	}
	if len(d.follow.config.Repos) != 1 {
		t.Fatalf("expected 1 deduplicated repo, got %d: %+v", len(d.follow.config.Repos), d.follow.config.Repos)
	}
	r := d.follow.config.Repos[0]
	if r.ID != "ailang-world" || r.Repo != worldRepo || r.Branch != "dev" || r.Limit != 200 {
		t.Fatalf("unexpected auto-followed repo: %+v", r)
	}
}

func TestSurfaceFollowPresetsFailSoftMalformedAndMissing(t *testing.T) {
	cfg, root := followFixture(t, 1) // explicit repo0
	presetsDir := filepath.Join(root, "presets")
	if err := os.Mkdir(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}

	regularFile := filepath.Join(root, "not-a-dir")
	if err := os.WriteFile(regularFile, []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	validRepo := filepath.Join(root, "valid-repo")
	if err := os.Mkdir(validRepo, 0o700); err != nil {
		t.Fatal(err)
	}

	writePresetFile(t, presetsDir, "01-malformed.json", `{not-valid-json`)
	writePresetFile(t, presetsDir, "02-empty-repo.json", `{"name":"empty","repo":""}`)
	writePresetFile(t, presetsDir, "03-relative-repo.json", `{"name":"rel","repo":"relative/repo"}`)
	writePresetFile(t, presetsDir, "04-missing-repo.json", `{"name":"missing","repo":`+mustJSON(t, filepath.Join(root, "does-not-exist"))+`}`)
	writePresetFile(t, presetsDir, "05-file-not-dir.json", `{"name":"file","repo":`+mustJSON(t, regularFile)+`}`)
	writePresetFile(t, presetsDir, "06-ignored.txt", `{"name":"txt","repo":`+mustJSON(t, validRepo)+`}`)
	writePresetFile(t, presetsDir, "07-valid.json", `{"name":"valid","repo":`+mustJSON(t, validRepo)+`,"base":"main"}`)

	cfg.PresetsDir = presetsDir
	d := newFollowDaemon(t, cfg)
	if d.follow == nil {
		t.Fatal("expected follow to be enabled")
	}
	if len(d.follow.config.Repos) != 2 {
		t.Fatalf("expected 2 repos (repo0 + valid-repo), got %d: %+v", len(d.follow.config.Repos), d.follow.config.Repos)
	}
	if d.follow.config.Repos[0].ID != "repo0" || d.follow.config.Repos[1].ID != "valid-repo" {
		t.Fatalf("unexpected repos: %+v", d.follow.config.Repos)
	}

	// Non-existent presetsDir with no surface-follow.json stays fail-soft (mode: none).
	cfgOnlyMissing := Config{
		DBPath:     filepath.Join(root, "state2", "world.db"),
		BindHost:   DefaultBindHost,
		PresetsDir: filepath.Join(root, "no-such-presets-dir"),
		ErrorLog:   &bytes.Buffer{},
	}
	if err := os.MkdirAll(filepath.Join(root, "state2"), 0o700); err != nil {
		t.Fatal(err)
	}
	d2 := newFollowDaemon(t, cfgOnlyMissing)
	if d2.follow != nil {
		t.Fatalf("expected nil follow when presetsDir does not exist, got %+v", d2.follow.config.Repos)
	}
}

func TestSurfaceFollowPresetIDCollisionsAndSlugs(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	presetsDir := filepath.Join(root, "presets")
	dirA := filepath.Join(root, "a", "app")
	dirB := filepath.Join(root, "b", "app")
	dirNum := filepath.Join(root, "123-service")
	for _, dir := range []string{presetsDir, dirA, dirB, dirNum} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writePresetFile(t, presetsDir, "p1.json", `{"repo":`+mustJSON(t, dirA)+`}`)
	writePresetFile(t, presetsDir, "p2.json", `{"repo":`+mustJSON(t, dirB)+`}`)
	writePresetFile(t, presetsDir, "p3.json", `{"repo":`+mustJSON(t, dirNum)+`}`)

	existing := []surfacefollow.Repo{{ID: "app", Repo: filepath.Join(root, "explicit-other")}}
	got := discoverPresetFollowRepos(presetsDir, root, "", existing)
	if len(got) != 3 {
		t.Fatalf("got %d repos, want 3: %+v", len(got), got)
	}
	wantIDs := []string{"app-2", "app-3", "r-123-service"}
	for i, want := range wantIDs {
		if got[i].ID != want {
			t.Fatalf("got[%d].ID = %q, want %q (all: %+v)", i, got[i].ID, want, got)
		}
		if _, err := surface.QualifyID(got[i].ID, "episode", "check"); err != nil {
			t.Fatalf("generated ID %q is not a valid surface slug: %v", got[i].ID, err)
		}
	}
}

func TestSurfaceFollowSixPlusReposDistinctLanes(t *testing.T) {
	// 4 explicit repos (repo0..repo3) + 3 auto-discovered preset repos = 7 repos,
	// verifying that 5th+ repos get their own named lanes instead of being dropped.
	cfg, root := followFixture(t, 4)
	presetsDir := filepath.Join(root, "presets")
	if err := os.Mkdir(presetsDir, 0o700); err != nil {
		t.Fatal(err)
	}

	extraNames := []string{"beta-app", "gamma-cli", "zeta-lib"}
	for _, name := range extraNames {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		writePresetFile(t, presetsDir, name+"-agy.json", `{"name":`+mustJSON(t, name+"-agy")+`,"repo":`+mustJSON(t, dir)+`,"base":"main"}`)
	}

	cfg.PresetsDir = presetsDir
	d := newFollowDaemon(t, cfg)
	if d.follow == nil {
		t.Fatal("expected follow to be enabled")
	}

	wantIDs := []string{"repo0", "repo1", "repo2", "repo3", "beta-app", "gamma-cli", "zeta-lib"}
	if len(d.follow.config.Repos) != len(wantIDs) {
		t.Fatalf("got %d repos, want %d: %+v", len(d.follow.config.Repos), len(wantIDs), d.follow.config.Repos)
	}
	for i, want := range wantIDs {
		if d.follow.config.Repos[i].ID != want {
			t.Fatalf("config.Repos[%d].ID = %q, want %q", i, d.follow.config.Repos[i].ID, want)
		}
	}

	startFollowTest(t, d, &followGit{})
	waitFollow(t, func() bool {
		e := d.follow.publisher.Snapshot().Envelope
		return len(e.Repos) == len(wantIDs) && e.Open != nil
	})
	if err := surface.ValidateFollow(d.follow.publisher.Snapshot().Envelope); err != nil {
		t.Fatalf("7-repo envelope failed ValidateFollow: %v", err)
	}

	w := followRequest(d, "/surface/follow-status.json")
	if w.Code != 200 {
		t.Fatalf("follow-status: %d %s", w.Code, w.Body)
	}
	var status surfacefollow.StatusDocument
	if err := json.Unmarshal(w.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if len(status.Repos) != len(wantIDs) {
		t.Fatalf("follow-status repos: got %d, want %d", len(status.Repos), len(wantIDs))
	}

	mw := followRequest(d, "/surface/model.json")
	if mw.Code != 200 {
		t.Fatalf("model.json: %d %s", mw.Code, mw.Body)
	}
	m := decodeFollowModel(t, mw.Body)
	if len(m.Repos) != len(wantIDs) {
		t.Fatalf("model.Repos: got %d, want %d", len(m.Repos), len(wantIDs))
	}
	laneByKey := make(map[string]string, len(m.Lanes))
	for _, lane := range m.Lanes {
		laneByKey[lane.Key] = lane.Repo
	}
	seenShared := make(map[string]bool, len(wantIDs))
	for i, want := range wantIDs {
		r := m.Repos[i]
		if r.ID != want {
			t.Fatalf("model.Repos[%d].ID = %q, want %q", i, r.ID, want)
		}
		if r.Shared == "" || seenShared[r.Shared] {
			t.Fatalf("repo %q missing distinct shared lane key: %+v", want, r)
		}
		seenShared[r.Shared] = true
		if laneRepo, ok := laneByKey[r.Shared]; !ok || laneRepo != want {
			t.Fatalf("repo %q shared lane %q not present in model.Lanes (got repo %q, ok=%v)", want, r.Shared, laneRepo, ok)
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
