package daemon

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/appregistry"
	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

type appLaunchKey struct {
	pin   appregistry.Pin
	agent string
}

func appLaunchAgentOk(agent string) bool {
	return agent == "codex" || agent == "claude" || agent == "agy" || agent == "oma" || agent == "motoko"
}

// Only expose the preset name and generation. The existing operator review
// owns the task, executable, effective grants, passkey and durable retry.
func (d *Daemon) addAppLaunchTargets(ctx context.Context, rows []surfaceAppEntry) {
	targets := map[appLaunchKey][]string{}
	var generation int64
	if d.credentialsPath != "" && d.approveNow != nil {
		if ro, err := store.OpenCredentialsReadOnly(d.credentialsPath); err == nil {
			defer ro.Close()
			h, err := ro.OperatorHeartbeat(ctx)
			build := CurrentBuild().ExecutableSHA256
			served, pathErr := store.CanonicalPath(d.credentialsPath)
			if err == nil && pathErr == nil && build != "" && h.Available(build, "start", d.approveNow()) {
				generation = h.CatalogueGeneration
				targets = appLaunchTargets(h, served)
			}
		}
	}
	for i := range rows {
		a := &rows[i]
		if !a.Launchable {
			continue
		}
		if !appLaunchAgentOk(a.Agent) || a.Mode != "headless" {
			a.LaunchReason = "Browser launch requires a headless codex, claude, agy, oma, or motoko app."
			continue
		}
		if generation <= 0 {
			a.LaunchReason = "The operator runner is unavailable. Run ailang-worldd service runner status (or service runner init && service runner install)."
			continue
		}
		key := appLaunchKey{
			pin:   appregistry.Pin{Name: a.Name, Version: a.Version, Manifest: a.Manifest},
			agent: a.Agent,
		}
		presets := targets[key]
		if len(presets) == 0 {
			a.LaunchReason = "The runner has no reviewed repository preset for this app version."
			continue
		}
		a.LaunchPresets = presets
		a.LaunchGeneration = generation
	}
}

func appLaunchTargets(h store.OperatorHeartbeat, served string) map[appLaunchKey][]string {
	targets := map[appLaunchKey][]string{}
	var entries map[string]json.RawMessage
	if len(h.Catalogue) > 16*approval.MaxOperatorActionBytes || json.Unmarshal(h.Catalogue, &entries) != nil {
		return targets
	}
	for name, raw := range entries {
		if !appmanifest.NameOk(name) {
			continue
		}
		var entry store.OperatorStartReview
		if json.Unmarshal(raw, &entry) != nil || entry.Store != served || entry.Start.Preset.Name != name || !appLaunchAgentOk(entry.Start.Agent) {
			continue
		}
		var p struct {
			App *appregistry.Pin `json:"app"`
		}
		if json.Unmarshal([]byte(entry.Start.Preset.Bytes), &p) == nil && p.App != nil {
			key := appLaunchKey{pin: *p.App, agent: entry.Start.Agent}
			targets[key] = append(targets[key], name)
		}
	}
	for _, names := range targets {
		sort.Strings(names)
	}
	return targets
}
