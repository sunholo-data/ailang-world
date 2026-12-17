package daemon

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
)

func TestSurfaceAllowancesLifecycleWithPasskey(t *testing.T) {
	a := newApprovalRig(t)
	a.enrolPasskey("mark", apPasskey, apOrigin)
	presetsDir := t.TempDir()
	a.d.presetsDir = presetsDir
	presetJSON := `{
  "schema": "world/preset/v1",
  "name": "demo-preset",
  "repo": "/tmp/demo-repo",
  "remote": "origin",
  "base": "main",
  "agent": "claude",
  "ttl_s": 7200,
  "grants": [
    {"effect": "Workspace.Read", "scope": "worktree", "budget": 100}
  ],
  "daemon": "service"
}`
	if err := os.WriteFile(filepath.Join(presetsDir, "demo-preset.json"), []byte(presetJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	postAllowances := func(body []byte) *httptest.ResponseRecorder {
		return a.serve("POST", "/surface/allowances", apLoopback, body,
			"Origin", apOrigin, "Sec-Fetch-Site", "same-origin", "Content-Type", "application/json")
	}

	// 1. GET /surface/allowances.json initially empty, with enrolled passkey.
	rec := a.serve("GET", "/surface/allowances.json", apLoopback, nil)
	if rec.Code != 200 {
		t.Fatalf("GET allowances status %d body %s", rec.Code, rec.Body)
	}
	var list surfaceAllowancesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if list.Schema != surfaceAllowancesSchema || len(list.Allowances) != 0 || len(list.Passkeys) == 0 {
		t.Fatalf("initial allowances = %+v", list)
	}

	// 2. Cross-origin POST is refused.
	cross := a.serve("POST", "/surface/allowances", apLoopback, []byte(`{"v":1,"action":"prepare","preset":"demo-preset"}`),
		"Origin", "https://evil.example", "Sec-Fetch-Site", "same-origin", "Content-Type", "application/json")
	requireRefusal(t, "cross-origin", cross, 403, "CrossOrigin")

	// 3. Prepare challenge.
	prepRec := postAllowances([]byte(`{"v":1,"action":"prepare","preset":"demo-preset","max_per_day":5,"valid_days":7}`))
	if prepRec.Code != 200 {
		t.Fatalf("prepare status %d body %s", prepRec.Code, prepRec.Body)
	}
	var prep struct {
		V         int    `json:"v"`
		Preset    string `json:"preset"`
		Digest    string `json:"digest"`
		Challenge string `json:"challenge"`
		ExpiresAt int64  `json:"expires_at"`
		MaxPerDay int    `json:"max_per_day"`
		ValidDays int    `json:"valid_days"`
	}
	if err := json.Unmarshal(prepRec.Body.Bytes(), &prep); err != nil {
		t.Fatal(err)
	}
	if prep.Preset != "demo-preset" || len(prep.Digest) != 64 || len(prep.Challenge) != 64 || prep.MaxPerDay != 5 || prep.ValidDays != 7 {
		t.Fatalf("prepare = %+v", prep)
	}

	// 4. Sign with enrolled passkey and grant.
	syntheticRow := store.MintRequestRow{
		Digest:    prep.Digest,
		Challenge: prep.Challenge,
		ExpiresAt: prep.ExpiresAt,
	}
	assertion := assertionFor(t, apPasskey, syntheticRow, 2)
	grantBody, err := json.Marshal(map[string]any{
		"v":         1,
		"action":    "grant",
		"challenge": prep.Challenge,
		"webauthn":  json.RawMessage(assertion),
	})
	if err != nil {
		t.Fatal(err)
	}
	grantRec := postAllowances(grantBody)
	if grantRec.Code != 200 {
		t.Fatalf("grant status %d body %s", grantRec.Code, grantRec.Body)
	}
	var granted struct {
		AllowanceID string `json:"allowance_id"`
		PresetName  string `json:"preset_name"`
		ApprovedBy  string `json:"approved_by"`
	}
	if err := json.Unmarshal(grantRec.Body.Bytes(), &granted); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(granted.AllowanceID, "sa-") || granted.PresetName != "demo-preset" || granted.ApprovedBy != "webauthn:mark" {
		t.Fatalf("granted = %+v", granted)
	}

	// 5. Replaying the same challenge is refused.
	requireRefusal(t, "replay challenge", postAllowances(grantBody), 409, "Conflict")

	// 6. GET /surface/allowances.json now lists the active allowance.
	rec2 := a.serve("GET", "/surface/allowances.json", apLoopback, nil)
	if rec2.Code != 200 {
		t.Fatalf("GET allowances after grant: %d %s", rec2.Code, rec2.Body)
	}
	var list2 surfaceAllowancesResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &list2); err != nil {
		t.Fatal(err)
	}
	if len(list2.Allowances) != 1 || list2.Allowances[0].AllowanceID != granted.AllowanceID || list2.Allowances[0].MaxPerDay != 5 {
		t.Fatalf("allowances after grant = %+v", list2.Allowances)
	}

	// 7. Revoke the allowance.
	revBody, _ := json.Marshal(map[string]any{
		"v":      1,
		"action": "revoke",
		"id":     granted.AllowanceID,
		"reason": "test revoke",
	})
	revRec := postAllowances(revBody)
	if revRec.Code != 200 {
		t.Fatalf("revoke status %d body %s", revRec.Code, revRec.Body)
	}
	// Second revoke refuses as already revoked.
	requireRefusal(t, "double revoke", postAllowances(revBody), 409, "Conflict")

	// 8. GET /surface/allowances.json is empty again.
	rec3 := a.serve("GET", "/surface/allowances.json", apLoopback, nil)
	var list3 surfaceAllowancesResponse
	if err := json.Unmarshal(rec3.Body.Bytes(), &list3); err != nil {
		t.Fatal(err)
	}
	if len(list3.Allowances) != 0 {
		t.Fatalf("allowances after revoke = %+v", list3.Allowances)
	}
}

func TestSurfaceAllowancesStaleDetection(t *testing.T) {
	a := newApprovalRig(t)
	a.enrolPasskey("mark", apPasskey, apOrigin)
	presetsDir := t.TempDir()
	profilesDir := t.TempDir()
	a.d.presetsDir = presetsDir
	a.d.execProfilesDir = profilesDir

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

	origPreset := `{
  "schema": "world/preset/v1",
  "name": "demo-preset",
  "repo": "/tmp/demo-repo",
  "remote": "origin",
  "base": "main",
  "agent": "claude",
  "profile": "demo-proj",
  "ttl_s": 7200,
  "grants": [
    {"effect": "Workspace.Read", "scope": "worktree", "budget": 100}
  ],
  "daemon": "service"
}`
	presetPath := filepath.Join(presetsDir, "demo-preset.json")
	if err := os.WriteFile(presetPath, []byte(origPreset), 0o600); err != nil {
		t.Fatal(err)
	}

	postAllowances := func(body []byte) *httptest.ResponseRecorder {
		return a.serve("POST", "/surface/allowances", apLoopback, body,
			"Origin", apOrigin, "Sec-Fetch-Site", "same-origin", "Content-Type", "application/json")
	}
	getAllowances := func() surfaceAllowancesResponse {
		t.Helper()
		rec := a.serve("GET", "/surface/allowances.json", apLoopback, nil)
		if rec.Code != 200 {
			t.Fatalf("GET allowances status %d body %s", rec.Code, rec.Body)
		}
		var resp surfaceAllowancesResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Prepare and grant allowance.
	prepRec := postAllowances([]byte(`{"v":1,"action":"prepare","preset":"demo-preset","max_per_day":5,"valid_days":7}`))
	if prepRec.Code != 200 {
		t.Fatalf("prepare status %d body %s", prepRec.Code, prepRec.Body)
	}
	var prep struct {
		Digest    string `json:"digest"`
		Challenge string `json:"challenge"`
		ExpiresAt int64  `json:"expires_at"`
	}
	if err := json.Unmarshal(prepRec.Body.Bytes(), &prep); err != nil {
		t.Fatal(err)
	}
	assertion := assertionFor(t, apPasskey, store.MintRequestRow{
		Digest:    prep.Digest,
		Challenge: prep.Challenge,
		ExpiresAt: prep.ExpiresAt,
	}, 2)
	grantBody, err := json.Marshal(map[string]any{
		"v":         1,
		"action":    "grant",
		"challenge": prep.Challenge,
		"webauthn":  json.RawMessage(assertion),
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec := postAllowances(grantBody); rec.Code != 200 {
		t.Fatalf("grant status %d body %s", rec.Code, rec.Body)
	}

	// 1. Fresh allowance is not stale.
	resp := getAllowances()
	if len(resp.Allowances) != 1 || resp.Allowances[0].Stale || resp.Allowances[0].StaleReason != "" {
		t.Fatalf("expected fresh allowance, got %+v", resp.Allowances)
	}

	// 2. Modifying exec profile marks allowance stale.
	editedProfile := strings.Replace(origProfile, `"timeout_ms": 9000`, `"timeout_ms": 8000`, 1)
	if err := os.WriteFile(profPath, []byte(editedProfile), 0o600); err != nil {
		t.Fatal(err)
	}
	resp = getAllowances()
	if len(resp.Allowances) != 1 || !resp.Allowances[0].Stale || !strings.Contains(resp.Allowances[0].StaleReason, "exec profile changed") {
		t.Fatalf("expected stale exec profile, got %+v", resp.Allowances)
	}

	// 3. Restoring exec profile and modifying preset marks allowance stale.
	if err := os.WriteFile(profPath, []byte(origProfile), 0o600); err != nil {
		t.Fatal(err)
	}
	editedPreset := strings.Replace(origPreset, `"ttl_s": 7200`, `"ttl_s": 3600`, 1)
	if err := os.WriteFile(presetPath, []byte(editedPreset), 0o600); err != nil {
		t.Fatal(err)
	}
	resp = getAllowances()
	if len(resp.Allowances) != 1 || !resp.Allowances[0].Stale || !strings.Contains(resp.Allowances[0].StaleReason, "preset changed") {
		t.Fatalf("expected stale preset, got %+v", resp.Allowances)
	}

	// 4. Removing preset file marks allowance stale as preset missing.
	if err := os.Remove(presetPath); err != nil {
		t.Fatal(err)
	}
	resp = getAllowances()
	if len(resp.Allowances) != 1 || !resp.Allowances[0].Stale || !strings.Contains(resp.Allowances[0].StaleReason, "preset missing") {
		t.Fatalf("expected stale preset missing, got %+v", resp.Allowances)
	}
}
