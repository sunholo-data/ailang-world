package appmanifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// exampleFile is the manifest docs/QUICKSTART.md copies; the test reads the same bytes.
func exampleFile(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", "apps", "docparse-convert.json"))
	if err != nil {
		t.Fatalf("read the shipped example: %v", err)
	}
	return data
}

func exampleManifest(t *testing.T) Manifest {
	t.Helper()
	m, err := Parse(exampleFile(t))
	if err != nil {
		t.Fatalf("parse example: %v", err)
	}
	return m
}

func TestShippedExampleIsValid(t *testing.T) {
	m := exampleManifest(t)
	if ps := Validate(m); len(ps) != 0 {
		t.Fatalf("the shipped example must be valid, got %v", ps)
	}
	if m.Name != "docparse-convert" || len(m.Preset.Grants) == 0 || len(m.Outputs) == 0 {
		t.Fatalf("example lost its shape: %+v", m)
	}
}

func TestAllShippedExamplesAreValid(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "examples", "apps")
	entries, err := ReadCatalog(dir)
	if err != nil {
		t.Fatalf("read examples catalog: %v", err)
	}
	if len(entries) < 4 {
		t.Fatalf("expected at least 4 shipped app examples, got %d", len(entries))
	}
	seen := map[string]bool{}
	for _, e := range entries {
		seen[e.Name] = true
		if !e.Valid() {
			t.Errorf("%s: invalid manifest (err=%q, problems=%v)", e.File, e.Error, e.Problems)
			continue
		}
		if !strings.HasPrefix(e.Digest, "sha256:") || len(e.Digest) != 71 {
			t.Errorf("%s: unexpected digest %q", e.File, e.Digest)
		}
		if len(e.Manifest.Preset.Grants) == 0 || len(e.Manifest.Outputs) == 0 {
			t.Errorf("%s: expected non-empty grants and outputs", e.File)
		}
	}
	for _, want := range []string{"docparse-convert", "docs-brief", "pr-review-packet", "repo-health-audit"} {
		if !seen[want] {
			t.Errorf("expected shipped example %q in %s", want, dir)
		}
	}
}

func TestParseIsClosed(t *testing.T) {
	base := string(exampleFile(t))
	cases := map[string]string{
		"unknown top-level field": strings.Replace(base, `"schema"`, `"icon": "x", "schema"`, 1),
		"unsandboxed check":       strings.Replace(base, `"name": "ailang-test"`, `"name": "ailang-test", "unsandboxed": true`, 1),
		"repo path in template":   strings.Replace(base, `"agent"`, `"repo": "/Users/x/repo", "agent"`, 1),
		"trailing content":        base + "{}",
	}
	for name, src := range cases {
		if src == base {
			t.Fatalf("%s: the case did not change the example", name)
		}
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("%s: Parse accepted it", name)
		}
	}
}

// TestValidateRefusals mutates one field of the valid example per case and requires the
// named field's refusal. Each case is a mutant of the example that the validator kills.
func TestValidateRefusals(t *testing.T) {
	cases := []struct {
		name  string
		field string
		edit  func(m *Manifest)
	}{
		{"schema", "schema", func(m *Manifest) { m.Schema = "world/preset/v1" }},
		{"uppercase name", "name", func(m *Manifest) { m.Name = "Docparse" }},
		{"leading hyphen", "name", func(m *Manifest) { m.Name = "-docparse" }},
		{"reserved name", "name", func(m *Manifest) { m.Name = "se-tools" }},
		{"long name", "name", func(m *Manifest) { m.Name = strings.Repeat("a", 52) }},
		{"empty title", "title", func(m *Manifest) { m.Title = "" }},
		{"long summary", "summary", func(m *Manifest) { m.Summary = strings.Repeat("s", 281) }},
		{"agent", "preset.agent", func(m *Manifest) { m.Preset.Agent = "pi" }},
		{"mode", "preset.launch.mode", func(m *Manifest) { m.Preset.Launch.Mode = "detached" }},
		{"deadline", "preset.launch.deadline_s", func(m *Manifest) { m.Preset.Launch.DeadlineS = 59 }},
		{"ttl", "preset.ttl_s", func(m *Manifest) { m.Preset.TTLS = 604801 }},
		{"no grants", "preset.grants", func(m *Manifest) { m.Preset.Grants = nil }},
		{"invented effect", "preset.grants[0].effect", func(m *Manifest) { m.Preset.Grants[0].Effect = "Host.Blender" }},
		{"model effect", "preset.grants[0].effect", func(m *Manifest) { m.Preset.Grants[0].Effect = "Model.Infer" }},
		{"scope", "preset.grants[0].scope", func(m *Manifest) { m.Preset.Grants[0].Scope = "/tmp" }},
		{"zero budget", "preset.grants[0].budget", func(m *Manifest) { m.Preset.Grants[0].Budget = 0 }},
		{"huge budget", "preset.grants[0].budget", func(m *Manifest) { m.Preset.Grants[0].Budget = 100001 }},
		{"repeated grant", "preset.grants[1]", func(m *Manifest) { m.Preset.Grants[1] = m.Preset.Grants[0] }},
		{"exec without profile", "preset.exec_profile", func(m *Manifest) { m.Preset.ExecProfile = "" }},
		{"check argv", "preset.checks[0].argv", func(m *Manifest) { m.Preset.Checks[0].Argv = nil }},
		{"check cwd escapes", "preset.checks[0].cwd", func(m *Manifest) { m.Preset.Checks[0].Cwd = "../x" }},
		{"check timeout", "preset.checks[0].timeout_s", func(m *Manifest) { m.Preset.Checks[0].TimeoutS = 3601 }},
		{"output kind", "outputs[0].kind", func(m *Manifest) { m.Outputs[0].Kind = "pr" }},
		{"absolute glob", "outputs[0].glob", func(m *Manifest) { m.Outputs[0].Glob = "/etc/*" }},
		{"escaping glob", "outputs[0].glob", func(m *Manifest) { m.Outputs[0].Glob = "out/../../x" }},
		{"bad pattern", "outputs[0].glob", func(m *Manifest) { m.Outputs[0].Glob = "out/[x" }},
		{"output names no check", "outputs[0].check", func(m *Manifest) { m.Outputs[0].Check = "missing" }},
		{"view outside catalog", "views[0]", func(m *Manifest) { m.Views[0] = "modal" }},
		{"repeated view", "views[1]", func(m *Manifest) { m.Views[1] = m.Views[0] }},
	}
	for _, c := range cases {
		m := exampleManifest(t)
		c.edit(&m)
		ps := Validate(m)
		found := false
		for _, p := range ps {
			if p.Field == c.field {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want a refusal on %s, got %v", c.name, c.field, ps)
		}
	}
}

func TestNarrowGrants(t *testing.T) {
	tmpl := []Grant{{"Workspace.Read", "worktree", 2000}, {"Workspace.Write", "worktree", 500}}
	if err := NarrowGrants(tmpl, []Grant{{"Workspace.Read", "worktree", 2000}, {"Workspace.Write", "worktree", 1}}); err != nil {
		t.Fatalf("narrowing within the template refused: %v", err)
	}
	for name, req := range map[string][]Grant{
		"wider budget":  {{"Workspace.Write", "worktree", 501}},
		"zero budget":   {{"Workspace.Read", "worktree", 0}},
		"new effect":    {{"Workspace.Exec", "worktree", 1}},
		"another scope": {{"Workspace.Read", "/tmp", 1}},
	} {
		if err := NarrowGrants(tmpl, req); err == nil {
			t.Errorf("%s: NarrowGrants accepted a widening", name)
		}
	}
}

func TestReadCatalog(t *testing.T) {
	if got, err := ReadCatalog(filepath.Join(t.TempDir(), "absent")); err != nil || len(got) != 0 {
		t.Fatalf("a missing directory is an empty catalog, got %v %v", got, err)
	}
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("docparse-convert.json", string(exampleFile(t)))
	write("broken.json", "{")
	write("renamed.json", string(exampleFile(t)))
	write("notes.txt", "ignored")
	if err := os.Mkdir(filepath.Join(dir, "sub.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Name != "broken" || got[1].Name != "docparse-convert" || got[2].Name != "renamed" {
		t.Fatalf("catalog rows %+v", got)
	}
	if got[0].Error == "" || got[0].Valid() {
		t.Errorf("broken.json must carry a parse error: %+v", got[0])
	}
	if !got[1].Valid() || !strings.HasPrefix(got[1].Digest, "sha256:") || len(got[1].Digest) != 71 {
		t.Errorf("the example must be valid with a sha256 digest: %+v", got[1])
	}
	if got[2].Valid() || len(got[2].Problems) != 1 || got[2].Problems[0].Field != "name" {
		t.Errorf("a file named unlike its manifest must be refused on name: %+v", got[2])
	}
}

func TestSecretBindingValidation(t *testing.T) {
	validBinding := func() SecretBinding {
		return SecretBinding{
			Handle:         "github-ro",
			Hosts:          []string{"api.github.com"},
			Methods:        []string{"GET"},
			Paths:          []string{"/repos/sunholo-data/"},
			HeaderName:     "Authorization",
			HeaderTemplate: "Bearer {{secret}}",
			Budget:         20,
		}
	}

	m := exampleManifest(t)
	m.Preset.Secrets = []SecretBinding{validBinding()}
	if ps := Validate(m); len(ps) != 0 {
		t.Fatalf("valid secret binding refused: %v", ps)
	}

	cases := []struct {
		name  string
		field string
		edit  func(*Manifest)
	}{
		{"Secret.Read effect", "preset.secrets[0].effect", func(m *Manifest) { m.Preset.Secrets[0].Effect = "Secret.Read" }},
		{"bad handle colon", "preset.secrets[0].handle", func(m *Manifest) { m.Preset.Secrets[0].Handle = "world-secret:dup" }},
		{"empty hosts", "preset.secrets[0].hosts", func(m *Manifest) { m.Preset.Secrets[0].Hosts = nil }},
		{"wildcard host", "preset.secrets[0].hosts[0]", func(m *Manifest) { m.Preset.Secrets[0].Hosts = []string{"*.github.com"} }},
		{"localhost host", "preset.secrets[0].hosts[0]", func(m *Manifest) { m.Preset.Secrets[0].Hosts = []string{"localhost"} }},
		{"metadata IP host", "preset.secrets[0].hosts[0]", func(m *Manifest) { m.Preset.Secrets[0].Hosts = []string{"169.254.169.254"} }},
		{"CONNECT method", "preset.secrets[0].methods[0]", func(m *Manifest) { m.Preset.Secrets[0].Methods = []string{"CONNECT"} }},
		{"empty methods", "preset.secrets[0].methods", func(m *Manifest) { m.Preset.Secrets[0].Methods = nil }},
		{"traversal path", "preset.secrets[0].paths[0]", func(m *Manifest) { m.Preset.Secrets[0].Paths = []string{"/repos/../secret"} }},
		{"forbidden Host header", "preset.secrets[0].header_name", func(m *Manifest) { m.Preset.Secrets[0].HeaderName = "Host" }},
		{"template missing placeholder", "preset.secrets[0].header_template", func(m *Manifest) { m.Preset.Secrets[0].HeaderTemplate = "Bearer static" }},
		{"zero budget", "preset.secrets[0].budget", func(m *Manifest) { m.Preset.Secrets[0].Budget = 0 }},
		{"duplicate handle", "preset.secrets[1].handle", func(m *Manifest) { m.Preset.Secrets = append(m.Preset.Secrets, validBinding()) }},
		{"too many bindings", "preset.secrets", func(m *Manifest) {
			m.Preset.Secrets = make([]SecretBinding, 17)
			for i := range m.Preset.Secrets {
				b := validBinding()
				b.Handle = "h-" + string(rune('a'+i))
				m.Preset.Secrets[i] = b
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mm := exampleManifest(t)
			mm.Preset.Secrets = []SecretBinding{validBinding()}
			tc.edit(&mm)
			ps := Validate(mm)
			found := false
			for _, p := range ps {
				if p.Field == tc.field {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s: want refusal on %s, got %v", tc.name, tc.field, ps)
			}
		})
	}
}
