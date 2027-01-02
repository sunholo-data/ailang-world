package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	onboardingPolicySchema   = "world/onboarding-policy/v1"
	onboardingPolicyMaxBytes = 64 << 10
)

type onboardingPolicy struct {
	Schema      string                     `json:"schema"`
	Store       string                     `json:"store"`
	Service     approval.OnboardingService `json:"service"`
	ProfilesDir string                     `json:"profiles_dir"`
	ProfilesID  approval.OnboardingFileID  `json:"profiles_id"`
	PresetsDir  string                     `json:"presets_dir"`
	PresetsID   approval.OnboardingFileID  `json:"presets_id"`
	Roots       []onboardingRoot           `json:"roots"`
	Go          []onboardingGoPin          `json:"go"`
}

type onboardingServiceSnapshot struct {
	UID                                         int
	Home, Anchor, World, Credentials, Workspace string
	ProfilesDir, PresetsDir                     string
	WritableAreas, ProtectedAreas               []string
	Service                                     approval.OnboardingService
}

type onboardingValidatedPolicy struct {
	onboardingPolicy
	Digest string
	Health daemon.HealthResponse
}

func checkJSONValueNoDupKeys(d *json.Decoder, tok json.Token) error {
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			kt, err := d.Token()
			ks, ok := kt.(string)
			// All onboarding JSON tags use lowercase ASCII, digits and underscores.
			// Reject aliases before encoding/json folds case (including Unicode)
			// and lets distinct keys overwrite the same struct field.
			if err != nil || !ok || strings.Trim(ks, "abcdefghijklmnopqrstuvwxyz0123456789_") != "" || seen[ks] {
				return errors.New("duplicate or invalid key")
			}
			seen[ks] = true
			if vt, err := d.Token(); err != nil || checkJSONValueNoDupKeys(d, vt) != nil {
				return errors.New("invalid object value")
			}
		}
		if end, err := d.Token(); err != nil || end != json.Delim('}') {
			return errors.New("unclosed object")
		}
	case json.Delim('['):
		for d.More() {
			if vt, err := d.Token(); err != nil || checkJSONValueNoDupKeys(d, vt) != nil {
				return errors.New("invalid array element")
			}
		}
		if end, err := d.Token(); err != nil || end != json.Delim(']') {
			return errors.New("unclosed array")
		}
	}
	return nil
}

func strictOnboardingJSON(raw []byte, maxBytes int, dst any) error {
	if len(raw) == 0 || len(raw) > maxBytes || bytes.IndexByte(raw, 0) >= 0 || !utf8.Valid(raw) {
		return errors.New("invalid JSON bounds or UTF-8")
	}
	td := json.NewDecoder(bytes.NewReader(raw))
	if first, err := td.Token(); err != nil || first != json.Delim('{') || checkJSONValueNoDupKeys(td, first) != nil {
		return errors.New("duplicate keys or non-object JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("strict JSON decode failed")
	}
	return nil
}

func onboardingPathsOverlap(a, b string) bool {
	as, aOK := onboardingCleanAbsSegments(a)
	bs, bOK := onboardingCleanAbsSegments(b)
	if !aOK || !bOK {
		return true
	}
	for i := range min(len(as), len(bs)) {
		if !strings.EqualFold(as[i], bs[i]) {
			return false
		}
	}
	return true
}

func readBoundedRegularNoFollow(path string, maxBytes int64) ([]byte, error) {
	df, _, err := openOnboardingDirExact(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer df.Close()
	data, _, err := readOnboardingRegularAt(df, filepath.Base(path), maxBytes)
	return data, err
}

var onboardingServeSingletons = map[string]bool{
	"--db": true, "--credentials-db": true, "--bind": true, "--ailang-bin": true, "--workspace-root": true,
	"--tool-ailang-bin": true, "--exec-sandbox": true, "--exec-profiles-dir": true, "--exec-node": true,
	"--examples-dir": true, "--skills-dir": true, "--connectors-dir": true, "--surface-index": true,
	"--surface-follow": true, "--workspace-package-cache": true, "--exec-max-output-bytes": true,
	"--exec-long-max-ms": true, "--exec-long-max-concurrent": true, "--proof-key-file": true,
}

var onboardingServeRepeatable = map[string]bool{
	"--surface-origin": true, "--proof-required-identity": true, "--run-allow-cap": true,
	"--run-net-allow": true, "--exec-episode-project": true, "--workspace-episode-module-root": true,
}

func (e serviceEnv) installedOnboardingService() (onboardingServiceSnapshot, error) {
	var snap onboardingServiceSnapshot
	login := e.runnerLogin
	if login == nil {
		login = actualRunnerLogin
	}
	uid, home, err := login()
	if err != nil || uid <= 0 || home == "" || home != e.paths.Home || e.label != worldServiceLabel ||
		(e.domain != "gui/"+strconv.Itoa(uid) && e.domain != "user/"+strconv.Itoa(uid)) {
		return snap, errors.New("invalid onboarding operator login or service domain")
	}
	anchor := home
	if e.runnerLogin == nil {
		anchor = ""
	}
	if runnerPath(anchor, home, uid, true, 0) != nil || runnerPath(anchor, e.paths.Record, uid, false, 0600) != nil ||
		runnerPath(anchor, e.paths.Plist, uid, false, 0) != nil || runnerPath(anchor, e.paths.Binary, uid, false, 0) != nil {
		return snap, errors.New("untrusted service paths")
	}
	recBytes, rErr := readBoundedRegularNoFollow(e.paths.Record, 1<<20)
	r, recErr := readServiceRecord(e.paths)
	plistBytes, pErr := readBoundedRegularNoFollow(e.paths.Plist, 1<<20)
	if rErr != nil || recErr != nil || r.Uninstalled || pErr != nil || serviceHash(plistBytes) != r.PlistSHA256 || string(plistBytes) != r.PlistText {
		return snap, errors.New("service record or plist invalid")
	}
	binDir, _, err := openOnboardingDirExact(filepath.Dir(e.paths.Binary))
	if err != nil {
		return snap, err
	}
	binPin, binErr := hashOnboardingExeAt(binDir, filepath.Base(e.paths.Binary), onboardingExeReadCap)
	_ = binDir.Close()
	args, aErr := parseServicePlistArgs(plistBytes)
	if binErr != nil || binPin.SHA256 != r.BinarySHA256 || aErr != nil || len(args) < 2 || args[0] != e.paths.Binary || args[1] != "serve" {
		return snap, errors.New("installed binary or ProgramArguments mismatch")
	}
	flags := map[string]string{}
	for i := 2; i < len(args); i += 2 {
		k := args[i]
		if i+1 >= len(args) || (!onboardingServeSingletons[k] && !onboardingServeRepeatable[k]) {
			return snap, fmt.Errorf("unsupported serve flag %q", k)
		}
		if onboardingServeSingletons[k] {
			if _, dup := flags[k]; dup {
				return snap, fmt.Errorf("duplicate serve flag %q", k)
			}
			flags[k] = args[i+1]
		}
	}
	credsArg := flags["--credentials-db"]
	if credsArg == "" && flags["--db"] != "" {
		credsArg = filepath.Join(filepath.Dir(flags["--db"]), "credentials.db")
	}
	worldCanon, wErr := store.CanonicalPath(r.Store)
	credsCanon, cErr := store.CanonicalPath(r.Credentials)
	if flags["--db"] != r.Store || credsArg != r.Credentials || flags["--bind"] != r.Address || flags["--workspace-root"] != r.Workspace ||
		wErr != nil || cErr != nil || worldCanon == credsCanon {
		return snap, errors.New("service store or bind flags mismatch")
	}
	profilesDir := flags["--exec-profiles-dir"]
	if profilesDir == "" && flags["--exec-sandbox"] != "" && flags["--exec-sandbox"] != broker.ExecSandboxOuterContainer {
		defProf := filepath.Join(home, ".ailang-world-exec", "profiles")
		if st, err := os.Lstat(defProf); err == nil && st.IsDir() {
			profilesDir = defProf
		}
	}
	if profilesDir == "" {
		return snap, errors.New("no exec profiles directory configured")
	}
	stateDir, rp := filepath.Dir(worldCanon), e.runnerPaths()
	return onboardingServiceSnapshot{
		UID: uid, Home: home, Anchor: anchor, World: worldCanon, Credentials: credsCanon,
		Workspace: r.Workspace, ProfilesDir: profilesDir, PresetsDir: filepath.Join(home, ".ailang-world", "presets"),
		WritableAreas: []string{r.Workspace, stateDir, filepath.Dir(credsCanon), filepath.Join(stateDir, "worktrees"),
			filepath.Join(stateDir, "exec-cache"), filepath.Join(stateDir, "exec-runs"), filepath.Join(stateDir, "launch")},
		ProtectedAreas: []string{filepath.Dir(e.paths.Binary), filepath.Dir(e.paths.Plist), filepath.Dir(e.paths.Log), filepath.Dir(rp.Log)},
		Service:        approval.OnboardingService{Domain: e.domain, Label: e.label, Record: serviceHash(recBytes), Plist: r.PlistSHA256, Build: r.BinarySHA256, Address: r.Address},
	}, nil
}

func (e serviceEnv) checkOnboardingHealth(snap onboardingServiceSnapshot) (daemon.HealthResponse, error) {
	var h daemon.HealthResponse
	var tr http.RoundTripper
	var timeout time.Duration
	if e.client != nil {
		tr, timeout = e.client.Transport, e.client.Timeout
	}
	cl := &http.Client{Transport: tr, Timeout: max(timeout, time.Second), CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect refused") }}
	res, err := cl.Get("http://" + snap.Service.Address + "/v1/health")
	if err != nil {
		return h, err
	}
	defer res.Body.Close()
	body, rErr := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	dec := json.NewDecoder(bytes.NewReader(body))
	if res.StatusCode != 200 || rErr != nil || len(body) == 0 || len(body) > 1<<20 || dec.Decode(&h) != nil || dec.Decode(new(any)) != io.EOF || h.Status != "ok" {
		return h, errors.New("unhealthy or malformed health response")
	}
	wPath, wErr := store.CanonicalPath(h.DBPath)
	cPath, cErr := store.CanonicalPath(h.CredentialsDB)
	if wErr != nil || cErr != nil || wPath != snap.World || cPath != snap.Credentials || h.Build.ExecutableSHA256 != snap.Service.Build {
		return h, errors.New("live daemon health differs from installed service")
	}
	return h, nil
}

func (e serviceEnv) validateOnboardingPolicy(raw []byte, liveHealth bool) (onboardingValidatedPolicy, error) {
	return e.validateOnboardingPolicyWith(raw, liveHealth, openOnboardingDirExact)
}

func (e serviceEnv) validateOnboardingPolicyWith(raw []byte, liveHealth bool, openDir func(string) (*os.File, approval.OnboardingFileID, error)) (onboardingValidatedPolicy, error) {
	var out onboardingValidatedPolicy
	var p onboardingPolicy
	if strictOnboardingJSON(raw, onboardingPolicyMaxBytes, &p) != nil || p.Schema != onboardingPolicySchema ||
		len(p.Roots) < 1 || len(p.Roots) > 32 || len(p.Go) < 1 || len(p.Go) > 8 {
		return out, errors.New("invalid onboarding policy")
	}
	snap, err := e.installedOnboardingService()
	if err != nil {
		return out, err
	}
	var health daemon.HealthResponse
	if liveHealth {
		if health, err = e.checkOnboardingHealth(snap); err != nil {
			return out, err
		}
	}
	if p.Service != snap.Service || p.Store != snap.Credentials || p.ProfilesDir != snap.ProfilesDir || p.PresetsDir != snap.PresetsDir ||
		onboardingPathsOverlap(p.ProfilesDir, p.PresetsDir) || p.ProfilesID.Ino == 0 || p.PresetsID.Ino == 0 || p.ProfilesID == p.PresetsID {
		return out, errors.New("policy service, store or destination mismatch")
	}
	checkDir := func(dir string, want approval.OnboardingFileID) error {
		if err := runnerPath(snap.Anchor, dir, snap.UID, true, 0); err != nil {
			return err
		}
		f, got, err := openDir(dir)
		if err != nil {
			return err
		}
		_ = f.Close()
		if got != want {
			return fmt.Errorf("directory identity drifted for %s", dir)
		}
		return nil
	}
	for _, d := range []struct {
		p  string
		id approval.OnboardingFileID
	}{{p.ProfilesDir, p.ProfilesID}, {p.PresetsDir, p.PresetsID}} {
		if err := checkDir(d.p, d.id); err != nil {
			return out, err
		}
		for _, bad := range append(append([]string(nil), snap.WritableAreas...), snap.ProtectedAreas...) {
			if onboardingPathsOverlap(d.p, bad) {
				return out, fmt.Errorf("destination %s overlaps %s", d.p, bad)
			}
		}
	}
	seenNames, seenIDs := map[string]bool{}, map[approval.OnboardingFileID]bool{p.ProfilesID: true, p.PresetsID: true}
	rootForbidden := append(append([]string{p.ProfilesDir, p.PresetsDir, filepath.Dir(e.paths.Record)}, snap.WritableAreas...), snap.ProtectedAreas...)
	for i, root := range p.Roots {
		if !broker.ExecProjectOk(root.Name) || seenNames[root.Name] || root.ID.Ino == 0 || seenIDs[root.ID] || checkDir(root.Path, root.ID) != nil {
			return out, fmt.Errorf("invalid root %q", root.Name)
		}
		seenNames[root.Name], seenIDs[root.ID] = true, true
		for j := range i {
			if onboardingPathsOverlap(root.Path, p.Roots[j].Path) {
				return out, errors.New("overlapping roots")
			}
		}
		for _, bad := range rootForbidden {
			if onboardingPathsOverlap(root.Path, bad) {
				return out, fmt.Errorf("root %s overlaps %s", root.Path, bad)
			}
		}
	}
	seenGoVer, seenGoDig := map[string]bool{}, map[string]bool{}
	for _, g := range p.Go {
		if seenGoVer[g.Version] || seenGoDig[g.Digest] || checkDir(g.Goroot, g.GorootID) != nil || checkDir(g.ModCache, g.ModCacheID) != nil {
			return out, errors.New("invalid or duplicate Go toolchain")
		}
		seenGoVer[g.Version], seenGoDig[g.Digest] = true, true
		for _, bad := range append([]string{p.ProfilesDir, p.PresetsDir}, snap.WritableAreas...) {
			if onboardingPathsOverlap(g.Goroot, bad) || onboardingPathsOverlap(g.ModCache, bad) {
				return out, errors.New("toolchain overlaps forbidden area")
			}
		}
		if _, err := verifyOnboardingGoPin(g); err != nil {
			return out, err
		}
	}
	return onboardingValidatedPolicy{onboardingPolicy: p, Digest: serviceHash(raw), Health: health}, nil
}
