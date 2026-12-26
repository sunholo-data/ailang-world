package appmanifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBrowserAppManifestValid(t *testing.T) {
	path := filepath.Join("..", "..", "apps", "browser", "app.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	m, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse(%s): %v", path, err)
	}
	if problems := Validate(m); len(problems) > 0 {
		t.Fatalf("%s invalid: %v", path, problems)
	}
	if m.Schema != Schema {
		t.Errorf("schema = %q, want %q", m.Schema, Schema)
	}
	if m.Name != "browser" {
		t.Errorf("name = %q, want browser", m.Name)
	}
	if m.Title != "Confined Browser" {
		t.Errorf("title = %q, want Confined Browser", m.Title)
	}
	if m.Preset.Agent != "agy" || m.Preset.Launch.Mode != "headless" {
		t.Errorf("unexpected preset launch: %+v", m.Preset)
	}
	if len(m.Outputs) == 0 {
		t.Errorf("expected declared outputs in %s", path)
	}
	if len(m.Views) == 0 {
		t.Errorf("expected declared views in %s", path)
	}
}
