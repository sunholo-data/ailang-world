package daemon

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

func TestResolveSkillsDirRefusesInsideWorkspace(t *testing.T) {
	root := t.TempDir()
	if resolved, err := ResolveSkillsDir(root, root); err == nil || resolved != "" {
		t.Fatalf("configured workspace corpus: got %q, err=%v", resolved, err)
	}
	if resolved, err := ResolveSkillsDir("", root); err != nil || resolved != "" {
		t.Fatalf("unset corpus: got %q, err=%v", resolved, err)
	}
	if _, err := New(t.Context(), Config{DBPath: filepath.Join(t.TempDir(), "world.db"), BindHost: DefaultBindHost, SkillsDir: root}); err == nil {
		t.Fatal("configured skill corpus requires a workspace")
	} else {
		var bad *StartupError
		if !errors.As(err, &bad) || bad.Stage != StageConfig || bad.Detail != "--skills-dir needs --workspace-root" {
			t.Fatalf("wrong startup refusal: %v", err)
		}
	}
}

func TestResolveSkillsDirRefusesCaseAliasInWorkspace(t *testing.T) {
	base := t.TempDir()
	workspace := filepath.Join(base, "Workspace")
	corpus := filepath.Join(workspace, "skills")
	if err := os.MkdirAll(corpus, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "WORKSPACE", "skills")
	if _, err := os.Stat(alias); errors.Is(err, os.ErrNotExist) {
		t.Skip("filesystem is case-sensitive")
	} else if err != nil {
		t.Fatal(err)
	}
	if got, err := ResolveSkillsDir(alias, workspace); err == nil || got != "" {
		t.Fatalf("case alias of workspace corpus admitted: %q (%v)", got, err)
	}
}

func TestResolveSkillsDirRefusesSymlinkOut(t *testing.T) {
	workspace, outside := t.TempDir(), t.TempDir()
	for _, tc := range []struct {
		base, name, target string
		wantErr            bool
	}{
		{workspace, "points-out", outside, true},
		{outside, "points-in", workspace, true},
		{outside, "operator-alias", outside, false},
		{outside, "broken", filepath.Join(outside, "missing"), true},
	} {
		link := filepath.Join(tc.base, tc.name)
		if err := os.Symlink(tc.target, link); err != nil {
			t.Fatal(err)
		}
		got, err := ResolveSkillsDir(link, workspace)
		if (err != nil) != tc.wantErr {
			t.Fatalf("%s: resolved %q, err=%v", tc.name, got, err)
		}
		if err == nil {
			want, err := filepath.EvalSymlinks(tc.target)
			if err != nil || got != want {
				t.Fatalf("canonical corpus: got %q, want %q (%v)", got, want, err)
			}
		}
	}
	plain := filepath.Join(outside, "plain")
	writeFile(t, plain, "a file")
	if _, err := ResolveSkillsDir(plain, workspace); err == nil {
		t.Fatal("regular file admitted as corpus directory")
	}
}

func (r *seRig) mintWithSkills(effects []string, budget int64) string {
	r.t.Helper()
	now := time.Now().Unix()
	grants := []broker.Capability{{Effect: broker.EffectAilangDiscover, Scope: "skills", ExpiresAt: now + 7200, Budget: budget}}
	for _, effect := range effects {
		grants = append(grants, broker.Capability{Effect: effect, Scope: "worktree", ExpiresAt: now + 7200, Budget: 20})
	}
	token, _, _, err := authority.Mint(boundedTestContext(r.t), testCreds(r.t, r.d), "ep1", grants, 3600, now, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	return token
}

func TestSkillToolsEndToEnd(t *testing.T) {
	const content = "---\nname: proof\ndescription: a fixture skill\n---\nRead this fixture.\n"
	r := newSeRigWith(t, func(f wsFixture, cfg *Config) {
		cfg.SkillsDir = filepath.Join(f.outside, "skills")
		dir := filepath.Join(cfg.SkillsDir, "proof")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, "SKILL.md"), content)
	})
	token := r.mintWithSkills(nil, 2)
	if got, want := r.toolsList(token), []string{"skill-list", "skill-read"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("skills-scope tools/list = %v, want %v", got, want)
	}
	wantDigest := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
	guide, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	_, skillsSection, found := strings.Cut(string(guide), "#### Opt-in operator skills")
	if !found {
		t.Fatal("skills quickstart section missing")
	}
	skillsSection, _, _ = strings.Cut(skillsSection, "### 10. ")
	payloads := regexp.MustCompile(`--data '([^']+)'`).FindAllStringSubmatch(skillsSection, -1)
	if len(payloads) != 2 {
		t.Fatalf("skills quickstart payloads = %d, want two", len(payloads))
	}
	listed := r.mcp(token, payloads[0][1])
	wantList := []any{map[string]any{"name": "proof", "description": "a fixture skill", "skill_sha256": wantDigest}}
	if got := listed.Result.StructuredContent["skills"]; listed.Error != nil || !reflect.DeepEqual(got, wantList) {
		t.Fatalf("skill-list call: %+v", listed)
	}
	wire := r.mcp(token, payloads[1][1])
	out := wire.Result.StructuredContent
	if wire.Error != nil || wire.Result.IsError || out["ok"] != true || out["content"] != content || out["skill_sha256"] != wantDigest || out["bytes"] != float64(len(content)) {
		t.Fatalf("skill-read call: %+v", wire)
	}
	for _, result := range []map[string]any{listed.Result.StructuredContent, out} {
		w := worldOf(t, result)
		if len(w.Effects) != 1 || w.Effects[0].Record == nil || w.Effects[0].Status != "ok" {
			t.Fatalf("skill provenance: %+v", w)
		}
		obj, ok, err := r.d.store.GetObject(boundedTestContext(t), hashref.MustParse(*w.Effects[0].Record))
		if err != nil || !ok || obj.SemanticID != broker.EffectRecordV1 {
			t.Fatalf("skill record missing: %v %v", ok, err)
		}
		rec, err := broker.DecodeRecord(obj.Payload)
		if err != nil || !rec.Allowed || rec.Failed || rec.Effect != broker.EffectAilangDiscover || rec.Scope != "skills" || rec.Cost != 1 {
			t.Fatalf("skill charge: %+v (%v)", rec, err)
		}
	}
	exhausted, _ := r.call(token, "skill-read", map[string]any{"name": "proof"})
	if exhausted.Error == nil && !exhausted.Result.IsError && exhausted.Result.StructuredContent["ok"] == true {
		t.Fatalf("third skills effect escaped budget: %+v", exhausted)
	}
}

func TestSkillToolsAbsentUnderWorktreeDiscoverOnly(t *testing.T) {
	r := newSeRig(t)
	token := r.mint("ep1", broker.EffectAilangDiscover)
	if got, want := r.toolsList(token), []string{"builtins-search", "examples-search"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("worktree-only tools/list = %v, want %v", got, want)
	}
	before := r.entryCount()
	for id, args := range map[string]map[string]any{"skill-list": {}, "skill-read": {"name": "proof"}} {
		wire, _ := r.call(token, id, args)
		if wire.Error == nil && !wire.Result.IsError {
			t.Fatalf("worktree-only direct %s admitted: %+v", id, wire)
		}
	}
	if after := r.entryCount(); after != before {
		t.Fatalf("scope-denied call committed: %d -> %d", before, after)
	}
}
