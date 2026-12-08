package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/container"
)

func TestDaemonEphemeralContainerRefusesBeforeOpeningDB(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "never-created.db")
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	// Explicitly inject a failing gate (and on darwin the real gate also refuses).
	orig := containerGateCheck
	containerGateCheck = func(addr, db, creds, ws string) error {
		return container.CheckGate(container.ContainerEnv{
			GOOS:            "darwin",
			Addr:            addr,
			RootReadOnly:    false,
			DBPath:          db,
			CredentialsPath: creds,
			WorkspaceRoot:   ws,
		})
	}
	t.Cleanup(func() { containerGateCheck = orig })

	_, err := New(context.Background(), Config{
		DBPath:             dbPath,
		BindHost:           "127.0.0.1",
		BindPort:           0,
		WorkspaceRoot:      wsRoot,
		EphemeralContainer: true,
	})
	if err == nil {
		t.Fatalf("daemon.New(EphemeralContainer=true) succeeded, want refusal")
	}
	if !errors.Is(err, container.ErrContainerGateRefused) {
		t.Fatalf("err = %v, want ErrContainerGateRefused", err)
	}
	// Prove refusal happened BEFORE opening/creating any DB file.
	if _, statErr := os.Stat(dbPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("DB file %s was created/touched despite container gate refusal (statErr=%v)", dbPath, statErr)
	}
}
