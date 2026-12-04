package broker

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/sunholo-data/ailang-world/host/procbound"
)

func observeLong(t *testing.T, fn func(string, execLongRecord) error) context.Context {
	t.Helper()
	return context.WithValue(boundedTestContext(t), execLongObserverKey{}, fn)
}

func requireLongGone(t *testing.T, f *execLongFixture, rec execLongRecord, marker string) {
	t.Helper()
	for _, name := range []string{execLongRecordPath(f.state, rec.Episode, rec.RunID),
		rec.Staged.RunDir, rec.Staged.SettingsPath, rec.Staged.GitDir, marker} {
		if name == "" {
			continue
		}
		if _, err := os.Lstat(name); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("failed launch changed %q: %v", name, err)
		}
	}
	if f.mgr.ActiveCount() != 0 || (rec.PGID > 0 && !procbound.GroupEmpty(rec.PGID)) {
		t.Fatalf("failed launch left reservation or group: %+v", rec)
	}
}
