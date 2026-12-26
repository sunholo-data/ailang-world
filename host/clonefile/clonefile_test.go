package clonefile

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// stageFixture stages a read-only source and checks everything a caller relies
// on, whichever path (clone or copy) produced the bytes.
func stageFixture(t *testing.T) Staged {
	t.Helper()
	dir := t.TempDir()
	want := bytes.Repeat([]byte("interpreter bytes\n"), 10_000)
	srcPath := filepath.Join(dir, "src")
	if err := os.WriteFile(srcPath, want, 0o555); err != nil {
		t.Fatal(err)
	}
	src, err := os.Open(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = src.Close() }()

	out := t.TempDir()
	staged, err := Stage(src, out, ".stage-*.tmp")
	if err != nil {
		t.Fatalf("Stage: %v", err)
	}
	t.Cleanup(func() { _ = staged.File.Close() })
	sum := sha256.Sum256(want)
	if staged.SHA256 != hex.EncodeToString(sum[:]) || staged.Size != int64(len(want)) {
		t.Fatalf("staged %s (%d bytes), want %x (%d bytes)", staged.SHA256, staged.Size, sum, len(want))
	}
	got, err := os.ReadFile(staged.File.Name())
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("staged bytes differ from the source (err %v)", err)
	}
	info, err := os.Stat(staged.File.Name())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("staged file = %v (err %v), want mode 0600", info, err)
	}
	if ents, _ := os.ReadDir(out); len(ents) != 1 {
		t.Fatalf("staging left %d files, want only the staged one", len(ents))
	}

	// A copy, never the same inode: writing it must not reach the source.
	if _, err := staged.File.WriteAt([]byte("X"), 0); err != nil {
		t.Fatalf("staged file is not writable through its handle: %v", err)
	}
	if after, _ := os.ReadFile(srcPath); !bytes.Equal(after, want) {
		t.Fatal("writing the staged file changed the source")
	}
	return staged
}

func TestStage(t *testing.T) {
	// Not asserted: whether the temp directory can clone depends on its volume.
	t.Logf("cloned=%v", stageFixture(t).Cloned)
}

func TestStageFallsBackToCopy(t *testing.T) {
	saved := cloneFile
	t.Cleanup(func() { cloneFile = saved })
	called := false
	cloneFile = func(*os.File, string) error { called = true; return errors.ErrUnsupported }
	if stageFixture(t).Cloned || !called {
		t.Fatalf("a refused clone must be tried (%v) and then copied", called)
	}
}

func TestStageFailureLeavesNothing(t *testing.T) {
	out := t.TempDir()
	src, err := os.Open(t.TempDir()) // a directory: neither path can read it
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = src.Close() }()
	saved := cloneFile
	t.Cleanup(func() { cloneFile = saved })
	cloneFile = func(*os.File, string) error { return errors.ErrUnsupported }
	if _, err := Stage(src, out, ".stage-*.tmp"); err == nil {
		t.Fatal("staging a directory succeeded")
	}
	if ents, _ := os.ReadDir(out); len(ents) != 0 {
		t.Fatalf("a failed stage left %d files", len(ents))
	}
}
