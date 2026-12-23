package appmanifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChromeAppManifestIsValid(t *testing.T) {
	path := filepath.Join("..", "..", "apps", "chrome", "app.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	m, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse(%s): %v", path, err)
	}
	if ps := Validate(m); len(ps) != 0 {
		t.Fatalf("Validate(%s) returned problems: %v", path, ps)
	}
	if m.Schema != Schema {
		t.Errorf("schema = %q, want %q", m.Schema, Schema)
	}
	if m.Name != "chrome" {
		t.Errorf("name = %q, want %q", m.Name, "chrome")
	}
	if m.Title != "Confined Browser" {
		t.Errorf("title = %q, want %q", m.Title, "Confined Browser")
	}
	if m.Preset.Agent != "agy" {
		t.Errorf("preset.agent = %q, want %q", m.Preset.Agent, "agy")
	}
	if len(m.Outputs) != 1 || m.Outputs[0].Kind != "file" || m.Outputs[0].Glob != "out/**/*.png" {
		t.Errorf("outputs = %+v, want [{Kind:file Glob:out/**/*.png}]", m.Outputs)
	}
}
