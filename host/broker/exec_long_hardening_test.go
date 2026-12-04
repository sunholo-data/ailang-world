package broker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExecLongCopyFallbackHonoursCtx(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "copy")
	if err := os.WriteFile(filepath.Join(src, "x"), []byte("input"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := copySnapshotTree(ctx, src, dst, 100); !errors.Is(err, context.Canceled) {
		t.Fatalf("copy error = %v", err)
	}
	if _, err := os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cancelled copy made destination: %v", err)
	}
	if _, err := computeSnapshotDigest(ctx, t.TempDir()); !errors.Is(err, context.Canceled) {
		t.Fatalf("digest error = %v", err)
	}
}

func TestExecLongTerminalRunsArePruned(t *testing.T) {
	m := NewExecLongManager(ExecLongManagerConfig{})
	now := time.Unix(100000, 0)
	m.runs["expired"] = &execLongRun{status: ExecLongStatusFinished, endedAt: now.Add(-execLongRetention - time.Second)}
	m.runs["fresh"] = &execLongRun{status: ExecLongStatusFinished, endedAt: now.Add(-execLongRetention)}
	m.runs["live"] = &execLongRun{status: ExecLongStatusRunning, startedAt: now.Add(-2 * execLongRetention)}
	m.pruneRunsLocked(now)
	if m.runs["expired"] != nil || m.runs["fresh"] == nil || m.runs["live"] == nil {
		t.Fatalf("wrong retained runs: %v", m.runs)
	}
}
