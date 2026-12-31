package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/appregistry"
	"github.com/sunholo-data/ailang-world/host/egressproxy"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestPublishedAppLaunchPreset(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	raw, err := os.ReadFile("../../docs/examples/apps/docparse-layout-trial.json")
	if err != nil {
		t.Fatal(err)
	}
	obj, m, err := appregistry.ManifestObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "world.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, _, err := publishedApp(ctx, path, m.Name); err == nil {
		t.Fatal("unpublished manifest resolved")
	}
	rev, err := appregistry.BuildPublish(nil, hashref.HashRef{}, m.Name, obj.Hash, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = appregistry.Publish(ctx, s, hashref.HashRef{}, rev, &obj); err != nil {
		t.Fatal(err)
	}
	pin, manifest, err := publishedApp(ctx, path, m.Name)
	if err != nil {
		t.Fatal(err)
	}
	base := launchPreset{Repo: "/operator/repo", Remote: "origin", Base: "main", Profile: "docparse", Agent: "claude", Checks: []json.RawMessage{json.RawMessage(`{"unsandboxed":true}`)}}
	p, err := appPreset(base, "trial", pin, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if p.Repo != base.Repo || p.Base != "main" || p.Agent != "codex" || p.App.Manifest != obj.Hash.String() || p.App.Version != 1 {
		t.Fatalf("resolved preset %+v", p)
	}
	if err := checkAppPreset(ctx, p, path); err != nil {
		t.Fatal(err)
	}
	p.Grants[0].Budget++
	if err := checkAppPreset(ctx, p, path); err == nil {
		t.Fatal("widened app preset accepted")
	}
	p.Grants[0].Budget--
	p.Checks = nil
	if err := checkAppPreset(ctx, p, path); err == nil {
		t.Fatal("missing sandbox check accepted")
	}
	base.Profile = "other"
	if _, err := appPreset(base, "trial", pin, manifest); err == nil {
		t.Fatal("different exec profile accepted")
	}
}

func TestAppResolveAcrossAgents(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	raw, err := os.ReadFile("../../docs/examples/apps/docparse-layout-trial.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, agent := range []string{"codex", "claude", "agy"} {
		t.Run(agent, func(t *testing.T) {
			doc["name"] = "docparse-" + agent + "-trial"
			preset := doc["preset"].(map[string]any)
			preset["agent"] = agent
			b, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			obj, m, err := appregistry.ManifestObject(b)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "world.db")
			s, err := store.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			rev, err := appregistry.BuildPublish(nil, hashref.HashRef{}, m.Name, obj.Hash, nil, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if _, err = appregistry.Publish(ctx, s, hashref.HashRef{}, rev, &obj); err != nil {
				t.Fatal(err)
			}
			pin, manifest, err := publishedApp(ctx, path, m.Name)
			if err != nil {
				t.Fatal(err)
			}
			base := launchPreset{Repo: "/operator/repo", Remote: "origin", Base: "main", Profile: "docparse", Agent: "codex"}
			p, err := appPreset(base, "trial-"+agent, pin, manifest)
			if err != nil {
				t.Fatal(err)
			}
			if p.Agent != agent || p.App == nil || *p.App != pin {
				t.Fatalf("resolved preset = %+v, want agent=%s pin=%+v", p, agent, pin)
			}
			if err := checkAppPreset(ctx, p, path); err != nil {
				t.Fatalf("checkAppPreset(%s): %v", agent, err)
			}
			tampered := p
			tampered.Model = "extra-model"
			if err := checkAppPreset(ctx, tampered, path); err == nil {
				t.Fatal("model override accepted")
			}
			tampered = p
			tampered.Agent = "other"
			if err := checkAppPreset(ctx, tampered, path); err == nil {
				t.Fatal("agent override accepted")
			}
		})
	}
}

func TestAppPresetSecretBindingsPropagationTamperAndMintValidation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	appJSON := []byte(`{
  "schema": "world/app/v1",
  "name": "secret-reader-app",
  "title": "Secret Reader",
  "summary": "App declaring a blind egress secret binding.",
  "preset": {
    "agent": "codex",
    "launch": {"mode": "headless", "deadline_s": 600},
    "ttl_s": 3600,
    "grants": [{"effect": "Workspace.Read", "scope": "worktree", "budget": 500}],
    "secrets": [{
      "handle": "github-ro",
      "hosts": ["api.github.com"],
      "methods": ["GET"],
      "paths": ["/repos/sunholo-data/"],
      "header_name": "Authorization",
      "header_template": "Bearer {{secret}}",
      "budget": 5
    }]
  }
}`)
	obj, m, err := appregistry.ManifestObject(appJSON)
	if err != nil {
		t.Fatalf("ManifestObject: %v", err)
	}
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	secretDir := filepath.Join(base, "secrets")
	binDir := filepath.Join(base, "bin")
	for _, d := range []string{repoDir, secretDir, binDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	dbPath := filepath.Join(base, "world.db")
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rev, err := appregistry.BuildPublish(nil, hashref.HashRef{}, m.Name, obj.Hash, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := appregistry.Publish(ctx, s, hashref.HashRef{}, rev, &obj); err != nil {
		t.Fatal(err)
	}
	pin, manifest, err := publishedApp(ctx, dbPath, m.Name)
	if err != nil {
		t.Fatal(err)
	}
	basePreset := launchPreset{Repo: repoDir, Remote: "origin", Base: "dev", Agent: "codex"}
	p, err := appPreset(basePreset, "secret-trial", pin, manifest)
	if err != nil {
		t.Fatalf("appPreset: %v", err)
	}
	if len(p.Secrets) != 1 || p.Secrets[0].Handle != "github-ro" || p.Secrets[0].Budget != 5 {
		t.Fatalf("propagated secrets = %+v", p.Secrets)
	}
	if err := checkAppPreset(ctx, p, dbPath); err != nil {
		t.Fatalf("checkAppPreset valid: %v", err)
	}
	// Tampering with secret hosts or budget must be refused by checkAppPreset.
	tampered := p
	tampered.Secrets = []egressproxy.SecretBindingSpec{p.Secrets[0]}
	tampered.Secrets[0].Hosts = []string{"evil.example"}
	if err := checkAppPreset(ctx, tampered, dbPath); err == nil {
		t.Fatal("tampered secret host accepted by checkAppPreset")
	}
	tampered.Secrets[0].Hosts = []string{"api.github.com"}
	tampered.Secrets[0].Budget = 999
	if err := checkAppPreset(ctx, tampered, dbPath); err == nil {
		t.Fatal("widened secret budget accepted by checkAppPreset")
	}

	// Startup / mint secret registry validation via resolvePresetSecrets.
	saFile := filepath.Join(secretDir, "op-sa.token")
	if err := os.WriteFile(saFile, []byte("ops_sa_token_test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	opBin := filepath.Join(binDir, "op")
	if err := os.WriteFile(opBin, []byte("#!/bin/sh\necho tok\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	regPath := filepath.Join(secretDir, "egress-bindings.json")
	regData, _ := json.Marshal(egressproxy.SecretRegistry{
		Schema: egressproxy.SecretRegistrySchema,
		Bindings: map[string]egressproxy.ProviderSpec{
			"github-ro": {
				Kind:                    egressproxy.ProviderKindOp,
				Ref:                     "op://WorldVault/GitHubRO/token",
				ServiceAccountTokenFile: saFile,
				OpBinary:                opBin,
			},
		},
	})
	if err := os.WriteFile(regPath, regData, 0o600); err != nil {
		t.Fatal(err)
	}

	resolved := &resolvedPreset{Name: p.Name, Preset: p}
	grants, err := resolvePresetSecrets(resolved, regPath)
	if err != nil || len(grants) != 1 || grants[0].Handle != "github-ro" {
		t.Fatalf("resolvePresetSecrets valid: grants=%+v err=%v", grants, err)
	}

	// Unbound handle must fail closed.
	unbound := &resolvedPreset{Name: p.Name, Preset: p}
	unbound.Preset.Secrets = []egressproxy.SecretBindingSpec{p.Secrets[0]}
	unbound.Preset.Secrets[0].Handle = "missing-handle"
	if _, err := resolvePresetSecrets(unbound, regPath); err == nil {
		t.Fatal("resolvePresetSecrets accepted unbound handle")
	}

	// Missing registry file must fail closed.
	if _, err := resolvePresetSecrets(resolved, filepath.Join(secretDir, "absent.json")); err == nil {
		t.Fatal("resolvePresetSecrets accepted absent registry")
	}
}
