package broker

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

func TestExecLongRecoverAfterKill9(t *testing.T) {
	dir, ready := crashLongRun(t, "released", ExecLongStatusRunning)
	if birth, live := agentrun.ProcessIdentity(ready.Record.PID); !live || birth != ready.Record.Birth {
		t.Fatal("orphaned running group did not survive helper SIGKILL")
	}
	if strings.TrimSpace(longRead(t, filepath.Join(dir, "marker"))) != "started" {
		t.Fatal("run did not execute before helper death")
	}
	requireCrashAbandoned(t, ready, "daemon restarted")
}

func TestExecLongCrashBeforePublicationNeverRuns(t *testing.T) {
	dir, ready := crashLongRun(t, "intent", execLongIntent)
	waitLongCrash(t, func() bool { return procbound.GroupEmpty(ready.Record.PGID) }, "EOF gate group exit")
	requireCrashAbandoned(t, ready, "daemon restarted before launch")
	if _, err := os.Stat(filepath.Join(dir, "marker")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unpublished command ran: %v", err)
	}
}

func TestExecLongCrashWhileGatedNeverRuns(t *testing.T) {
	dir, ready := crashLongRun(t, "gated", execLongGated)
	if birth, live := agentrun.ProcessIdentity(ready.Record.PID); !live || birth != ready.Record.Birth {
		t.Fatal("gated recovery fixture did not survive to the birth check")
	}
	requireCrashAbandoned(t, ready, "daemon restarted before launch")
	if _, err := os.Stat(filepath.Join(dir, "marker")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("gated command ran: %v", err)
	}
}

func TestExecLongLaunchGateSoleWriter(t *testing.T) {
	dir, ready := crashLongRun(t, "sole", ExecLongStatusRunning)
	checkSibling := func() {
		t.Helper()
		if birth, live := agentrun.ProcessIdentity(ready.Sibling); !live || birth != ready.SiblingBirth {
			t.Fatalf("sibling did not survive: %d", ready.Sibling)
		}
	}
	checkSibling()
	waitLongCrash(t, func() bool { return procbound.GroupEmpty(ready.Record.PGID) }, "sole writer EOF")
	checkSibling()
	if got := strings.TrimSpace(longRead(t, filepath.Join(dir, "status"))); got != strconv.Itoa(125) {
		t.Fatalf("gate exit = %s, want 125", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "marker")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("gate EOF ran the command: %v", err)
	}
	requireCrashAbandoned(t, ready, "daemon restarted")
}
