package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSurfaceResourcesMeasuresStorageAndWorktrees(t *testing.T) {
	root := t.TempDir()
	worldDir := filepath.Join(root, ".ailang", "world")
	sessDir := filepath.Join(worldDir, "sessions")
	wsRoot := filepath.Join(root, ".ailang", "world-ws")
	pkgCache := filepath.Join(root, ".ailang-world-pkgs")
	for _, dir := range []string{sessDir, filepath.Join(wsRoot, "ep-small"), filepath.Join(wsRoot, "ep-large"), pkgCache} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	dbPath := filepath.Join(worldDir, "world.db")
	credPath := filepath.Join(worldDir, "credentials.db")
	writeBytes := func(p string, n int) {
		t.Helper()
		if err := os.WriteFile(p, make([]byte, n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeBytes(dbPath, 4096)
	writeBytes(dbPath+"-wal", 1024)
	writeBytes(credPath, 2048)
	writeBytes(filepath.Join(sessDir, "ep-large.transcript.jsonl"), 3000)
	writeBytes(filepath.Join(wsRoot, "ep-small", "a.txt"), 500)
	writeBytes(filepath.Join(wsRoot, "ep-large", "big.bin"), 9000)
	writeBytes(filepath.Join(pkgCache, "pkg.tar"), 1500)

	d := &Daemon{
		cfg: Config{
			DBPath:                dbPath,
			CredentialsPath:       credPath,
			WorkspaceRoot:         wsRoot,
			WorkspacePackageCache: pkgCache,
		},
	}

	resp := d.measureSurfaceResources(context.Background())
	if resp.Schema != surfaceResourcesSchema {
		t.Fatalf("schema = %q, want %q", resp.Schema, surfaceResourcesSchema)
	}
	wantTotal := int64(4096 + 1024 + 2048 + 3000 + 500 + 9000 + 1500)
	if resp.TotalBytes != wantTotal {
		t.Fatalf("total_bytes = %d, want %d", resp.TotalBytes, wantTotal)
	}
	if len(resp.TopWorktrees) != 2 || resp.TopWorktrees[0].Name != "ep-large" || resp.TopWorktrees[0].Bytes != 9000 {
		t.Fatalf("top_worktrees = %+v, want ep-large (9000) first", resp.TopWorktrees)
	}
	if resp.Daemon.Goroutines <= 0 || resp.Daemon.SysBytes == 0 {
		t.Fatalf("daemon runtime stats missing: %+v", resp.Daemon)
	}

	// Verify HTTP handler JSON shape.
	req := httptest.NewRequest(http.MethodGet, "/surface/resources.json", nil)
	rec := httptest.NewRecorder()
	d.handleSurfaceResources(rec, req, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /surface/resources.json = %d: %s", rec.Code, rec.Body.String())
	}
	var decoded surfaceResourcesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if decoded.TotalBytes != wantTotal {
		t.Fatalf("decoded total_bytes = %d, want %d", decoded.TotalBytes, wantTotal)
	}
}
