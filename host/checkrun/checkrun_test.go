package checkrun

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckrunHeadsAndSessionScrub(t *testing.T) {
	t.Setenv("WORLD_SESSION", "sentinel")
	r, err := Run(context.Background(), []string{"/bin/sh", "-c", "test -z \"$WORLD_SESSION\" || exit 9; i=0; while test $i -lt 500; do printf x; printf y >&2; i=$((i+1)); done"}, t.TempDir(), time.Second)
	if err != nil || r.ExitCode != 0 || r.Stdout != strings.Repeat("x", HeadBytes) || r.Stderr != strings.Repeat("y", HeadBytes) {
		t.Fatalf("result %+v err %v", r, err)
	}
}

func TestCheckrunWallCapKillsProcessGroup(t *testing.T) {
	dir := t.TempDir()
	start := time.Now()
	r, err := Run(context.Background(), []string{"/bin/sh", "-c", "(sleep .4; echo escaped > marker) & wait"}, dir, 50*time.Millisecond)
	if err == nil || time.Since(start) > time.Second {
		t.Fatalf("wall cap: %+v %v in %s", r, err, time.Since(start))
	}
	time.Sleep(450 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(dir, "marker")); !os.IsNotExist(err) {
		t.Fatal("descendant survived wall cap")
	}
}

func TestCheckrunDeclaresInvalidInputs(t *testing.T) {
	if _, err := Run(context.Background(), nil, t.TempDir(), time.Second); err == nil {
		t.Fatal("empty argv accepted")
	}
}

func TestCheckrunCompleteOutput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := t.TempDir()
	payload := strings.Repeat("body\n", 1000)
	argv := []string{"/bin/sh", "-c", `printf '%s' "$1"; printf '%s' "$1" >&2`, "fixture", payload}
	r, err := RunOutput(ctx, argv, dir, 5*time.Second, []string{"PATH=/usr/bin:/bin"}, len(payload))
	if err != nil || r.ExitCode != 0 || r.Stdout != payload || r.Stderr != payload[:HeadBytes] {
		t.Fatalf("complete stdout and bounded diagnostic: stdout=%d stderr=%d err=%v", len(r.Stdout), len(r.Stderr), err)
	}
	r, err = RunOutput(ctx, argv, dir, 5*time.Second, nil, len(payload)-1)
	if err == nil || !strings.Contains(err.Error(), "complete stdout limit exceeded") || len(r.Stdout) != len(payload)-1 {
		t.Fatalf("truncated complete stdout was accepted: %d bytes, %v", len(r.Stdout), err)
	}
	for _, limit := range []int{0, 1<<20 + 1} {
		if _, err := RunOutput(ctx, argv, dir, 5*time.Second, nil, limit); err == nil {
			t.Fatalf("invalid output limit %d was accepted", limit)
		}
	}
}

func TestCheckrunCompleteOutputScrubsInheritedEnv(t *testing.T) {
	t.Setenv("AILANG_REGISTRY_API_KEY", "fixture-registry")
	t.Setenv("WORLD_SESSION", "fixture-session")
	t.Setenv("CHECKRUN_PUBLIC_FIXTURE", "present")
	argv := []string{"/bin/sh", "-c", `test -z "${AILANG_REGISTRY_API_KEY+x}${WORLD_SESSION+x}" || exit 42; printf '%s' "$CHECKRUN_PUBLIC_FIXTURE"`}
	r, err := RunOutput(context.Background(), argv, t.TempDir(), 30*time.Second, nil, 64)
	if err != nil || r.ExitCode != 0 || r.Stdout != "present" {
		t.Fatalf("nil-env child scrub: result %+v, error %v", r, err)
	}
}
