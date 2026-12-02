package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/appregistry"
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
