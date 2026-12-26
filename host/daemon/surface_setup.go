package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/store"
)

// SurfaceSetupStatusSchema names GET /surface/setup-status.json, the values behind the Setup
// checklist at /surface#setup.
const SurfaceSetupStatusSchema = "world/surface-setup-status/v1"

// Runner states of surfaceSetupRunner.Status.
const (
	setupRunnerReady        = "ready"         // start and finish both answer
	setupRunnerStartOnly    = "start-only"    // finish does not answer
	setupRunnerFinishOnly   = "finish-only"   // start does not answer
	setupRunnerUnavailable  = "unavailable"   // installed or seen before, not answering now
	setupRunnerNotInstalled = "not-installed" // no record and no heartbeat
	setupRunnerUnknown      = "unknown"       // the credentials store could not be read
)

type surfaceSetupStatus struct {
	Schema  string              `json:"schema"`
	Daemon  surfaceSetupDaemon  `json:"daemon"`
	Origin  surfaceSetupOrigin  `json:"origin"`
	Store   surfaceSetupStore   `json:"store"`
	Passkey surfaceSetupPasskey `json:"passkey"`
	Runner  surfaceSetupRunner  `json:"runner"`
	Repos   surfaceSetupRepos   `json:"repos"`
	Apps    surfaceSetupApps    `json:"apps"`
	// Unavailable names the sections whose source could not be read; their values are zero.
	Unavailable []string `json:"unavailable"`
}

type surfaceSetupDaemon struct {
	Version string `json:"version"`
	Build   string `json:"build"`
}

type surfaceSetupOrigin struct {
	Host               string `json:"host"`
	Origin             string `json:"origin"`
	PasskeyOriginReady bool   `json:"passkeyOriginReady"`
}

type surfaceSetupStore struct {
	HasHead            bool   `json:"hasHead"`
	HasTransitions     bool   `json:"hasTransitions"`
	InterpreterVersion string `json:"interpreterVersion"`
	ToolVersion        string `json:"toolVersion"`
}

type surfaceSetupApprover struct {
	Name   string `json:"name"`
	Format string `json:"format"`
	Origin string `json:"origin"`
	Active bool   `json:"active"`
}

type surfaceSetupPasskey struct {
	EnrolledCount       int                    `json:"enrolledCount"`
	MatchingOriginCount int                    `json:"matchingOriginCount"`
	Approvers           []surfaceSetupApprover `json:"approvers"`
}

type surfaceSetupRunner struct {
	Installed   bool   `json:"installed"`
	StartReady  bool   `json:"startReady"`
	FinishReady bool   `json:"finishReady"`
	Status      string `json:"status"`
}

type surfaceSetupRepos struct {
	ProfileCount         int `json:"profileCount"`
	PresetCount          int `json:"presetCount"`
	ActiveAllowanceCount int `json:"activeAllowanceCount"`
	StaleAllowanceCount  int `json:"staleAllowanceCount"`
}

type surfaceSetupApps struct {
	InstalledCount int      `json:"installedCount"`
	InstalledNames []string `json:"installedNames"`
}

// handleSurfaceSetupStatus serves GET /surface/setup-status.json behind approvalRoute. It only
// reads the stores, the configured directories and the runner's own record: it starts no
// process (never launchctl) and shows no machine path. A section that cannot be read is named
// in unavailable, so one bad source does not hide the rest of the checklist.
func (d *Daemon) handleSurfaceSetupStatus(w http.ResponseWriter, r *http.Request, origins []string) {
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	out := surfaceSetupStatus{
		Schema:      SurfaceSetupStatusSchema,
		Daemon:      surfaceSetupDaemon{Version: Version, Build: CurrentBuild().VCSRevision},
		Origin:      setupOrigin(r.Host, origins),
		Passkey:     surfaceSetupPasskey{Approvers: []surfaceSetupApprover{}},
		Runner:      surfaceSetupRunner{Status: setupRunnerUnknown},
		Apps:        surfaceSetupApps{InstalledNames: []string{}},
		Unavailable: []string{},
	}
	failed := func(section string, err error) {
		d.writeInternalErrorLog(r, err)
		out.Unavailable = append(out.Unavailable, section)
	}

	var err error
	if out.Store, err = d.readSetupStore(ctx); err != nil {
		failed("store", err)
	}
	profiles, presets := d.readSurfaceProfiles(), d.readSurfacePresets()
	active := map[string]surfaceProfileEntry{}
	for _, p := range profiles {
		if p.State == "active" {
			active[p.Project] = p
			if p.Error == "" {
				out.Repos.ProfileCount++
			}
		}
	}
	for _, p := range presets {
		if p.Error == "" {
			out.Repos.PresetCount++
		}
	}
	if ro, err := store.OpenCredentialsReadOnly(d.credentialsPath); err != nil {
		failed("credentials", err)
	} else {
		defer func() { _ = ro.Close() }()
		if err := readSetupPasskeys(ctx, ro, out.Origin.Origin, &out.Passkey); err != nil {
			failed("passkey", err)
		}
		if err := d.readSetupAllowances(ctx, ro, active, &out.Repos); err != nil {
			failed("allowances", err)
		}
		if out.Runner, err = d.readSetupRunner(ctx, ro); err != nil {
			failed("runner", err)
		}
	}
	apps, err := d.readSurfaceApps(ctx)
	if err != nil {
		failed("apps", err)
	}
	for _, a := range apps {
		out.Apps.InstalledNames = append(out.Apps.InstalledNames, a.Name)
	}
	out.Apps.InstalledCount = len(apps)
	writeApprovalJSON(w, http.StatusOK, out)
}

// setupOrigin is the origin this page was opened on. host passed approvalRoute's Host check, so
// it is the host of one of origins. A passkey needs a domain name, which an IP address is not.
func setupOrigin(host string, origins []string) surfaceSetupOrigin {
	out := surfaceSetupOrigin{Host: host, Origin: "http://" + host}
	for _, o := range origins {
		if u, err := url.Parse(o); err == nil && u.Host == host {
			out.Origin = o
			break
		}
	}
	if u, err := url.Parse(out.Origin); err == nil {
		out.PasskeyOriginReady = u.Hostname() != "" && net.ParseIP(u.Hostname()) == nil
	}
	return out
}

func (d *Daemon) readSetupStore(ctx context.Context) (surfaceSetupStore, error) {
	out := surfaceSetupStore{InterpreterVersion: d.interpreterVersion}
	var errs []error
	if d.reads != nil {
		_, ok, err := d.reads.SelectedHead(ctx)
		out.HasHead = ok && err == nil
		errs = append(errs, err)
	}
	if d.store != nil {
		_, ok, err := d.store.GetRegistryHead(ctx, store.TransitionRegistryV1)
		out.HasTransitions = ok && err == nil
		errs = append(errs, err)
	}
	if ws := d.workspace; ws != nil && ws.bin != "" {
		m, err := archive.New(d.cfg.DBPath).ReadManifest(ws.binRef)
		out.ToolVersion = m.Version
		errs = append(errs, err)
	}
	return out, errors.Join(errs...)
}

// readSetupPasskeys lists every approver, revoked ones included, and counts the active passkeys.
func readSetupPasskeys(ctx context.Context, ro *store.Credentials, origin string, out *surfaceSetupPasskey) error {
	approvers, err := ro.ListApprovers(ctx)
	if err != nil {
		if isOlderStore(err) {
			return nil
		}
		return err
	}
	for _, a := range approvers {
		row := surfaceSetupApprover{Name: a.Name, Format: a.Format, Active: a.RevokedAt == 0}
		if a.Format == "webauthn" {
			p, ok, err := ro.Passkey(ctx, a.Name)
			if err != nil && !isOlderStore(err) {
				return err
			}
			if ok {
				row.Origin = p.Origin
			}
			if row.Active {
				out.EnrolledCount++
				if row.Origin == origin {
					out.MatchingOriginCount++
				}
			}
		}
		out.Approvers = append(out.Approvers, row)
	}
	return nil
}

func (d *Daemon) readSetupAllowances(ctx context.Context, ro *store.Credentials, active map[string]surfaceProfileEntry, out *surfaceSetupRepos) error {
	rows, err := ro.ListAllowances(ctx, false)
	if err != nil {
		if isOlderStore(err) {
			return nil
		}
		return err
	}
	presetsOK, profilesOK := surfaceDirExists(d.presetsDir), surfaceDirExists(d.execProfilesDir)
	now := d.approveNow()
	for _, row := range rows {
		if now >= row.ExpiresAt {
			continue
		}
		if stale, _ := d.checkSurfaceAllowanceStale(row, active, presetsOK, profilesOK); stale {
			out.StaleAllowanceCount++
		} else {
			out.ActiveAllowanceCount++
		}
	}
	return nil
}

// readSetupRunner reports the operator runner from its heartbeat row, which it renews every few
// seconds, and from the record `service runner install` leaves beside the World store.
func (d *Daemon) readSetupRunner(ctx context.Context, ro *store.Credentials) (surfaceSetupRunner, error) {
	out := surfaceSetupRunner{Installed: d.runnerRecordInstalled()}
	h, err := ro.OperatorHeartbeat(ctx)
	switch {
	case err == nil:
		build, now := CurrentBuild().ExecutableSHA256, d.approveNow()
		out.StartReady = build != "" && h.Available(build, "start", now)
		out.FinishReady = build != "" && h.Available(build, "finish", now)
		// A runner that answers is running, whoever installed it.
		out.Installed = out.Installed || out.StartReady || out.FinishReady
	case errors.Is(err, store.ErrOperatorRunner), isOlderStore(err):
		err = nil
	default:
		out.Status = setupRunnerUnknown
		return out, err
	}
	switch {
	case out.StartReady && out.FinishReady:
		out.Status = setupRunnerReady
	case out.StartReady:
		out.Status = setupRunnerStartOnly
	case out.FinishReady:
		out.Status = setupRunnerFinishOnly
	case out.Installed:
		out.Status = setupRunnerUnavailable
	default:
		out.Status = setupRunnerNotInstalled
	}
	return out, err
}

// maxRunnerRecordBytes bounds the runner record read; the record holds one plist's text.
const maxRunnerRecordBytes = 1 << 20

func (d *Daemon) runnerRecordInstalled() bool {
	var dirs []string
	if d.presetsDir != "" {
		// Production writes operator-runner.json beside ~/.ailang-world/presets.
		dirs = append(dirs, filepath.Dir(d.presetsDir))
	}
	if d.cfg.DBPath != "" {
		dirs = append(dirs, filepath.Dir(d.cfg.DBPath))
	}
	for _, dir := range dirs {
		path := filepath.Join(dir, "operator-runner.json")
		fi, err := os.Stat(path)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxRunnerRecordBytes {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var rec struct {
			Uninstalled bool `json:"uninstalled"`
		}
		if json.Unmarshal(raw, &rec) == nil {
			return !rec.Uninstalled
		}
	}
	return false
}
