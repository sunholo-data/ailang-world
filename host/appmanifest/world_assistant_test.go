package appmanifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorldAssistantAppManifestIsValid(t *testing.T) {
	path := filepath.Join("..", "..", "apps", "world-assistant", "app.json")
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
	if m.Name != "world-assistant" {
		t.Errorf("name = %q, want %q", m.Name, "world-assistant")
	}
	if m.Title != "World OS Assistant" {
		t.Errorf("title = %q, want %q", m.Title, "World OS Assistant")
	}
	if m.Preset.Agent != "agy" {
		t.Errorf("preset.agent = %q, want %q", m.Preset.Agent, "agy")
	}
	if m.Preset.Launch.Mode != "headless" || m.Preset.Launch.DeadlineS != 1800 {
		t.Errorf("preset.launch = %+v, want headless/1800", m.Preset.Launch)
	}
	if m.Preset.TTLS != 14400 {
		t.Errorf("preset.ttl_s = %d, want 14400", m.Preset.TTLS)
	}
	if len(m.Preset.Grants) != 5 {
		t.Errorf("preset.grants len = %d, want 5", len(m.Preset.Grants))
	}
	if len(m.Outputs) != 1 || m.Outputs[0].Kind != "file" || m.Outputs[0].Glob != "out/**/*.md" {
		t.Errorf("outputs = %+v, want [{Kind:file Glob:out/**/*.md}]", m.Outputs)
	}
	wantViews := []string{"card", "checklist", "grade-badge", "list", "action-button"}
	if len(m.Views) != len(wantViews) {
		t.Fatalf("views = %v, want %v", m.Views, wantViews)
	}
	for i, w := range wantViews {
		if m.Views[i] != w {
			t.Errorf("views[%d] = %q, want %q", i, m.Views[i], w)
		}
	}
}
