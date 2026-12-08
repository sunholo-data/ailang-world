package broker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func initWorldStatusGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(gitEnv(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("initial\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "tracked.txt")
	run("commit", "-q", "-m", "init")
	return dir
}

func worldStatusSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestBuildWorldStatusGitDirtyAndDeclaredOutputs(t *testing.T) {
	dir := initWorldStatusGitRepo(t)
	modBytes := []byte("modified content\n")
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), modBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "output"), 0o700); err != nil {
		t.Fatal(err)
	}
	outBytes := []byte("deliverable bytes")
	if err := os.WriteFile(filepath.Join(dir, "output", "report.csv"), outBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "output", "summary.json"), []byte(`{"ok":true}`), 0o600); err != nil {
		t.Fatal(err)
	}

	res, raw, err := BuildWorldStatus(context.Background(), WorldStatusRequest{
		Episode: "ep-m4-1",
		Root:    dir,
		Budgets: []WorldStatusBudget{
			{Effect: EffectWorkspaceRead, Scope: "episode", Budget: 20, Spent: 3, Left: 17},
			{Effect: EffectWorkspaceWrite, Scope: "worktree", Budget: 50, Spent: 10, Left: 40},
		},
		DeclaredOutputs: []string{"output/report.csv", "output/missing.xlsx", "output/*.json", "work/*.pdf"},
		RecentLimit:     15,
		Anomalies: WorldStatusAnomalies{
			Window:         15,
			Scanned:        12,
			Timeouts:       1,
			NonZeroExits:   2,
			PolicyRefusals: 3,
		},
	})
	if err != nil {
		t.Fatalf("BuildWorldStatus: %v", err)
	}
	if len(raw) >= WorldStatusMaxBytes {
		t.Fatalf("response len=%d, want < %d", len(raw), WorldStatusMaxBytes)
	}
	if !res.OK || res.Episode != "ep-m4-1" || res.DirtyBasis != WorktreeBasisGit || res.DirtyTruncated {
		t.Fatalf("unexpected header: %+v", res)
	}
	if len(res.Budgets) != 2 || res.Budgets[0].Left != 17 {
		t.Fatalf("unexpected budgets: %+v", res.Budgets)
	}
	if res.DirtyTotal != 3 || len(res.DirtyFiles) != 3 {
		t.Fatalf("dirty files = %d (total %d), want 3: %+v", len(res.DirtyFiles), res.DirtyTotal, res.DirtyFiles)
	}
	byDirty := map[string]WorldStatusFile{}
	for _, f := range res.DirtyFiles {
		byDirty[f.Path] = f
	}
	if f := byDirty["tracked.txt"]; f.Size != int64(len(modBytes)) || f.SHA256 != worldStatusSHA256(modBytes) {
		t.Fatalf("tracked.txt mismatch: %+v", f)
	}
	if f := byDirty["output/report.csv"]; f.Size != int64(len(outBytes)) || f.SHA256 != worldStatusSHA256(outBytes) {
		t.Fatalf("output/report.csv mismatch: %+v", f)
	}

	byOut := map[string]WorldStatusDeclaredOutput{}
	for _, o := range res.DeclaredOutputs {
		byOut[o.Path] = o
	}
	if o := byOut["output/report.csv"]; !o.Exists || o.Size != int64(len(outBytes)) || o.SHA256 != worldStatusSHA256(outBytes) {
		t.Fatalf("declared output/report.csv mismatch: %+v", o)
	}
	if o := byOut["output/missing.xlsx"]; o.Exists {
		t.Fatalf("declared output/missing.xlsx should not exist: %+v", o)
	}
	if o := byOut["output/summary.json"]; !o.Exists || o.SHA256 != worldStatusSHA256([]byte(`{"ok":true}`)) {
		t.Fatalf("declared glob output/summary.json mismatch: %+v", o)
	}
	if o := byOut["work/*.pdf"]; o.Exists {
		t.Fatalf("unmatched glob work/*.pdf should be Exists=false: %+v", o)
	}
	if res.RecentAnomalies.Window != 15 || res.RecentAnomalies.Timeouts != 1 ||
		res.RecentAnomalies.NonZeroExits != 2 || res.RecentAnomalies.PolicyRefusals != 3 {
		t.Fatalf("anomalies mismatch: %+v", res.RecentAnomalies)
	}
}

func TestBuildWorldStatusCapsUnder4KiB(t *testing.T) {
	dir := initWorldStatusGitRepo(t)
	if err := os.MkdirAll(filepath.Join(dir, "many"), 0o700); err != nil {
		t.Fatal(err)
	}
	const count = 80
	for i := 0; i < count; i++ {
		name := filepath.Join(dir, "many", fmt.Sprintf("generated_artifact_file_%03d.dat", i))
		if err := os.WriteFile(name, []byte(fmt.Sprintf("payload-%03d", i)), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	res, raw, err := BuildWorldStatus(context.Background(), WorldStatusRequest{
		Episode: "ep-cap",
		Root:    dir,
		Budgets: []WorldStatusBudget{
			{Effect: EffectWorkspaceRead, Scope: "episode", Budget: 100, Spent: 1, Left: 99},
		},
	})
	if err != nil {
		t.Fatalf("BuildWorldStatus: %v", err)
	}
	if len(raw) >= WorldStatusMaxBytes {
		t.Fatalf("encoded response %d bytes, want < %d", len(raw), WorldStatusMaxBytes)
	}
	if !res.DirtyTruncated {
		t.Fatalf("expected DirtyTruncated=true for %d dirty files", count)
	}
	if res.DirtyTotal != count {
		t.Fatalf("DirtyTotal = %d, want %d", res.DirtyTotal, count)
	}
	if len(res.DirtyFiles) == 0 || len(res.DirtyFiles) >= count {
		t.Fatalf("len(DirtyFiles) = %d, want 1..%d", len(res.DirtyFiles), count-1)
	}
	// Verify JSON decodes cleanly back to WorldStatusResult.
	var decoded WorldStatusResult
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if decoded.Episode != "ep-cap" || !decoded.DirtyTruncated {
		t.Fatalf("decoded mismatch: %+v", decoded)
	}
}

func TestBuildWorldStatusValidationRefusals(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		req  WorldStatusRequest
		want error
	}{
		{"negative limit", WorldStatusRequest{Episode: "e", Root: dir, RecentLimit: -1}, ErrWorldStatusBadArgs},
		{"limit over 50", WorldStatusRequest{Episode: "e", Root: dir, RecentLimit: 51}, ErrWorldStatusBadArgs},
		{"too many outputs", WorldStatusRequest{Episode: "e", Root: dir, DeclaredOutputs: make([]string, 33)}, ErrWorldStatusBadArgs},
		{"traversal path", WorldStatusRequest{Episode: "e", Root: dir, DeclaredOutputs: []string{"../etc/passwd"}}, ErrWorldStatusBadPath},
		{"absolute path", WorldStatusRequest{Episode: "e", Root: dir, DeclaredOutputs: []string{"/etc/hosts"}}, ErrWorldStatusBadPath},
		{"leading dash", WorldStatusRequest{Episode: "e", Root: dir, DeclaredOutputs: []string{"-flag"}}, ErrWorldStatusBadPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := BuildWorldStatus(context.Background(), tc.req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestBuildWorldStatusDefaultEmptySlicesAndSymlinkOutside(t *testing.T) {
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("top-secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Fatal(err)
	}

	res, raw, err := BuildWorldStatus(context.Background(), WorldStatusRequest{
		Episode:         "ep-walk",
		Root:            dir,
		DeclaredOutputs: []string{"escape/secret.txt"},
	})
	if err != nil {
		t.Fatalf("BuildWorldStatus: %v", err)
	}
	if len(raw) >= WorldStatusMaxBytes {
		t.Fatalf("len(raw) = %d, want < %d", len(raw), WorldStatusMaxBytes)
	}
	if res.RecentAnomalies.Window != WorldStatusDefaultRecentLimit {
		t.Fatalf("default window = %d, want %d", res.RecentAnomalies.Window, WorldStatusDefaultRecentLimit)
	}
	if len(res.DeclaredOutputs) != 1 || res.DeclaredOutputs[0].Exists {
		t.Fatalf("symlink outside root must not report exists: %+v", res.DeclaredOutputs)
	}
}
