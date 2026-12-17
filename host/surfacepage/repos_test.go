package surfacepage

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReposPageStaleAllowanceRendering(t *testing.T) {
	script := string(ReposScript)
	for _, want := range []string{
		"al.stale",
		"al.stale_reason",
		"STALE",
		"Revoke stale allowance",
		"Revoke & Re-grant (Passkey)",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("ReposScript missing %q", want)
		}
	}
	page := string(ReposPage)
	if !strings.Contains(page, ".stale-warn") || !strings.Contains(page, "button.btn-warn") {
		t.Errorf("ReposPage missing stale warning styles")
	}

	node, err := exec.LookPath("node")
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	jsPath, err := filepath.Abs(filepath.Join("repos", "repos.js"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(ctx, node, "--check", jsPath).CombinedOutput(); err != nil {
		t.Fatalf("node --check repos.js failed: %v\n%s", err, out)
	}
}
