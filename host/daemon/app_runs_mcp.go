package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/projection"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	// AppRunListSchema is the response schema for MCP tool app-run-list.
	AppRunListSchema = "world/app-run-list/v1"
	// AppRunReadSchema is the response schema for MCP tool app-run-read.
	AppRunReadSchema = "world/app-run-read/v1"

	appRunMCPRequestV1 = "world/app-run-mcp-request/v1"
	appRunMCPResultV1  = "world/app-run-mcp-result/v1"

	defaultAppRunReadMaxChars = 32768
	maxAppRunReadBytes        = 25 << 20 // 25 MiB
	maxAppRunJSONBytes        = 2 << 20  // 2 MiB
)

type daemonAppRunProvider struct {
	d *Daemon
}

func (d *Daemon) appRunProvider() projection.AppRunProvider {
	return &daemonAppRunProvider{d: d}
}

func isStrictAppRunScope(scope string) bool {
	if !AppRunScopeValid(scope) {
		return false
	}
	if scope == appRunScopeWildcard {
		return true
	}
	app := strings.TrimPrefix(scope, appRunScopePrefix)
	return appRunNameRe.MatchString(app)
}

func (p *daemonAppRunProvider) CanReadAppRuns(binding *authority.SessionBinding) bool {
	if p == nil || p.d == nil || binding == nil || p.d.appRunsRoot() == "" {
		return false
	}
	snap := broker.NewCapabilitySnapshot(binding.Caps, time.Now().Unix())
	for _, g := range binding.Caps {
		if g.Effect != broker.EffectWorkspaceRead || !isStrictAppRunScope(g.Scope) {
			continue
		}
		if broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: g.Scope, Cost: 0}).Allowed {
			return true
		}
	}
	return false
}

func marshalAppRunRefusal(reason string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"ok":      false,
		"refused": reason,
	})
}

func isValidSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// seedAppRunCapabilities returns a copy of binding.Caps adjusted by recorded
// episode effect spend from world.db.
func (d *Daemon) seedAppRunCapabilities(ctx context.Context, binding *authority.SessionBinding) ([]broker.Capability, error) {
	spend, err := d.store.EffectSpend(ctx, binding.EpisodeID)
	if err != nil {
		return nil, fmt.Errorf("daemon: read effect spend: %w", err)
	}
	seeded := make([]broker.Capability, len(binding.Caps))
	copy(seeded, binding.Caps)
	for i := range seeded {
		if spent := spend[store.EffectKey{Effect: seeded[i].Effect, Scope: seeded[i].Scope}]; spent > 0 {
			seeded[i].Budget = max(seeded[i].Budget-spent, 0)
		}
	}
	return seeded, nil
}

// selectAppRunScopeForApp finds a live Workspace.Read grant authorizing app with
// remaining budget >= 1, preferring the exact per-app scope over wildcard.
func selectAppRunScopeForApp(seeded []broker.Capability, now int64, app string) (string, broker.Decision, string) {
	snap := broker.NewCapabilitySnapshot(seeded, now)
	candidates := []string{appRunScopePrefix + app, appRunScopeWildcard}
	var lastDenial broker.Decision
	sawMatchingScope := false
	for _, wantScope := range candidates {
		if !AppRunScopeAllowsApp(wantScope, app) {
			continue
		}
		hasGrant := false
		for _, g := range seeded {
			if g.Effect == broker.EffectWorkspaceRead && g.Scope == wantScope {
				hasGrant = true
				break
			}
		}
		if !hasGrant {
			continue
		}
		sawMatchingScope = true
		dec := broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: wantScope, Cost: 1})
		if dec.Allowed {
			return wantScope, dec, ""
		}
		lastDenial = dec
	}
	if sawMatchingScope {
		return "", lastDenial, fmt.Sprintf("Workspace.Read not authorized for app %q (%s)", app, lastDenial.Label)
	}
	return "", broker.Decision{}, fmt.Sprintf("app %q is outside this session's app-runs grant scope", app)
}

// selectAppRunScopesForList resolves the authorized app filter list and charged
// grant scope for app-run-list. When filterApp == "" and wildcard "app-runs" is
// authorized, allowedApps is nil (meaning all apps).
func selectAppRunScopesForList(seeded []broker.Capability, now int64, filterApp string) (chargedScope string, allowedApps []string, dec broker.Decision, refusal string) {
	if filterApp != "" {
		scope, d, ref := selectAppRunScopeForApp(seeded, now, filterApp)
		if ref != "" {
			return "", nil, d, ref
		}
		return scope, []string{filterApp}, d, ""
	}

	snap := broker.NewCapabilitySnapshot(seeded, now)
	// Prefer wildcard "app-runs" when present and live with budget >= 1.
	hasWildcard := false
	var wildcardDenial broker.Decision
	for _, g := range seeded {
		if g.Effect == broker.EffectWorkspaceRead && g.Scope == appRunScopeWildcard {
			hasWildcard = true
			d := broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: appRunScopeWildcard, Cost: 1})
			if d.Allowed {
				return appRunScopeWildcard, nil, d, ""
			}
			wildcardDenial = d
			break
		}
	}

	// Collect all distinct per-app scopes authorized by live grants.
	scopeSet := map[string]struct{}{}
	for _, g := range seeded {
		if g.Effect != broker.EffectWorkspaceRead || !isStrictAppRunScope(g.Scope) || g.Scope == appRunScopeWildcard {
			continue
		}
		if broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: g.Scope, Cost: 0}).Allowed {
			scopeSet[g.Scope] = struct{}{}
		}
	}
	if len(scopeSet) == 0 {
		if hasWildcard {
			return "", nil, wildcardDenial, fmt.Sprintf("Workspace.Read@app-runs not authorized (%s)", wildcardDenial.Label)
		}
		return "", nil, broker.Decision{}, "Workspace.Read@app-runs grant is required"
	}

	scopes := make([]string, 0, len(scopeSet))
	for s := range scopeSet {
		scopes = append(scopes, s)
	}
	sort.Strings(scopes)

	apps := make([]string, 0, len(scopes))
	var chargeScope string
	var chargeDec broker.Decision
	var lastDenial broker.Decision
	for _, s := range scopes {
		apps = append(apps, strings.TrimPrefix(s, appRunScopePrefix))
		if chargeScope == "" {
			d := broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: s, Cost: 1})
			if d.Allowed {
				chargeScope = s
				chargeDec = d
			} else {
				lastDenial = d
			}
		}
	}
	if chargeScope == "" {
		return "", nil, lastDenial, fmt.Sprintf("Workspace.Read app-runs budget exhausted (%s)", lastDenial.Label)
	}
	return chargeScope, apps, chargeDec, ""
}

func computeRemainingBudgetsAfterDebit(seeded []broker.Capability, effect, scope string, cost int64) map[string]int64 {
	remaining := make(map[string]int64, len(seeded))
	for _, g := range seeded {
		b := g.Budget
		if g.Effect == effect && g.Scope == scope {
			b = max(b-cost, 0)
		}
		key := g.Effect
		if g.Scope != "" {
			key += "@" + g.Scope
		}
		if prev, ok := remaining[key]; !ok || b > prev {
			remaining[key] = b
		}
	}
	return remaining
}

func (d *Daemon) recordAppRunMCPEffect(
	ctx context.Context,
	episodeID, opKind, scope string,
	reqBody, resBody map[string]any,
	budgetBefore, budgetAfter, now int64,
) error {
	reqPayload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("daemon: encode %s request: %w", opKind, err)
	}
	reqRef := hashref.SumSHA256(reqPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          reqRef,
		InterfaceHash: hashref.SumSHA256([]byte(appRunMCPRequestV1)),
		SemanticID:    appRunMCPRequestV1,
		Provenance:    "daemon:" + opKind,
		Payload:       reqPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store %s request: %w", opKind, err)
	}

	resPayload, err := json.Marshal(resBody)
	if err != nil {
		return fmt.Errorf("daemon: encode %s result: %w", opKind, err)
	}
	resRef := hashref.SumSHA256(resPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          resRef,
		InterfaceHash: hashref.SumSHA256([]byte(appRunMCPResultV1)),
		SemanticID:    appRunMCPResultV1,
		Provenance:    "daemon:" + opKind,
		Payload:       resPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store %s result: %w", opKind, err)
	}

	invID, _, err := d.store.AppendNextEffectIntent(ctx, episodeID, store.EffectIntent{
		EpisodeID:   episodeID,
		Effect:      broker.EffectWorkspaceRead,
		Scope:       scope,
		Cost:        1,
		RequestRef:  reqRef,
		LogicalTime: now,
	})
	if err != nil {
		return fmt.Errorf("daemon: append %s intent: %w", opKind, err)
	}

	recPayload := broker.EncodeRecord(broker.EffectRecord{
		Effect:       broker.EffectWorkspaceRead,
		Scope:        scope,
		Cost:         1,
		BudgetBefore: budgetBefore,
		BudgetAfter:  budgetAfter,
		Allowed:      true,
		Failed:       false,
		RequestRef:   reqRef,
		ResultRef:    resRef,
	})
	recRef := hashref.SumSHA256(recPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          recRef,
		InterfaceHash: hashref.SumSHA256([]byte(broker.EffectRecordV1)),
		SemanticID:    broker.EffectRecordV1,
		Provenance:    "daemon:" + opKind,
		Payload:       recPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store %s record: %w", opKind, err)
	}

	if _, _, err := d.store.AppendEffectOutcome(ctx, invID, store.EffectOutcome{
		InvocationID: invID,
		Status:       "succeeded",
		RecordRef:    recRef,
		LogicalTime:  now,
	}); err != nil {
		return fmt.Errorf("daemon: append %s outcome: %w", opKind, err)
	}
	return nil
}

// readConfinedAppRunFile reads segments beneath runsRoot while rejecting any
// symlink along the path or at the leaf, verifying the resolved path stays
// inside runsRoot, and enforcing regular-file and maxBytes constraints.
func readConfinedAppRunFile(runsRoot string, segments []string, maxBytes int64) ([]byte, error) {
	resolvedRoot, err := filepath.EvalSymlinks(runsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, errors.New("app-runs store root cannot be resolved")
	}
	cur := resolvedRoot
	for _, seg := range segments {
		if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, `/\`) {
			return nil, errors.New("invalid app-run path segment")
		}
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, os.ErrNotExist
			}
			return nil, errors.New("app-run path cannot be accessed")
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("symlinks are not allowed in app-runs store")
		}
	}
	resolved, err := filepath.EvalSymlinks(cur)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, errors.New("app-run file cannot be resolved")
	}
	rel, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return nil, errors.New("app-run file escapes app-runs root")
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, errors.New("app-run file cannot be inspected")
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("symlinks are not allowed in app-runs store")
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("referenced app-run artifact must be a regular file")
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("referenced app-run artifact exceeds %d byte limit", maxBytes)
	}
	f, err := os.Open(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, errors.New("app-run file cannot be opened")
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read app-run file: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("referenced app-run artifact exceeds %d byte limit", maxBytes)
	}
	return data, nil
}

type appRunListOutputSummary struct {
	Name     string `json:"name"`
	Ref      string `json:"ref"`
	Bytes    int64  `json:"bytes"`
	SHA256   string `json:"sha256"`
	MimeType string `json:"mime_type"`
}

type appRunListItem struct {
	ID           string                    `json:"id"`
	App          string                    `json:"app"`
	Action       string                    `json:"action"`
	TargetFormat string                    `json:"target_format,omitempty"`
	Status       string                    `json:"status"`
	Error        string                    `json:"error,omitempty"`
	CreatedAt    string                    `json:"created_at"`
	DurationMS   int64                     `json:"duration_ms"`
	ParentRunRef string                    `json:"parent_run_ref,omitempty"`
	ChainTrail   []string                  `json:"chain_trail,omitempty"`
	Outputs      []appRunListOutputSummary `json:"outputs"`
}

func listAppRunsForAppsLocked(runsRoot string, allowedApps []string, limit int) ([]AppRunRecord, error) {
	resolvedRoot, err := filepath.EvalSymlinks(runsRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var appDirs []string
	if allowedApps != nil {
		appDirs = allowedApps
	} else {
		entries, err := os.ReadDir(resolvedRoot)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, nil
			}
			return nil, err
		}
		for _, ent := range entries {
			if ent.IsDir() && appRunNameRe.MatchString(ent.Name()) {
				appDirs = append(appDirs, ent.Name())
			}
		}
	}

	var all []AppRunRecord
	for _, app := range appDirs {
		if !appRunNameRe.MatchString(app) {
			continue
		}
		appPath := filepath.Join(resolvedRoot, app)
		appInfo, err := os.Lstat(appPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		if appInfo.Mode()&os.ModeSymlink != 0 || !appInfo.IsDir() {
			continue
		}
		entries, err := os.ReadDir(appPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		for _, ent := range entries {
			if !ent.IsDir() || !appRunIDRe.MatchString(ent.Name()) {
				continue
			}
			runDir := filepath.Join(appPath, ent.Name())
			runInfo, err := os.Lstat(runDir)
			if err != nil || runInfo.Mode()&os.ModeSymlink != 0 || !runInfo.IsDir() {
				continue
			}
			recPath := filepath.Join(runDir, "run.json")
			recInfo, err := os.Lstat(recPath)
			if err != nil || recInfo.Mode()&os.ModeSymlink != 0 || !recInfo.Mode().IsRegular() || recInfo.Size() > maxAppRunJSONBytes {
				continue
			}
			raw, err := os.ReadFile(recPath)
			if err != nil {
				continue
			}
			var rec AppRunRecord
			if err := json.Unmarshal(raw, &rec); err != nil {
				continue
			}
			if rec.ID != ent.Name() || rec.App != app {
				continue
			}
			all = append(all, rec)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].CreatedAt != all[j].CreatedAt {
			return all[i].CreatedAt > all[j].CreatedAt
		}
		return all[i].ID > all[j].ID
	})
	if len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}

func parseAppRunListArgs(args map[string]any) (appFilter string, limit int, err error) {
	limit = defaultAppRunsLimit
	for k := range args {
		switch k {
		case "app", "limit":
		default:
			return "", 0, fmt.Errorf("unknown argument %q", k)
		}
	}
	if rawApp, exists := args["app"]; exists && rawApp != nil {
		s, ok := rawApp.(string)
		if !ok {
			return "", 0, errors.New(`argument "app" must be a string`)
		}
		s = strings.TrimSpace(s)
		if s != "" {
			if !appRunNameRe.MatchString(s) {
				return "", 0, fmt.Errorf("invalid app name %q", s)
			}
			appFilter = s
		}
	}
	if rawLimit, exists := args["limit"]; exists && rawLimit != nil {
		v, err := parseStrictInt(rawLimit, "limit")
		if err != nil {
			return "", 0, err
		}
		if !AppRunListLimitOk(v) {
			return "", 0, fmt.Errorf(`argument "limit" must be between %d and %d`, minAppRunListLimit, maxAppRunListLimit)
		}
		limit = v
	}
	return appFilter, limit, nil
}

func (p *daemonAppRunProvider) ListAppRuns(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	if binding == nil {
		out, err := marshalAppRunRefusal("missing session binding")
		return out, nil, err
	}
	appFilter, limit, err := parseAppRunListArgs(args)
	if err != nil {
		out, mErr := marshalAppRunRefusal(err.Error())
		return out, nil, mErr
	}
	runsRoot := p.d.appRunsRoot()
	if runsRoot == "" {
		out, mErr := marshalAppRunRefusal("app-runs store path is not configured")
		return out, nil, mErr
	}

	release, err := p.d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	now := time.Now().Unix()
	seeded, err := p.d.seedAppRunCapabilities(ctx, binding)
	if err != nil {
		return nil, nil, err
	}
	chargeScope, allowedApps, dec, refusal := selectAppRunScopesForList(seeded, now, appFilter)
	if refusal != "" {
		out, mErr := marshalAppRunRefusal(refusal)
		return out, nil, mErr
	}

	p.d.appRunsMu.Lock()
	runs, listErr := listAppRunsForAppsLocked(runsRoot, allowedApps, limit)
	p.d.appRunsMu.Unlock()
	if listErr != nil {
		return nil, nil, listErr
	}

	items := make([]appRunListItem, 0, len(runs))
	for _, rec := range runs {
		outs := make([]appRunListOutputSummary, 0, len(rec.Outputs))
		for _, o := range rec.Outputs {
			outs = append(outs, appRunListOutputSummary{
				Name:     o.Name,
				Ref:      formatAppRunRef(rec.App, rec.ID, o.Name),
				Bytes:    o.Bytes,
				SHA256:   o.SHA256,
				MimeType: o.MimeType,
			})
		}
		items = append(items, appRunListItem{
			ID:           rec.ID,
			App:          rec.App,
			Action:       rec.Action,
			TargetFormat: rec.TargetFormat,
			Status:       rec.Status,
			Error:        rec.Error,
			CreatedAt:    rec.CreatedAt,
			DurationMS:   rec.DurationMS,
			ParentRunRef: rec.ParentRunRef,
			ChainTrail:   rec.ChainTrail,
			Outputs:      outs,
		})
	}

	reqBody := map[string]any{
		"op":    "app-run-list",
		"app":   appFilter,
		"limit": limit,
	}
	resBody := map[string]any{
		"ok":    true,
		"count": len(items),
	}
	if err := p.d.recordAppRunMCPEffect(ctx, binding.EpisodeID, "app-run-list", chargeScope, reqBody, resBody, dec.Remaining+1, dec.Remaining, now); err != nil {
		return nil, nil, err
	}

	remaining := computeRemainingBudgetsAfterDebit(seeded, broker.EffectWorkspaceRead, chargeScope, 1)
	payload, err := json.Marshal(map[string]any{
		"ok":     true,
		"schema": AppRunListSchema,
		"runs":   items,
		"count":  len(items),
	})
	return payload, remaining, err
}

type appRunReadArgs struct {
	Ref            string
	App            string
	RunID          string
	FileName       string
	ExpectedSHA256 string
	Mode           string
	MaxChars       int
}

func parseAppRunReadArgs(args map[string]any) (appRunReadArgs, error) {
	out := appRunReadArgs{
		Mode:     "text",
		MaxChars: defaultAppRunReadMaxChars,
	}
	for k := range args {
		switch k {
		case "ref", "expected_sha256", "mode", "max_chars":
		default:
			return out, fmt.Errorf("unknown argument %q", k)
		}
	}
	rawRef, ok := args["ref"].(string)
	if !ok || strings.TrimSpace(rawRef) == "" {
		return out, errors.New(`missing required string argument "ref"`)
	}
	app, runID, safeFile, validRef := parseAppRunRef(rawRef)
	if !validRef {
		return out, errors.New("invalid app-run reference (want app-run:<app>/<run-id>/<file>)")
	}
	out.Ref = formatAppRunRef(app, runID, safeFile)
	out.App = app
	out.RunID = runID
	out.FileName = safeFile

	if rawExp, exists := args["expected_sha256"]; exists && rawExp != nil {
		s, ok := rawExp.(string)
		if !ok {
			return out, errors.New(`argument "expected_sha256" must be a string`)
		}
		s = strings.TrimSpace(s)
		if s != "" {
			if !isValidSHA256Hex(s) {
				return out, errors.New(`argument "expected_sha256" must be a 64-character hex SHA-256 digest`)
			}
			out.ExpectedSHA256 = strings.ToLower(s)
		}
	}

	if rawMode, exists := args["mode"]; exists && rawMode != nil {
		s, ok := rawMode.(string)
		if !ok {
			return out, errors.New(`argument "mode" must be a string`)
		}
		s = strings.TrimSpace(s)
		if !AppRunReadModeAllowed(s) {
			return out, fmt.Errorf(`unsupported mode %q (allowed: "text", "metadata", "image")`, s)
		}
		out.Mode = s
	}

	if rawMax, exists := args["max_chars"]; exists && rawMax != nil {
		v, err := parseStrictInt(rawMax, "max_chars")
		if err != nil {
			return out, err
		}
		if !AppRunReadMaxCharsOk(v) {
			return out, fmt.Errorf(`argument "max_chars" must be between %d and %d`, minAppRunReadMaxChars, maxAppRunReadMaxChars)
		}
		out.MaxChars = v
	}

	return out, nil
}

func truncateAppRunRunes(s string, maxChars int) (string, bool) {
	if utf8.RuneCountInString(s) <= maxChars {
		return s, false
	}
	count := 0
	for i := range s {
		if count == maxChars {
			return s[:i], true
		}
		count++
	}
	return s, false
}

func (p *daemonAppRunProvider) ReadAppRun(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	if binding == nil {
		out, err := marshalAppRunRefusal("missing session binding")
		return out, nil, err
	}
	parsed, err := parseAppRunReadArgs(args)
	if err != nil {
		out, mErr := marshalAppRunRefusal(err.Error())
		return out, nil, mErr
	}
	runsRoot := p.d.appRunsRoot()
	if runsRoot == "" {
		out, mErr := marshalAppRunRefusal("app-runs store path is not configured")
		return out, nil, mErr
	}

	release, err := p.d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	now := time.Now().Unix()
	seeded, err := p.d.seedAppRunCapabilities(ctx, binding)
	if err != nil {
		return nil, nil, err
	}
	chargeScope, dec, refusal := selectAppRunScopeForApp(seeded, now, parsed.App)
	if refusal != "" {
		out, mErr := marshalAppRunRefusal(refusal)
		return out, nil, mErr
	}

	p.d.appRunsMu.Lock()
	recRaw, recErr := readConfinedAppRunFile(runsRoot, []string{parsed.App, parsed.RunID, "run.json"}, maxAppRunJSONBytes)
	var data []byte
	var dataErr error
	if recErr == nil {
		maxBytes := int64(maxAppRunReadBytes)
		if parsed.Mode == "image" {
			maxBytes = int64(maxWorkspaceBlobBytes)
		}
		data, dataErr = readConfinedAppRunFile(runsRoot, []string{parsed.App, parsed.RunID, "outputs", parsed.FileName}, maxBytes)
	}
	p.d.appRunsMu.Unlock()

	if recErr != nil {
		if errors.Is(recErr, os.ErrNotExist) {
			out, mErr := marshalAppRunRefusal("referenced app-run record not found")
			return out, nil, mErr
		}
		out, mErr := marshalAppRunRefusal(recErr.Error())
		return out, nil, mErr
	}

	var rec AppRunRecord
	if err := json.Unmarshal(recRaw, &rec); err != nil {
		out, mErr := marshalAppRunRefusal("referenced app-run record is malformed")
		return out, nil, mErr
	}
	if rec.ID != parsed.RunID || rec.App != parsed.App {
		out, mErr := marshalAppRunRefusal("referenced app-run record identity mismatch")
		return out, nil, mErr
	}

	var matched AppRunArtifact
	foundOutput := false
	for _, o := range rec.Outputs {
		if o.Name == parsed.FileName {
			matched = o
			foundOutput = true
			break
		}
	}
	if !foundOutput || !isValidSHA256Hex(matched.SHA256) {
		out, mErr := marshalAppRunRefusal("referenced artifact is not declared with a verified SHA-256 in run.json")
		return out, nil, mErr
	}

	if dataErr != nil {
		if errors.Is(dataErr, os.ErrNotExist) {
			out, mErr := marshalAppRunRefusal("referenced app-run artifact not found")
			return out, nil, mErr
		}
		out, mErr := marshalAppRunRefusal(dataErr.Error())
		return out, nil, mErr
	}

	sum := sha256.Sum256(data)
	actualSHA := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actualSHA, matched.SHA256) {
		out, mErr := marshalAppRunRefusal("referenced app-run artifact failed SHA-256 verification")
		return out, nil, mErr
	}
	if parsed.ExpectedSHA256 != "" && !strings.EqualFold(actualSHA, parsed.ExpectedSHA256) {
		out, mErr := marshalAppRunRefusal(fmt.Sprintf("artifact SHA-256 %s does not match expected_sha256 %s", actualSHA, parsed.ExpectedSHA256))
		return out, nil, mErr
	}

	mimeType := matched.MimeType
	if mimeType == "" {
		mimeType = detectArtifactMimeType(parsed.FileName)
	}
	runMeta := map[string]any{
		"id":             rec.ID,
		"app":            rec.App,
		"action":         rec.Action,
		"status":         rec.Status,
		"created_at":     rec.CreatedAt,
		"duration_ms":    rec.DurationMS,
		"parent_run_ref": rec.ParentRunRef,
		"chain_trail":    rec.ChainTrail,
	}

	var response map[string]any
	truncated := false
	switch parsed.Mode {
	case "metadata":
		response = map[string]any{
			"ok":          true,
			"schema":      AppRunReadSchema,
			"mode":        "metadata",
			"ref":         parsed.Ref,
			"name":        parsed.FileName,
			"bytes":       len(data),
			"sha256":      actualSHA,
			"verified":    true,
			"mime_type":   mimeType,
			"run":         runMeta,
			"chain_depth": len(rec.ChainTrail),
		}
	case "image":
		ext := strings.ToLower(path.Ext(parsed.FileName))
		if !isSupportedImageExt(ext) {
			out, mErr := marshalAppRunRefusal(fmt.Sprintf("unsupported image extension %q (supported: .png, .jpg, .jpeg, .gif, .webp)", ext))
			return out, nil, mErr
		}
		var imgW, imgH int
		imgMime := mimeType
		if ext == ".webp" {
			imgW, imgH = parseWebPDimensions(data)
			imgMime = "image/webp"
		} else {
			cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
				out, mErr := marshalAppRunRefusal("failed to decode app-run image artifact")
				return out, nil, mErr
			}
			imgW, imgH = cfg.Width, cfg.Height
			imgMime = mimeForImageFormat(format, mimeType)
		}
		response = map[string]any{
			"ok":        true,
			"schema":    AppRunReadSchema,
			"mode":      "image",
			"ref":       parsed.Ref,
			"name":      parsed.FileName,
			"bytes":     len(data),
			"sha256":    actualSHA,
			"verified":  true,
			"mime_type": imgMime,
			"width":     imgW,
			"height":    imgH,
			"run":       runMeta,
			"world_image_content": map[string]string{
				"data":     base64.StdEncoding.EncodeToString(data),
				"mimeType": imgMime,
			},
		}
	case "text":
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			out, mErr := marshalAppRunRefusal(fmt.Sprintf(
				"artifact %q (%s, %d bytes, sha256=%s) is binary; use mode=\"metadata\" to inspect digest/metadata, mode=\"image\" for images, or chain via input_run_ref",
				parsed.FileName, mimeType, len(data), actualSHA,
			))
			return out, nil, mErr
		}
		content, wasTruncated := truncateAppRunRunes(string(data), parsed.MaxChars)
		truncated = wasTruncated
		response = map[string]any{
			"ok":             true,
			"schema":         AppRunReadSchema,
			"mode":           "text",
			"ref":            parsed.Ref,
			"name":           parsed.FileName,
			"total_bytes":    len(data),
			"returned_bytes": len(content),
			"truncated":      truncated,
			"sha256":         actualSHA,
			"verified":       true,
			"mime_type":      mimeType,
			"content":        content,
			"run":            runMeta,
		}
	}

	reqBody := map[string]any{
		"op":     "app-run-read",
		"ref":    parsed.Ref,
		"app":    parsed.App,
		"run_id": parsed.RunID,
		"file":   parsed.FileName,
		"mode":   parsed.Mode,
	}
	resBody := map[string]any{
		"ok":        true,
		"ref":       parsed.Ref,
		"bytes":     len(data),
		"sha256":    actualSHA,
		"verified":  true,
		"truncated": truncated,
		"mime_type": mimeType,
	}
	if err := p.d.recordAppRunMCPEffect(ctx, binding.EpisodeID, "app-run-read", chargeScope, reqBody, resBody, dec.Remaining+1, dec.Remaining, now); err != nil {
		return nil, nil, err
	}

	remaining := computeRemainingBudgetsAfterDebit(seeded, broker.EffectWorkspaceRead, chargeScope, 1)
	payload, err := json.Marshal(response)
	return payload, remaining, err
}
