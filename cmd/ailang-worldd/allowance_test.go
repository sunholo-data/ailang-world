package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestAllowanceListAndRevokeCLI(t *testing.T) {
	credPath := filepath.Join(t.TempDir(), "credentials.db")
	st, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatalf("OpenCredentials: %v", err)
	}
	const now int64 = 1_776_000_000
	al := approval.StandingAllowance{
		Schema:       approval.AllowanceSchema,
		PresetName:   "world-agy",
		PresetSHA256: strings.Repeat("a", 64),
		Profile:      approval.ProfileRef{Project: "ailang-world", Digest: "sha256:" + strings.Repeat("b", 64)},
		Repos:        []string{"/repo/ailang-world"},
		Grants: []approval.Grant{
			{Effect: "Workspace.Read", Scope: "*", Budget: 50},
		},
		TTLSeconds:         7200,
		MaxPerDay:          10,
		ValidDays:          30,
		WorldDB:            "/state/world.db",
		CredentialsDB:      "/state/credentials.db",
		WorkspaceRoot:      "/state/workspaces",
		ExcludeMissionLoop: true,
	}
	payload, err := approval.CanonicalAllowance(al)
	if err != nil {
		t.Fatalf("CanonicalAllowance: %v", err)
	}
	digest, err := approval.AllowanceDigest(al)
	if err != nil {
		t.Fatalf("AllowanceDigest: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := st.GrantAllowance(ctx, store.StandingAllowanceRow{
		AllowanceID:    "sa-1111222233334444",
		PresetName:     "world-agy",
		PresetSHA256:   strings.Repeat("a", 64),
		ProfileProject: "ailang-world",
		ProfileDigest:  "sha256:" + strings.Repeat("b", 64),
		Payload:        payload,
		Digest:         hex.EncodeToString(digest[:]),
		Challenge:      strings.Repeat("c", 64),
		MaxPerDay:      10,
		TTLS:           7200,
		ApprovedAt:     now - 10,
		ExpiresAt:      (now - 10) + 30*86400,
		ApprovedBy:     "tty",
	}); err != nil {
		t.Fatalf("GrantAllowance: %v", err)
	}
	_ = st.Close()

	env := sessionEnv{now: func() int64 { return now }}

	// 1. allowance list --json returns the active allowance.
	var out, errOut bytes.Buffer
	if code := runAllowance([]string{"list", "--json", "--credentials-db", credPath}, &out, &errOut, env); code != exitOK {
		t.Fatalf("allowance list exit=%d stderr=%s", code, errOut.String())
	}
	var items []allowanceListItem
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal list: %v (%s)", err, out.String())
	}
	if len(items) != 1 || items[0].AllowanceID != "sa-1111222233334444" || items[0].Status != "active" || items[0].DrawsToday != 0 {
		t.Fatalf("unexpected list items: %+v", items)
	}

	// 2. allowance revoke by preset name revokes it.
	out.Reset()
	errOut.Reset()
	if code := runAllowance([]string{"revoke", "world-agy", "--reason", "rotating", "--credentials-db", credPath}, &out, &errOut, env); code != exitOK {
		t.Fatalf("allowance revoke exit=%d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "revoked standing allowance sa-1111222233334444") {
		t.Fatalf("unexpected revoke output: %s", out.String())
	}

	// 3. allowance list (default active only) is now empty; --all shows revoked.
	out.Reset()
	errOut.Reset()
	if code := runAllowance([]string{"list", "--json", "--credentials-db", credPath}, &out, &errOut, env); code != exitOK {
		t.Fatalf("allowance list after revoke exit=%d stderr=%s", code, errOut.String())
	}
	items = nil
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal empty list: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 active allowances after revoke, got %d", len(items))
	}

	out.Reset()
	errOut.Reset()
	if code := runAllowance([]string{"list", "--all", "--json", "--credentials-db", credPath}, &out, &errOut, env); code != exitOK {
		t.Fatalf("allowance list --all exit=%d stderr=%s", code, errOut.String())
	}
	items = nil
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal --all list: %v", err)
	}
	if len(items) != 1 || items[0].Status != "revoked" || items[0].RevokedReason != "rotating" {
		t.Fatalf("unexpected --all list items: %+v", items)
	}

	// 4. --from-allowance without --preset is refused.
	out.Reset()
	errOut.Reset()
	if code := runEpisodeStart([]string{"--from-allowance", "ep-1"}, &out, &errOut, env); code == exitOK {
		t.Fatalf("expected --from-allowance without --preset to be refused")
	}
	if !strings.Contains(errOut.String(), "--from-allowance requires a launch preset") {
		t.Fatalf("unexpected error for --from-allowance without --preset: %s", errOut.String())
	}
}

func TestAllowanceListStaleDetection(t *testing.T) {
	tmp := t.TempDir()
	presetsDir := filepath.Join(tmp, "presets")
	profilesDir := filepath.Join(tmp, "profiles")
	if err := os.MkdirAll(presetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(profilesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	origProfile := `{
  "profile": "world/exec-profile/v1",
  "project": "demo-proj",
  "root": ".",
  "path": ["/bin", "/usr/bin"],
  "timeout_ms": 9000,
  "probe": ["/bin/sh", "-c", "true"],
  "commands": {
    "check": {"argv": ["/bin/sh", "-c", "true"], "positional": "relpath", "max_args": 4}
  }
}`
	profPath := filepath.Join(profilesDir, "demo-proj.json")
	if err := os.WriteFile(profPath, []byte(origProfile), 0o600); err != nil {
		t.Fatal(err)
	}
	parsedProf, err := broker.ParseExecProfile([]byte(origProfile))
	if err != nil {
		t.Fatalf("ParseExecProfile: %v", err)
	}

	origPreset := `{
  "schema": "world/preset/v1",
  "name": "demo-preset",
  "repo": "/repo/demo-proj",
  "remote": "origin",
  "base": "main",
  "agent": "claude",
  "profile": "demo-proj",
  "ttl_s": 7200,
  "grants": [{"effect": "Workspace.Read", "scope": "*", "budget": 50}],
  "daemon": "service"
}`
	presetPath := filepath.Join(presetsDir, "demo-preset.json")
	if err := os.WriteFile(presetPath, []byte(origPreset), 0o600); err != nil {
		t.Fatal(err)
	}
	presetHex := strings.TrimPrefix(serviceHash([]byte(origPreset)), "sha256:")

	credPath := filepath.Join(tmp, "credentials.db")
	st, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatalf("OpenCredentials: %v", err)
	}
	const now int64 = 1_776_000_000
	al := approval.StandingAllowance{
		Schema:       approval.AllowanceSchema,
		PresetName:   "demo-preset",
		PresetSHA256: presetHex,
		Profile:      approval.ProfileRef{Project: "demo-proj", Digest: parsedProf.Digest},
		Repos:        []string{"/repo/demo-proj"},
		Grants: []approval.Grant{
			{Effect: "Workspace.Read", Scope: "*", Budget: 50},
		},
		TTLSeconds:         7200,
		MaxPerDay:          10,
		ValidDays:          30,
		WorldDB:            "/state/world.db",
		CredentialsDB:      "/state/credentials.db",
		WorkspaceRoot:      "/state/workspaces",
		ExcludeMissionLoop: true,
	}
	payload, err := approval.CanonicalAllowance(al)
	if err != nil {
		t.Fatalf("CanonicalAllowance: %v", err)
	}
	digest, err := approval.AllowanceDigest(al)
	if err != nil {
		t.Fatalf("AllowanceDigest: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := st.GrantAllowance(ctx, store.StandingAllowanceRow{
		AllowanceID:    "sa-aaaa1111bbbb2222",
		PresetName:     "demo-preset",
		PresetSHA256:   presetHex,
		ProfileProject: "demo-proj",
		ProfileDigest:  parsedProf.Digest,
		Payload:        payload,
		Digest:         hex.EncodeToString(digest[:]),
		Challenge:      strings.Repeat("d", 64),
		MaxPerDay:      10,
		TTLS:           7200,
		ApprovedAt:     now - 10,
		ExpiresAt:      (now - 10) + 30*86400,
		ApprovedBy:     "tty",
	}); err != nil {
		t.Fatalf("GrantAllowance: %v", err)
	}
	_ = st.Close()

	env := sessionEnv{now: func() int64 { return now }}
	runList := func(extraArgs ...string) (string, []allowanceListItem) {
		t.Helper()
		baseArgs := append([]string{"list", "--credentials-db", credPath}, extraArgs...)
		var textOut, errOut bytes.Buffer
		if code := runAllowance(baseArgs, &textOut, &errOut, env); code != exitOK {
			t.Fatalf("allowance list text exit=%d stderr=%s", code, errOut.String())
		}
		var jsonOut bytes.Buffer
		errOut.Reset()
		jsonArgs := append([]string{"list", "--json", "--credentials-db", credPath}, extraArgs...)
		if code := runAllowance(jsonArgs, &jsonOut, &errOut, env); code != exitOK {
			t.Fatalf("allowance list json exit=%d stderr=%s", code, errOut.String())
		}
		var items []allowanceListItem
		if err := json.Unmarshal(jsonOut.Bytes(), &items); err != nil {
			t.Fatalf("unmarshal list: %v (%s)", err, jsonOut.String())
		}
		return textOut.String(), items
	}

	dirFlags := []string{"--presets-dir", presetsDir, "--exec-profiles-dir", profilesDir}

	// 1. Fresh allowance is not stale.
	text, items := runList(dirFlags...)
	if strings.Contains(text, "STALE") {
		t.Fatalf("expected fresh allowance text without STALE, got: %s", text)
	}
	if len(items) != 1 || items[0].Stale || items[0].StaleReason != "" {
		t.Fatalf("expected fresh allowance in JSON, got: %+v", items)
	}

	// 2. Modified exec profile marks allowance stale.
	editedProfile := strings.Replace(origProfile, `"timeout_ms": 9000`, `"timeout_ms": 8000`, 1)
	if err := os.WriteFile(profPath, []byte(editedProfile), 0o600); err != nil {
		t.Fatal(err)
	}
	text, items = runList(dirFlags...)
	if !strings.Contains(text, "STALE (exec profile changed)") {
		t.Fatalf("expected STALE (exec profile changed) in text, got: %s", text)
	}
	if len(items) != 1 || !items[0].Stale || !strings.Contains(items[0].StaleReason, "exec profile") {
		t.Fatalf("expected stale profile in JSON, got: %+v", items)
	}

	// 3. Restore exec profile and modify preset file.
	if err := os.WriteFile(profPath, []byte(origProfile), 0o600); err != nil {
		t.Fatal(err)
	}
	editedPreset := strings.Replace(origPreset, `"ttl_s": 7200`, `"ttl_s": 3600`, 1)
	if err := os.WriteFile(presetPath, []byte(editedPreset), 0o600); err != nil {
		t.Fatal(err)
	}
	text, items = runList(dirFlags...)
	if !strings.Contains(text, "STALE (preset changed)") {
		t.Fatalf("expected STALE (preset changed) in text, got: %s", text)
	}
	if len(items) != 1 || !items[0].Stale || !strings.Contains(items[0].StaleReason, "preset") {
		t.Fatalf("expected stale preset in JSON, got: %+v", items)
	}

	// 4. Missing preset file marks allowance stale.
	if err := os.Remove(presetPath); err != nil {
		t.Fatal(err)
	}
	text, items = runList(dirFlags...)
	if !strings.Contains(text, "STALE (preset missing)") {
		t.Fatalf("expected STALE (preset missing) in text, got: %s", text)
	}
	if len(items) != 1 || !items[0].Stale || !strings.Contains(items[0].StaleReason, "preset missing") {
		t.Fatalf("expected stale preset missing in JSON, got: %+v", items)
	}

	// 5. Missing directories degrade gracefully without failing or false-positive stale.
	text, items = runList("--presets-dir", filepath.Join(tmp, "no-presets"), "--exec-profiles-dir", filepath.Join(tmp, "no-profiles"))
	if strings.Contains(text, "STALE") {
		t.Fatalf("expected graceful degradation without STALE, got: %s", text)
	}
	if len(items) != 1 || items[0].Stale {
		t.Fatalf("expected non-stale when dirs missing, got: %+v", items)
	}
}
