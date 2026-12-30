package container

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func validContainerEnv() ContainerEnv {
	return ContainerEnv{
		GOOS:            "linux",
		Addr:            "127.0.0.1:7644",
		RootReadOnly:    true,
		DBPath:          "/tmp/world/world.db",
		CredentialsPath: "/tmp/world/credentials.db",
		WorkspaceRoot:   "/tmp/world-ws",
	}
}

func TestEphemeralContainerGate_Valid(t *testing.T) {
	// 1. Read-only rootfs on 127.0.0.1
	env := validContainerEnv()
	if err := CheckGate(env); err != nil {
		t.Fatalf("valid read-only linux container refused: %v", err)
	}

	// 2. IPv6 canonical loopback [::1]
	for _, addr := range []string{"[::1]:7644", "http://[::1]:7644", "[::1]", "::1", "127.0.0.1", "http://127.0.0.1:7644/"} {
		e := validContainerEnv()
		e.Addr = addr
		if err := CheckGate(e); err != nil {
			t.Fatalf("canonical loopback addr %q refused: %v", addr, err)
		}
	}

	// 3. Writable rootfs WITH matching sentinel file digest
	sentinel := filepath.Join(t.TempDir(), ".ple-container-sentinel")
	payload := []byte("ple-build-2026-12-08-verified\n")
	if err := os.WriteFile(sentinel, payload, 0o444); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	e := validContainerEnv()
	e.RootReadOnly = false
	e.SentinelPath = sentinel
	e.ExpectedSentinelDigest = hexSum
	if err := CheckGate(e); err != nil {
		t.Fatalf("matching sentinel digest refused: %v", err)
	}

	// Also accepts sha256: prefix
	e.ExpectedSentinelDigest = "sha256:" + hexSum
	if err := CheckGate(e); err != nil {
		t.Fatalf("matching sentinel sha256: digest refused: %v", err)
	}

	// 4. Cloud Run Job container (writable overlayfs rootfs + CLOUD_RUN_JOB + CLOUD_RUN_EXECUTION)
	cr := validContainerEnv()
	cr.RootReadOnly = false
	cr.Addr = "127.0.0.1:0"
	cr.CloudRunJob = "ailang-agent-executor-codex-go"
	cr.CloudRunExecution = "ailang-agent-executor-codex-go-abc12"
	if err := CheckGate(cr); err != nil {
		t.Fatalf("valid Cloud Run Job container refused: %v", err)
	}
}

func TestMutContainerFenceBypass_CloudRun(t *testing.T) {
	validCloudRun := func() ContainerEnv {
		return ContainerEnv{
			GOOS:              "linux",
			Addr:              "127.0.0.1:0",
			RootReadOnly:      false,
			CloudRunJob:       "ailang-agent-executor-codex-go",
			CloudRunExecution: "ailang-agent-executor-codex-go-abc12",
			DBPath:            "/tmp/world-remote-ep1/state/world.db",
			CredentialsPath:   "/tmp/world-remote-ep1/state/credentials.db",
			WorkspaceRoot:     "/tmp/world-remote-ep1/ws",
		}
	}
	if err := CheckGate(validCloudRun()); err != nil {
		t.Fatalf("baseline Cloud Run env refused: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*ContainerEnv)
	}{
		{"macos_with_cloud_run_env", func(e *ContainerEnv) { e.GOOS = "darwin" }},
		{"windows_with_cloud_run_env", func(e *ContainerEnv) { e.GOOS = "windows" }},
		{"missing_cloud_run_execution", func(e *ContainerEnv) { e.CloudRunExecution = "" }},
		{"missing_cloud_run_job", func(e *ContainerEnv) { e.CloudRunJob = "" }},
		{"padded_cloud_run_job", func(e *ContainerEnv) { e.CloudRunJob = " job " }},
		{"slash_cloud_run_execution", func(e *ContainerEnv) { e.CloudRunExecution = "exec/1" }},
		{"uppercase_cloud_run_job", func(e *ContainerEnv) { e.CloudRunJob = "MyJob" }},
		{"cloud_run_non_loopback_addr", func(e *ContainerEnv) { e.Addr = "0.0.0.0:7644" }},
		{"cloud_run_localhost_addr", func(e *ContainerEnv) { e.Addr = "localhost:7644" }},
		{"cloud_run_db_outside_tmp", func(e *ContainerEnv) { e.DBPath = "/home/ailang/world.db" }},
		{"cloud_run_creds_outside_tmp", func(e *ContainerEnv) { e.CredentialsPath = "/var/tmp/credentials.db" }},
		{"cloud_run_ws_outside_tmp", func(e *ContainerEnv) { e.WorkspaceRoot = "/workspace/repo" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := validCloudRun()
			tc.mutate(&env)
			err := CheckGate(env)
			if err == nil {
				t.Fatalf("MUT-CONTAINER-FENCE-BYPASS CloudRun (%s): gate admitted mutated env %+v", tc.name, env)
			}
			if !errors.Is(err, ErrContainerGateRefused) {
				t.Fatalf("MUT-CONTAINER-FENCE-BYPASS CloudRun (%s): err %v does not wrap ErrContainerGateRefused", tc.name, err)
			}
		})
	}
}

// TestMutContainerFenceBypass implements MUT-CONTAINER-FENCE-BYPASS:
// flipping ANY single condition of a passing ContainerEnv MUST refuse.
func TestMutContainerFenceBypass(t *testing.T) {
	tmp := t.TempDir()
	sentinel := filepath.Join(tmp, "sentinel")
	if err := os.WriteFile(sentinel, []byte("real-sentinel"), 0o444); err != nil {
		t.Fatal(err)
	}
	symlinkSentinel := filepath.Join(tmp, "sentinel-link")
	if err := os.Symlink(sentinel, symlinkSentinel); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("real-sentinel"))
	realHex := hex.EncodeToString(sum[:])

	cases := []struct {
		name   string
		mutate func(*ContainerEnv)
	}{
		{"macos_goos", func(e *ContainerEnv) { e.GOOS = "darwin" }},
		{"windows_goos", func(e *ContainerEnv) { e.GOOS = "windows" }},
		{"empty_goos", func(e *ContainerEnv) { e.GOOS = "" }},
		{"addr_all_interfaces", func(e *ContainerEnv) { e.Addr = "0.0.0.0:7644" }},
		{"addr_ipv6_any", func(e *ContainerEnv) { e.Addr = "[::]:7644" }},
		{"addr_lan_ip", func(e *ContainerEnv) { e.Addr = "192.168.1.10:7644" }},
		{"addr_localhost_name", func(e *ContainerEnv) { e.Addr = "localhost:7644" }},
		{"addr_non_canonical_loopback", func(e *ContainerEnv) { e.Addr = "127.0.0.2:7644" }},
		{"addr_empty", func(e *ContainerEnv) { e.Addr = "" }},
		{"writable_root_no_sentinel", func(e *ContainerEnv) {
			e.RootReadOnly = false
			e.SentinelPath = ""
			e.ExpectedSentinelDigest = ""
		}},
		{"writable_root_missing_sentinel_file", func(e *ContainerEnv) {
			e.RootReadOnly = false
			e.SentinelPath = filepath.Join(tmp, "does-not-exist")
			e.ExpectedSentinelDigest = realHex
		}},
		{"writable_root_wrong_sentinel_digest", func(e *ContainerEnv) {
			e.RootReadOnly = false
			e.SentinelPath = sentinel
			e.ExpectedSentinelDigest = "0000000000000000000000000000000000000000000000000000000000000000"
		}},
		{"writable_root_symlink_sentinel", func(e *ContainerEnv) {
			e.RootReadOnly = false
			e.SentinelPath = symlinkSentinel
			e.ExpectedSentinelDigest = realHex
		}},
		{"db_under_home", func(e *ContainerEnv) { e.DBPath = "/Users/mark/.ailang/world/world.db" }},
		{"db_dotdot_escape", func(e *ContainerEnv) { e.DBPath = "/tmp/../var/world.db" }},
		{"db_tmp_prefix_spoof", func(e *ContainerEnv) { e.DBPath = "/tmp2/world.db" }},
		{"db_bare_tmp", func(e *ContainerEnv) { e.DBPath = "/tmp" }},
		{"db_empty", func(e *ContainerEnv) { e.DBPath = "" }},
		{"creds_outside_tmp", func(e *ContainerEnv) { e.CredentialsPath = "/home/user/.ailang/world/credentials.db" }},
		{"creds_dotdot_escape", func(e *ContainerEnv) { e.CredentialsPath = "/tmp/world/../../etc/credentials.db" }},
		{"creds_empty", func(e *ContainerEnv) { e.CredentialsPath = "" }},
		{"workspace_outside_tmp", func(e *ContainerEnv) { e.WorkspaceRoot = "/home/user/world-ws" }},
		{"workspace_dotdot_escape", func(e *ContainerEnv) { e.WorkspaceRoot = "/tmp/ws/../escape" }},
		{"workspace_empty", func(e *ContainerEnv) { e.WorkspaceRoot = "" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := validContainerEnv()
			tc.mutate(&env)
			err := CheckGate(env)
			if err == nil {
				t.Fatalf("MUT-CONTAINER-FENCE-BYPASS (%s): gate admitted mutated env %+v", tc.name, env)
			}
			if !errors.Is(err, ErrContainerGateRefused) {
				t.Fatalf("MUT-CONTAINER-FENCE-BYPASS (%s): err %v does not wrap ErrContainerGateRefused", tc.name, err)
			}
		})
	}
}
