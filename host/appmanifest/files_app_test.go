package appmanifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFilesAppManifestValid(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "apps", "files", "app.json"))
	if err != nil {
		t.Fatalf("read apps/files/app.json: %v", err)
	}
	m, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse apps/files/app.json: %v", err)
	}
	if problems := Validate(m); len(problems) > 0 {
		t.Fatalf("apps/files/app.json invalid: %v", problems)
	}
	if m.Name != "files" {
		t.Fatalf("manifest name = %q, want files", m.Name)
	}
}
