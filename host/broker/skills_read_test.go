package broker

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

const skillHeader = "---\nname: %s\ndescription: %s\n---\n"

func skillFile(t *testing.T, root, name, content string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

type skillTestReply struct {
	OK       bool
	Refused  string
	Name     string
	Content  string
	Bytes    int
	Digest   string `json:"skill_sha256"`
	Skills   []skillListing
	Excluded []excludedSkill
}

func callSkill(t *testing.T, root, payload string) skillTestReply {
	t.Helper()
	h := &AilangToolHandler{skillsDir: root}
	raw, err := h.Execute(t.Context(), EffectRequest{Effect: EffectAilangDiscover, Scope: SkillScope, Cost: 1}, []byte(payload))
	var out skillTestReply
	if err != nil || json.Unmarshal(raw, &out) != nil {
		t.Fatalf("skill handler: %s (%v)", raw, err)
	}
	return out
}

func readSkill(t *testing.T, root, name string) skillTestReply {
	t.Helper()
	return callSkill(t, root, fmt.Sprintf(`{"op":"skill_read","name":%q}`, name))
}

func requireSkillRefusal(t *testing.T, out skillTestReply, why string) {
	t.Helper()
	if out.OK || out.Refused != why || out.Content != "" || out.Digest != "" {
		t.Fatalf("got %+v, want the skill refusal %q", out, why)
	}
}

func TestSkillListServesOnlyEligibleSkills(t *testing.T) {
	root := t.TempDir()
	clean := fmt.Sprintf(skillHeader, "clean", "one") + "body"
	skillFile(t, root, "clean", clean)
	skillFile(t, root, "claim", "---\nname: claim\ndescription: two\nmetadata: x\n  world_grants : null\n---\n")
	skillFile(t, root, "malformed", "---\nname: malformed\ndescription: missing end\n")
	skillFile(t, root, "oversize", fmt.Sprintf(skillHeader, "oversize", "three")+strings.Repeat("x", 256<<10))
	got := callSkill(t, root, `{"op":"skill_list"}`)
	want := []skillListing{{Name: "clean", Description: "one", Digest: fmt.Sprintf("%x", sha256.Sum256([]byte(clean)))}}
	excluded := []excludedSkill{{"claim", skillGrantRefusal}, {"malformed", skillMetadataRefusal}, {"oversize", skillContentRefusal}}
	if !got.OK || !reflect.DeepEqual(got.Skills, want) || !reflect.DeepEqual(got.Excluded, excluded) {
		t.Fatalf("list eligibility: %+v", got)
	}
}

func TestSkillReadRefusesAGrantClaimingSkill(t *testing.T) {
	root := t.TempDir()
	skillFile(t, root, "claim", "---\nname: claim\ndescription: two\n\tworld_grants : []\n---\nsecret")
	requireSkillRefusal(t, readSkill(t, root, "claim"), skillGrantRefusal)
}

func TestSkillReadRefusesSymlinkedSkillDir(t *testing.T) {
	root := t.TempDir()
	target := filepath.Dir(skillFile(t, t.TempDir(), "alias", fmt.Sprintf(skillHeader, "alias", "outside")))
	if err := os.Symlink(target, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	requireSkillRefusal(t, readSkill(t, root, "alias"), skillDirRefusal)
	rootFD, err := os.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer rootFD.Close()
	if skillEntryMode(rootFD, "alias", unix.S_IFDIR) {
		t.Fatal("directory lstat followed a symlink")
	}
	if dir, err := openSkillDirectory(unix.AT_FDCWD, filepath.Join(root, "alias")); err == nil {
		dir.Close()
		t.Fatal("directory open followed a symlink after lstat")
	}
}

func TestSkillReadRefusesSymlinkedSkillMd(t *testing.T) {
	root := t.TempDir()
	target := skillFile(t, t.TempDir(), "alias", fmt.Sprintf(skillHeader, "alias", "outside"))
	dir := filepath.Join(root, "alias")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	requireSkillRefusal(t, readSkill(t, root, "alias"), skillFileRefusal)
	dirFD, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer dirFD.Close()
	if skillEntryMode(dirFD, "SKILL.md", unix.S_IFREG) {
		t.Fatal("markdown lstat followed a symlink")
	}
	assertSkillMarkdownNoFollow(t, dir)
}

func assertSkillMarkdownNoFollow(t *testing.T, dir string) {
	t.Helper()
	parent, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	if opened, err := openSkillMarkdown(parent); err == nil {
		opened.Close()
		t.Fatal("SKILL.md open followed a symlink after lstat")
	}
}

func TestSkillReadRefusesTraversalNames(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"..", "a/b", "/absolute", strings.Repeat("a", 65)} {
		requireSkillRefusal(t, readSkill(t, root, name), skillNameRefusal)
	}
}

func TestSkillReadRefusesOversizedSkill(t *testing.T) {
	root := t.TempDir()
	header := fmt.Sprintf(skillHeader, "wide", "bytes")
	raw := header + strings.Repeat("x", (256<<10)-len(header)+1)
	skillFile(t, root, "wide", raw)
	requireSkillRefusal(t, readSkill(t, root, "wide"), skillContentRefusal)
	skillFile(t, root, "wide", raw[:len(raw)-1])
	requireSkillRefusal(t, readSkill(t, root, "wide"), skillMaxCharsRefusal)
}

func TestSkillListRefusesOversizedCatalogue(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 257; i++ {
		name := fmt.Sprintf("valid-%03d", i)
		skillFile(t, root, name, fmt.Sprintf(skillHeader, name, "valid"))
	}
	requireSkillRefusal(t, callSkill(t, root, `{"op":"skill_list"}`), skillCatalogueRefusal)
}

func TestSkillToolsRefuseWithoutConfiguredRoot(t *testing.T) {
	for _, payload := range []string{`{"op":"skill_list"}`, `{"op":"skill_read","name":"valid"}`} {
		requireSkillRefusal(t, callSkill(t, "", payload), NoSkillsCorpusRefusal)
		requireSkillRefusal(t, callSkill(t, filepath.Join(t.TempDir(), "missing"), payload), "skills corpus cannot be opened")
	}
}

func TestSkillReadRefusesHardlinkedSkillMd(t *testing.T) {
	root := t.TempDir()
	target := skillFile(t, t.TempDir(), "alias", fmt.Sprintf(skillHeader, "alias", "outside"))
	dir := filepath.Join(root, "alias")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "SKILL.md")
	if err := os.Link(target, link); err != nil {
		t.Fatal(err)
	}
	requireSkillRefusal(t, readSkill(t, root, "alias"), skillLinkRefusal)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	assertSkillMarkdownNoFollow(t, dir)
}

func TestSkillListOrdersAndCapsTotalEntries(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"zulu", "alpha"} {
		skillFile(t, root, name, fmt.Sprintf(skillHeader, name, "valid"))
	}
	for i := 253; i >= 0; i-- {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("bad-%03d", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := callSkill(t, root, `{"op":"skill_list"}`)
	if !got.OK || len(got.Skills) != 2 || got.Skills[0].Name != "alpha" || got.Skills[1].Name != "zulu" || len(got.Excluded) != 254 {
		t.Fatalf("list order or truncated exclusions: ok=%v skills=%v exclusions=%d", got.OK, got.Skills, len(got.Excluded))
	}
	for i, item := range got.Excluded {
		if item != (excludedSkill{fmt.Sprintf("bad-%03d", i), skillDirRefusal}) {
			t.Fatalf("excluded[%d] = %+v", i, item)
		}
	}
	dir, err := os.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	skills, excluded, err := catalogueSkills(t.Context(), dir, []string{"zulu", "bad-001", "alpha", "bad-000"})
	if err != nil || len(skills) != 2 || len(excluded) != 2 || skills[0].Name != "alpha" || excluded[0].Name != "bad-000" {
		t.Fatalf("unsorted catalogue input: %v %v %v", skills, excluded, err)
	}
	if err := os.WriteFile(filepath.Join(root, "one-extra"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	requireSkillRefusal(t, callSkill(t, root, `{"op":"skill_list"}`), skillCatalogueRefusal)
}

func TestSkillReadStampsServedDigest(t *testing.T) {
	root := t.TempDir()
	for _, body := range []string{"línea\r\n", "different\nworld_grants: prose outside the header\n"} {
		content := "---\r\nname: shown\r\ndescription: exact\r\n---\r\n" + body
		file := skillFile(t, root, "shown", content)
		if err := os.WriteFile(filepath.Join(filepath.Dir(file), "secret.txt"), []byte("sibling bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
		out := readSkill(t, root, "shown")
		if !out.OK || out.Name != "shown" || out.Content != content || out.Bytes != len(content) || out.Digest != fmt.Sprintf("%x", sha256.Sum256([]byte(content))) {
			t.Fatalf("served digest/bytes: %+v", out)
		}
	}
}

func TestSkillReadFrontmatterAndCharacterCaps(t *testing.T) {
	root := t.TempDir()
	for _, text := range []string{
		"name: valid\ndescription: text\n---\n",
		"---\nname: other\ndescription: text\n---\n",
		"---\nname: valid\ndescription: \n---\n",
		"---\nname: valid\nname: valid\ndescription: text\n---\n",
	} {
		skillFile(t, root, "valid", text)
		requireSkillRefusal(t, readSkill(t, root, "valid"), skillMetadataRefusal)
	}
	skillFile(t, root, "valid", fmt.Sprintf(skillHeader, "valid", strings.Repeat("é", 513)))
	requireSkillRefusal(t, readSkill(t, root, "valid"), skillDescriptionRefusal)
	body := fmt.Sprintf(skillHeader, "valid", "text")
	content := body + strings.Repeat("é", 1000-len(body))
	skillFile(t, root, "valid", content)
	payload := `{"op":"skill_read","name":"valid","max_chars":1000}`
	if out := callSkill(t, root, payload); !out.OK || out.Content != content {
		t.Fatalf("1000 characters at the cap: %+v", out)
	}
	skillFile(t, root, "valid", content+"é")
	requireSkillRefusal(t, callSkill(t, root, payload), skillMaxCharsRefusal)
	skillFile(t, root, "valid", body+strings.Repeat("é", 40001-len(body)))
	requireSkillRefusal(t, readSkill(t, root, "valid"), skillMaxCharsRefusal)
	skillFile(t, root, "valid", body+"\xff")
	requireSkillRefusal(t, readSkill(t, root, "valid"), "SKILL.md must be UTF-8")
	for _, value := range []string{"999", "200001", "1000.5", "null"} {
		got := callSkill(t, root, `{"op":"skill_read","name":"valid","max_chars":`+value+`}`)
		if got.OK || !strings.Contains(got.Refused, "max_chars") {
			t.Fatalf("invalid max_chars %s: %+v", value, got)
		}
	}

}

func TestSkillHandlerScopesAndArgumentKeys(t *testing.T) {
	h := &AilangToolHandler{skillsDir: t.TempDir()}
	for _, tc := range []struct{ effect, scope, op string }{
		{EffectAilangDiscover, WorkspaceScope, "skill_read"},
		{EffectAilangDiscover, SkillScope, "examples_search"},
		{EffectWorkspaceRead, SkillScope, "read"},
	} {
		_, err := h.Execute(t.Context(), EffectRequest{Effect: tc.effect, Scope: tc.scope}, []byte(fmt.Sprintf(`{"op":%q}`, tc.op)))
		var refusal *AilangToolRefusalError
		if !errors.As(err, &refusal) {
			t.Fatalf("scope boundary %v: %v", tc, err)
		}
	}
	for _, payload := range []string{`{"op":"skill_list","path":"."}`, `{"op":"skill_read","name":"valid","extra":1}`} {
		got := callSkill(t, h.skillsDir, payload)
		if got.OK || !strings.Contains(got.Refused, "unknown argument") {
			t.Fatalf("argument boundary: %+v", got)
		}
	}
}

func TestSkillHandlerRejectsInvalidCorpusConfig(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	cfg := AilangToolConfig{Bin: filepath.Join(outside, "fake-tool"), BinRef: fakeBinRef(t),
		PolicyPath: filepath.Join(outside, "policy"), CacheDir: outside, Root: root, SkillsDir: root}
	_, err := NewAilangToolHandler(t.Context(), cfg)
	var rejected *PolicyInsideWorkspaceError
	if !errors.As(err, &rejected) {
		t.Fatalf("broker constructor admitted an invalid corpus: %v", err)
	}
}
