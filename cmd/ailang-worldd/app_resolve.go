package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"reflect"
	"time"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/appregistry"
	"github.com/sunholo-data/ailang-world/host/egressproxy"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

func publishedApp(ctx context.Context, db, name string) (appregistry.Pin, appmanifest.Manifest, error) {
	var pin appregistry.Pin
	var m appmanifest.Manifest
	ro, err := store.OpenReadOnly(db)
	if err != nil {
		return pin, m, err
	}
	defer ro.Close()
	snapshot, err := appregistry.Read(ctx, ro)
	if err != nil {
		return pin, m, err
	}
	entry, ok := snapshot.Revision.Lookup(name)
	if !ok {
		return pin, m, fmt.Errorf("app %q is not published", name)
	}
	ref, err := hashref.Parse(entry.Manifest)
	if err != nil {
		return pin, m, err
	}
	m, _, err = appregistry.ReadManifest(ctx, ro, ref)
	if err != nil {
		return pin, m, err
	}
	if m.Name != entry.Name {
		return pin, m, errors.New("published name differs from the manifest")
	}
	return appregistry.Pin{Name: name, Version: entry.Version, Manifest: entry.Manifest}, m, nil
}

func appPreset(base launchPreset, name string, pin appregistry.Pin, m appmanifest.Manifest) (launchPreset, error) {
	t := m.Preset
	if t.ExecProfile != "" && base.Profile != t.ExecProfile {
		return launchPreset{}, fmt.Errorf("app requires exec profile %q", t.ExecProfile)
	}
	p := launchPreset{Schema: "world/preset/v1", Name: name, Repo: base.Repo, Remote: base.Remote, Base: base.Base,
		Profile: base.Profile, Daemon: base.Daemon, Committer: base.Committer, App: &pin,
		Agent: t.Agent, TTLS: t.TTLS, Launch: &presetLaunch{Mode: t.Launch.Mode, DeadlineS: float64(t.Launch.DeadlineS)}}
	for _, g := range t.Grants {
		p.Grants = append(p.Grants, presetGrant{Effect: g.Effect, Scope: g.Scope, Budget: g.Budget})
	}
	p.Secrets = egressproxy.SecretBindingsFromManifest(m)
	for _, c := range t.Checks {
		b, err := json.Marshal(c)
		if err != nil {
			return launchPreset{}, err
		}
		p.Checks = append(p.Checks, b)
	}
	return p, nil
}

// Re-resolve the publication each time the runner reads the reviewed preset.
// Compare decoded check definitions so formatting the JSON remains harmless.
func checkAppPreset(ctx context.Context, p launchPreset, db string) error {
	ref, err := hashref.Parse(p.App.Manifest)
	if err != nil {
		return err
	}
	ro, err := store.OpenReadOnly(db)
	if err != nil {
		return err
	}
	defer ro.Close()
	m, _, err := appregistry.ReadManifest(ctx, ro, ref)
	if err != nil {
		return err
	}
	if m.Name != p.App.Name || p.App.Version < 1 {
		return errors.New("invalid app publication pin")
	}
	expected, err := appPreset(p, p.Name, *p.App, m)
	if err != nil {
		return err
	}
	actualChecks, err := validateGraderChecks(p.Checks, p.Name)
	if err != nil {
		return err
	}
	wantedChecks, err := validateGraderChecks(expected.Checks, p.Name)
	if err != nil {
		return err
	}
	if p.Agent != expected.Agent || p.Model != "" || p.TTLS != expected.TTLS || !reflect.DeepEqual(p.Launch, expected.Launch) ||
		!reflect.DeepEqual(p.Grants, expected.Grants) || !reflect.DeepEqual(p.Secrets, expected.Secrets) || !reflect.DeepEqual(actualChecks, wantedChecks) {
		return errors.New("launch settings differ from the pinned app template; resolve the preset again")
	}
	return nil
}

func resolveAppCommand(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("app resolve", flag.ContinueOnError)
	fs.SetOutput(errOut)
	repo := fs.String("repo-preset", "", "existing local repository preset")
	name := fs.String("name", "", "name of the resulting launch preset")
	dir := fs.String("presets-dir", defaultPresetsDir(), "local presets")
	profiles := fs.String("exec-profiles-dir", defaultExecProfilesDir(), "local exec profiles")
	pos, err := verbs.ParseInterleaved(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	if err != nil || len(pos) != 1 || *repo == "" || !appmanifest.NameOk(*name) || !appmanifest.NameOk(pos[0]) {
		fmt.Fprintln(errOut, "usage: app resolve APP --repo-preset NAME --name NEW")
		return exitUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	base, err := loadLaunchPreset(ctx, *repo, *dir, *profiles, defaultWorldPaths().workspaceRoot)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return exitFatal
	}
	pin, m, err := publishedApp(ctx, base.Daemon.DB, pos[0])
	if err != nil {
		fmt.Fprintln(errOut, err)
		return exitFatal
	}
	p, err := appPreset(base.Preset, *name, pin, m)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return exitFatal
	}
	checks, err := validateGraderChecks(p.Checks, p.Name)
	if err == nil && len(checks) > 0 {
		profile, _, loadErr := loadMintProfile(*profiles, p.Profile)
		if loadErr != nil {
			err = loadErr
		} else {
			err = pinPresetChecks(checks, profile, presetGrantsExecLong(p.Grants))
		}
	}
	if err != nil {
		fmt.Fprintf(errOut, "app checks do not fit the repository profile: %v\n", err)
		return exitFatal
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		fmt.Fprintln(errOut, err)
		return exitFatal
	}
	return exitOK
}
