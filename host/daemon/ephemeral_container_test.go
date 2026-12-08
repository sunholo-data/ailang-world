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

func TestDaemonTaskBridgeRefusesWithoutEphemeralContainerBeforeDB(t *testing.T) {
	tmp := t.TempDir()
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "taskbridge-ws without ephemeral-container",
			cfg: Config{
				DBPath:        filepath.Join(tmp, "db1.db"),
				BindHost:      "127.0.0.1",
				BindPort:      0,
				WorkspaceRoot: wsRoot,
				TaskBridgeWS:  "ws://127.0.0.1:8765/bridge",
			},
		},
		{
			name: "taskbridge-mcp-ports without ephemeral-container",
			cfg: Config{
				DBPath:             filepath.Join(tmp, "db2.db"),
				BindHost:           "127.0.0.1",
				BindPort:           0,
				WorkspaceRoot:      wsRoot,
				TaskBridgeMCPPorts: []int{8001, 8002},
			},
		},
		{
			name: "invalid non-loopback taskbridge-ws",
			cfg: Config{
				DBPath:             filepath.Join(tmp, "db3.db"),
				BindHost:           "127.0.0.1",
				BindPort:           0,
				WorkspaceRoot:      wsRoot,
				EphemeralContainer: true,
				TaskBridgeWS:       "ws://192.168.1.5:8765/bridge",
			},
		},
		{
			name: "taskbridge-mcp-ports without taskbridge-ws",
			cfg: Config{
				DBPath:             filepath.Join(tmp, "db4.db"),
				BindHost:           "127.0.0.1",
				BindPort:           0,
				WorkspaceRoot:      wsRoot,
				EphemeralContainer: true,
				TaskBridgeMCPPorts: []int{8001},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(context.Background(), tc.cfg); err == nil {
				t.Fatalf("daemon.New(%s) unexpectedly succeeded", tc.name)
			}
			if _, statErr := os.Stat(tc.cfg.DBPath); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("DB file %s was created/touched despite refusal (statErr=%v)", tc.cfg.DBPath, statErr)
			}
		})
	}
}
