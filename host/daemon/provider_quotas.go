package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// SurfaceProviderQuotasSchema is the response schema for GET /surface/provider-quotas.json.
	SurfaceProviderQuotasSchema = "world/provider-quotas/v1"

	providerQuotaCacheTTL     = 3 * time.Minute
	providerQuotaRefreshFloor = 15 * time.Second
	providerQuotaProbeTimeout = 45 * time.Second
	providerQuotaMaxStdout    = 256 << 10 // 256 KiB
	providerQuotaMaxStderr    = 32 << 10  // 32 KiB
)

type rawOpsQuotaSnapshot struct {
	At                      string               `json:"at"`
	CodexProviderUsage      *rawOpsProviderUsage `json:"codex_provider_usage"`
	GoogleProviderUsage     *rawOpsProviderUsage `json:"google_provider_usage"`
	AnthropicProviderUsage  *rawOpsProviderUsage `json:"anthropic_provider_usage"`
	OpenRouterProviderUsage *rawOpsProviderUsage `json:"openrouter_provider_usage"`
	OllamaProviderUsage     *rawOpsProviderUsage `json:"ollama_provider_usage"`
}

type rawOpsProviderWindow struct {
	UsedPercent      float64 `json:"used_percent"`
	WindowMinutes    int     `json:"window_minutes"`
	ResetsAt         string  `json:"resets_at"`
	AllowancePercent float64 `json:"allowance_percent"`
}

type rawOpsProviderOther struct {
	Family           string  `json:"family"`
	Window           string  `json:"window"`
	RemainingPercent float64 `json:"remaining_percent"`
	ResetsAt         string  `json:"resets_at"`
}

type rawOpsResetCredits struct {
	Available float64 `json:"available"`
}

type rawOpsProviderUsage struct {
	State             string                 `json:"state"`
	Reason            string                 `json:"reason"`
	ObservedAt        string                 `json:"observed_at"`
	Source            string                 `json:"source"`
	Enforced          bool                   `json:"enforced"`
	GaugeStatus       string                 `json:"gauge_status"`
	PacePercentPerDay float64                `json:"pace_percent_per_day"`
	Windows           []rawOpsProviderWindow `json:"windows"`
	Other             []rawOpsProviderOther  `json:"other"`
	ResetCredits      *rawOpsResetCredits    `json:"reset_credits"`
	LimitUSD          float64                `json:"limit_usd"`
	RemainingUSD      float64                `json:"remaining_usd"`
	UsedDayUSD        float64                `json:"used_day_usd"`
	UsedMonthUSD      float64                `json:"used_month_usd"`
	AllowanceUSD      float64                `json:"allowance_usd"`
	LimitReset        string                 `json:"limit_reset"`
	RequestCount      int64                  `json:"request_count"`
}

type providerQuotaWindow struct {
	Label            string  `json:"label"`
	UsedPercent      float64 `json:"used_percent"`
	WindowMinutes    int     `json:"window_minutes"`
	ResetsAt         string  `json:"resets_at,omitempty"`
	AllowancePercent float64 `json:"allowance_percent,omitempty"`
}

type providerQuotaOther struct {
	Family           string  `json:"family"`
	Window           string  `json:"window"`
	RemainingPercent float64 `json:"remaining_percent"`
	ResetsAt         string  `json:"resets_at,omitempty"`
}

type providerQuotaItem struct {
	ID                string                `json:"id"`
	Label             string                `json:"label"`
	Agents            []string              `json:"agents,omitempty"`
	State             string                `json:"state"`
	Allowed           bool                  `json:"allowed"`
	Enforced          bool                  `json:"enforced,omitempty"`
	GaugeStatus       string                `json:"gauge_status,omitempty"`
	Reason            string                `json:"reason,omitempty"`
	ObservedAt        string                `json:"observed_at,omitempty"`
	Source            string                `json:"source,omitempty"`
	PacePercentPerDay float64               `json:"pace_percent_per_day,omitempty"`
	Windows           []providerQuotaWindow `json:"windows,omitempty"`
	Other             []providerQuotaOther  `json:"other,omitempty"`
	ResetCreditsAvail *float64              `json:"reset_credits_available,omitempty"`
	LimitUSD          float64               `json:"limit_usd,omitempty"`
	RemainingUSD      float64               `json:"remaining_usd,omitempty"`
	UsedDayUSD        float64               `json:"used_day_usd,omitempty"`
	UsedMonthUSD      float64               `json:"used_month_usd,omitempty"`
	AllowanceUSD      float64               `json:"allowance_usd,omitempty"`
	LimitReset        string                `json:"limit_reset,omitempty"`
	RequestCount      int64                 `json:"request_count,omitempty"`
}

type surfaceProviderQuotasResponse struct {
	Schema    string              `json:"schema"`
	Now       int64               `json:"now"`
	At        string              `json:"at,omitempty"`
	FetchedAt int64               `json:"fetched_at,omitempty"`
	Cached    bool                `json:"cached"`
	Available bool                `json:"available"`
	Reason    string              `json:"reason,omitempty"`
	Providers []providerQuotaItem `json:"providers"`
}

type providerQuotaCache struct {
	mu        sync.Mutex
	inFlight  *providerQuotaCall
	hasSnap   bool
	fetchedAt time.Time
	ttl       time.Duration
	snap      surfaceProviderQuotasResponse
	byBucket  map[string]providerQuotaItem
}

type providerQuotaCall struct {
	done     chan struct{}
	snap     surfaceProviderQuotasResponse
	byBucket map[string]providerQuotaItem
}

func (d *Daemon) providerQuotaNow() time.Time {
	if d != nil && d.approveNow != nil {
		return time.Unix(d.approveNow(), 0).UTC()
	}
	return time.Now().UTC()
}

func formatProviderWindowLabel(minutes int) string {
	switch {
	case minutes <= 0:
		return "window"
	case minutes%1440 == 0:
		return fmt.Sprintf("%dd", minutes/1440)
	case minutes%60 == 0:
		return fmt.Sprintf("%dh", minutes/60)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}

func normalizeProviderUsage(id, label string, agents []string, raw *rawOpsProviderUsage) providerQuotaItem {
	state := strings.ToLower(strings.TrimSpace(raw.State))
	if state == "" {
		state = "unknown"
	}
	item := providerQuotaItem{
		ID:                id,
		Label:             label,
		Agents:            agents,
		State:             state,
		Allowed:           assistantail.ProviderQuotaAllows(state, raw.Enforced),
		Enforced:          raw.Enforced,
		GaugeStatus:       strings.TrimSpace(raw.GaugeStatus),
		Reason:            strings.TrimSpace(raw.Reason),
		ObservedAt:        strings.TrimSpace(raw.ObservedAt),
		Source:            strings.TrimSpace(raw.Source),
		PacePercentPerDay: raw.PacePercentPerDay,
		LimitUSD:          raw.LimitUSD,
		RemainingUSD:      raw.RemainingUSD,
		UsedDayUSD:        raw.UsedDayUSD,
		UsedMonthUSD:      raw.UsedMonthUSD,
		AllowanceUSD:      raw.AllowanceUSD,
		LimitReset:        strings.TrimSpace(raw.LimitReset),
		RequestCount:      raw.RequestCount,
	}
	if raw.ResetCredits != nil {
		v := raw.ResetCredits.Available
		item.ResetCreditsAvail = &v
	}
	if len(raw.Windows) > 0 {
		item.Windows = make([]providerQuotaWindow, 0, len(raw.Windows))
		for _, w := range raw.Windows {
			item.Windows = append(item.Windows, providerQuotaWindow{
				Label:            formatProviderWindowLabel(w.WindowMinutes),
				UsedPercent:      w.UsedPercent,
				WindowMinutes:    w.WindowMinutes,
				ResetsAt:         strings.TrimSpace(w.ResetsAt),
				AllowancePercent: w.AllowancePercent,
			})
		}
	}
	if len(raw.Other) > 0 {
		item.Other = make([]providerQuotaOther, 0, len(raw.Other))
		for _, o := range raw.Other {
			item.Other = append(item.Other, providerQuotaOther{
				Family:           strings.TrimSpace(o.Family),
				Window:           strings.TrimSpace(o.Window),
				RemainingPercent: o.RemainingPercent,
				ResetsAt:         strings.TrimSpace(o.ResetsAt),
			})
		}
	}
	return item
}

func parseOpsQuotaSnapshot(raw []byte, now time.Time) (surfaceProviderQuotasResponse, map[string]providerQuotaItem, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return surfaceProviderQuotasResponse{}, nil, fmt.Errorf("empty output")
	}
	var doc rawOpsQuotaSnapshot
	if err := json.Unmarshal(trimmed, &doc); err != nil {
		return surfaceProviderQuotasResponse{}, nil, err
	}

	providers := make([]providerQuotaItem, 0, 5)
	byBucket := make(map[string]providerQuotaItem, 5)
	add := func(id, label string, agents []string, u *rawOpsProviderUsage) {
		if u == nil {
			return
		}
		item := normalizeProviderUsage(id, label, agents, u)
		providers = append(providers, item)
		byBucket[id] = item
	}
	add("google", "Google / Agy", []string{"agy"}, doc.GoogleProviderUsage)
	add("codex", "Codex", []string{"codex"}, doc.CodexProviderUsage)
	add("anthropic", "Anthropic", []string{"claude"}, doc.AnthropicProviderUsage)
	add("openrouter", "OpenRouter", nil, doc.OpenRouterProviderUsage)
	add("ollama", "Ollama", nil, doc.OllamaProviderUsage)

	if len(providers) == 0 && strings.TrimSpace(doc.At) == "" {
		return surfaceProviderQuotasResponse{}, nil, fmt.Errorf("no provider usage fields in quota JSON")
	}

	return surfaceProviderQuotasResponse{
		Schema:    SurfaceProviderQuotasSchema,
		Now:       now.Unix(),
		At:        strings.TrimSpace(doc.At),
		FetchedAt: now.Unix(),
		Cached:    false,
		Available: true,
		Providers: providers,
	}, byBucket, nil
}

func isExecutableFile(path string) bool {
	p := strings.TrimSpace(path)
	if p == "" || !filepath.IsAbs(p) {
		return false
	}
	info, err := os.Stat(p)
	if err != nil || info.IsDir() || !info.Mode().IsRegular() {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}

func (d *Daemon) resolveAilangOpsBin() string {
	// 1. Explicit env override.
	if envBin := strings.TrimSpace(os.Getenv("AILANG_OPS_BIN")); envBin != "" {
		if isExecutableFile(envBin) {
			return envBin
		}
	}
	// 2. messages_bin from <connectors-dir>/ailang-messages.json.
	if dir := strings.TrimSpace(d.cfg.ConnectorsDir); dir != "" {
		cfgPath := filepath.Join(filepath.Clean(dir), "ailang-messages.json")
		if raw, err := os.ReadFile(cfgPath); err == nil {
			var doc struct {
				MessagesBin string `json:"messages_bin"`
			}
			if json.Unmarshal(raw, &doc) == nil && isExecutableFile(doc.MessagesBin) {
				return strings.TrimSpace(doc.MessagesBin)
			}
		}
	}
	// 3. Well-known host locations (for macOS launchd's minimal PATH).
	var candidates []string
	if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
		candidates = append(candidates,
			filepath.Join(home, "go", "bin", "ailang-ops"),
			filepath.Join(home, ".local", "bin", "ailang-ops"),
		)
	}
	candidates = append(candidates,
		"/opt/homebrew/bin/ailang-ops",
		"/usr/local/bin/ailang-ops",
	)
	for _, cand := range candidates {
		if isExecutableFile(cand) {
			return cand
		}
	}
	// 4. PATH fallback.
	if lp, err := exec.LookPath("ailang-ops"); err == nil && lp != "" {
		if abs, err := filepath.Abs(lp); err == nil && isExecutableFile(abs) {
			return abs
		}
	}
	return ""
}

func enrichedOpsEnv(base []string) []string {
	var extraDirs []string
	if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
		extraDirs = append(extraDirs,
			filepath.Join(home, "go", "bin"),
			filepath.Join(home, ".local", "bin"),
		)
	}
	extraDirs = append(extraDirs,
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/usr/bin",
		"/bin",
	)

	var existingPath string
	out := make([]string, 0, len(base)+1)
	pathIdx := -1
	for _, kv := range base {
		if strings.HasPrefix(kv, "PATH=") {
			existingPath = strings.TrimPrefix(kv, "PATH=")
			pathIdx = len(out)
		}
		out = append(out, kv)
	}

	seen := map[string]struct{}{}
	merged := make([]string, 0, len(extraDirs)+8)
	addDir := func(dir string) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			return
		}
		if _, dup := seen[dir]; dup {
			return
		}
		seen[dir] = struct{}{}
		merged = append(merged, dir)
	}
	for _, dir := range filepath.SplitList(existingPath) {
		addDir(dir)
	}
	for _, dir := range extraDirs {
		addDir(dir)
	}

	pathEntry := "PATH=" + strings.Join(merged, string(os.PathListSeparator))
	if pathIdx >= 0 {
		out[pathIdx] = pathEntry
	} else {
		out = append(out, pathEntry)
	}
	return out
}

func unavailableProviderQuotas(now time.Time, reason string) surfaceProviderQuotasResponse {
	return surfaceProviderQuotasResponse{
		Schema:    SurfaceProviderQuotasSchema,
		Now:       now.Unix(),
		FetchedAt: now.Unix(),
		Cached:    false,
		Available: false,
		Reason:    reason,
		Providers: []providerQuotaItem{},
	}
}

func (d *Daemon) probeProviderQuotas(ctx context.Context, now time.Time) (surfaceProviderQuotasResponse, map[string]providerQuotaItem, time.Duration) {
	if d.providerQuotaProbe != nil {
		raw, err := d.providerQuotaProbe(ctx)
		if len(bytes.TrimSpace(raw)) > 0 {
			if snap, byBucket, parseErr := parseOpsQuotaSnapshot(raw, now); parseErr == nil {
				d.applyDaemonProviderQuotaPolicy(&snap, byBucket)
				return snap, byBucket, providerQuotaCacheTTL
			} else if err == nil {
				return unavailableProviderQuotas(now, "could not parse ailang-ops quota output: "+parseErr.Error()), nil, providerQuotaRefreshFloor
			}
		}
		if err != nil {
			return unavailableProviderQuotas(now, "ailang-ops quota probe failed: "+err.Error()), nil, providerQuotaRefreshFloor
		}
		return unavailableProviderQuotas(now, "ailang-ops quota returned empty output"), nil, providerQuotaRefreshFloor
	}

	bin := d.resolveAilangOpsBin()
	if bin == "" {
		return unavailableProviderQuotas(now, "ailang-ops not installed"), nil, providerQuotaCacheTTL
	}
	env := enrichedOpsEnv(os.Environ())
	stdout, stderr, err := toolprobe.OutputEnvBoundedTimeout(
		ctx,
		providerQuotaProbeTimeout,
		bin,
		"",
		env,
		providerQuotaMaxStdout,
		providerQuotaMaxStderr,
		"quota",
		"--json",
	)
	if len(bytes.TrimSpace(stdout)) > 0 {
		if snap, byBucket, parseErr := parseOpsQuotaSnapshot(stdout, now); parseErr == nil {
			d.applyDaemonProviderQuotaPolicy(&snap, byBucket)
			return snap, byBucket, providerQuotaCacheTTL
		} else if err == nil {
			return unavailableProviderQuotas(now, "could not parse ailang-ops quota output: "+parseErr.Error()), nil, providerQuotaRefreshFloor
		}
	}
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if len(detail) > 200 {
			detail = detail[:200] + "…"
		}
		if detail != "" {
			return unavailableProviderQuotas(now, fmt.Sprintf("ailang-ops quota failed: %s", detail)), nil, providerQuotaRefreshFloor
		}
		return unavailableProviderQuotas(now, fmt.Sprintf("ailang-ops quota failed: %v", err)), nil, providerQuotaRefreshFloor
	}
	return unavailableProviderQuotas(now, "ailang-ops quota returned empty output"), nil, providerQuotaRefreshFloor
}

func (d *Daemon) getProviderQuotas(ctx context.Context, forceRefresh bool) (surfaceProviderQuotasResponse, map[string]providerQuotaItem) {
	now := d.providerQuotaNow()
	if d.providerQuotaProbe == nil && !d.providerQuotaEnabled && strings.TrimSpace(d.cfg.ConnectorsDir) == "" {
		return unavailableProviderQuotas(now, "ailang-ops not installed"), nil
	}

	d.providerQuotas.mu.Lock()
	if d.providerQuotas.hasSnap {
		age := now.Sub(d.providerQuotas.fetchedAt)
		ttl := d.providerQuotas.ttl
		if ttl <= 0 {
			ttl = providerQuotaCacheTTL
		}
		if age >= 0 {
			if (!forceRefresh && age < ttl) || (forceRefresh && age < providerQuotaRefreshFloor) {
				snap := d.providerQuotas.snap
				snap.Cached = true
				snap.Now = now.Unix()
				byBucket := d.providerQuotas.byBucket
				d.providerQuotas.mu.Unlock()
				return snap, byBucket
			}
		}
	}
	if call := d.providerQuotas.inFlight; call != nil {
		d.providerQuotas.mu.Unlock()
		select {
		case <-call.done:
			snap := call.snap
			snap.Now = d.providerQuotaNow().Unix()
			return snap, call.byBucket
		case <-ctx.Done():
			return unavailableProviderQuotas(d.providerQuotaNow(), "provider quota lookup canceled"), nil
		}
	}
	call := &providerQuotaCall{done: make(chan struct{})}
	d.providerQuotas.inFlight = call
	d.providerQuotas.mu.Unlock()

	var (
		snap     surfaceProviderQuotasResponse
		byBucket map[string]providerQuotaItem
		ttl      time.Duration
	)
	defer func() {
		d.providerQuotas.mu.Lock()
		if snap.Schema == "" {
			snap = unavailableProviderQuotas(now, "provider quota probe aborted")
		}
		call.snap = snap
		call.byBucket = byBucket
		if ctx.Err() == nil && ttl > 0 {
			d.providerQuotas.snap = snap
			d.providerQuotas.byBucket = byBucket
			d.providerQuotas.fetchedAt = now
			d.providerQuotas.ttl = ttl
			d.providerQuotas.hasSnap = true
		}
		d.providerQuotas.inFlight = nil
		close(call.done)
		d.providerQuotas.mu.Unlock()
	}()

	snap, byBucket, ttl = d.probeProviderQuotas(ctx, now)
	return snap, byBucket
}

// providerQuotaHeadroomBps computes a provider's bottleneck headroom in basis
// points (1% = 100 bps) as the minimum of round((allowance_percent - used_percent) * 100)
// across all reported windows, defaulting to 0 when no windows are available.
func providerQuotaHeadroomBps(item providerQuotaItem) int {
	if len(item.Windows) == 0 {
		return 0
	}
	minBps := int(math.Round((item.Windows[0].AllowancePercent - item.Windows[0].UsedPercent) * 100))
	for _, w := range item.Windows[1:] {
		bps := int(math.Round((w.AllowancePercent - w.UsedPercent) * 100))
		if bps < minBps {
			minBps = bps
		}
	}
	return minBps
}

// providerQuotaSnapshotForRouting returns the cached per-bucket provider quota
// map for dynamic routing, or nil when provider quotas are unconfigured or unavailable.
func (d *Daemon) providerQuotaSnapshotForRouting(ctx context.Context) map[string]providerQuotaItem {
	if d.providerQuotaProbe == nil && !d.providerQuotaEnabled {
		return nil
	}
	snap, byBucket := d.getProviderQuotas(ctx, false)
	if !snap.Available || len(byBucket) == 0 {
		return nil
	}
	return byBucket
}

func (d *Daemon) hasValidAnthropicExecutionToken() bool {
	if d == nil {
		return false
	}
	lookup := d.claudeTokenLookup
	if lookup == nil {
		lookup = defaultClaudeTokenLookup
	}
	_, state := lookup()
	return schedule.AgentLaunchAdmitted("claude", state)
}

func (d *Daemon) providerQuotaItemAllowed(item providerQuotaItem) bool {
	hasExecTok := false
	if item.ID == "anthropic" && item.State == "unknown" && item.Enforced {
		hasExecTok = d.hasValidAnthropicExecutionToken()
	}
	return assistantail.ProviderQuotaAllowsForBucket(item.ID, item.State, item.Enforced, hasExecTok)
}

func (d *Daemon) applyDaemonProviderQuotaPolicy(snap *surfaceProviderQuotasResponse, byBucket map[string]providerQuotaItem) {
	if snap == nil || len(byBucket) == 0 {
		return
	}
	for id, item := range byBucket {
		item.Allowed = d.providerQuotaItemAllowed(item)
		byBucket[id] = item
	}
	for i := range snap.Providers {
		if updated, ok := byBucket[snap.Providers[i].ID]; ok {
			snap.Providers[i].Allowed = updated.Allowed
		}
	}
}

// providerQuotaAllowsBucket reports whether the pre-flight AI provider pace-line
// quota permits launching a preset whose agent maps to bucket ("google", "codex",
// "anthropic"). Fails open when provider quotas are unavailable or unconfigured.
func (d *Daemon) providerQuotaAllowsBucket(ctx context.Context, bucket string) (bool, string) {
	bucket = strings.TrimSpace(bucket)
	if bucket == "" {
		return true, ""
	}
	// Unit tests without an injected probe and outside daemon.Run() do not shell
	// out to any host-installed ailang-ops binary.
	if d.providerQuotaProbe == nil && !d.providerQuotaEnabled {
		return true, ""
	}
	snap, byBucket := d.getProviderQuotas(ctx, false)
	if !snap.Available || len(byBucket) == 0 {
		return true, ""
	}
	item, ok := byBucket[bucket]
	if !ok {
		return true, ""
	}
	if d.providerQuotaItemAllowed(item) {
		return true, ""
	}
	reason := strings.TrimSpace(item.Reason)
	if reason == "" {
		if item.State == "over" {
			reason = fmt.Sprintf("%s provider over daily pace line", item.Label)
		} else {
			reason = fmt.Sprintf("%s provider quota state is %q (enforced)", item.Label, item.State)
		}
	}
	return false, reason
}

// handleSurfaceProviderQuotas serves GET /surface/provider-quotas.json behind approvalRoute.
func (d *Daemon) handleSurfaceProviderQuotas(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	forceRefresh := false
	if r.URL.RawQuery != "" {
		q := r.URL.Query()
		for k := range q {
			if k != "refresh" {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
				return
			}
		}
		v := strings.TrimSpace(q.Get("refresh"))
		if v != "" && v != "0" && v != "1" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "refresh must be 1 or 0")
			return
		}
		forceRefresh = v == "1"
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "provider quotas endpoint does not accept cookies or authorization headers")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), providerQuotaProbeTimeout+2*time.Second)
	defer cancel()
	snap, _ := d.getProviderQuotas(ctx, forceRefresh)
	writeApprovalJSON(w, http.StatusOK, snap)
}
