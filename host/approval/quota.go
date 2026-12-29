package approval

// Pure multi-window quota, circuit-breaker, cron expression, and schedule specification
// domain types and evaluation laws.
// Pure: standard library only, no I/O, no clock, no randomness (coding standard S2).

import (
	"errors"
	"fmt"
	"math"
	"path"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ScheduleSchema is the closed JSON schema of a standing schedule specification.
	ScheduleSchema = "world/schedule/v1"

	// Trigger kinds for ScheduleSpec.
	TriggerCron     = "cron"
	TriggerInterval = "interval"
	TriggerEvent    = "event"

	// Overlap policies for ScheduleSpec.
	OverlapSkip = "skip"

	// Branch modes for ScheduleSpec.
	BranchModeFresh    = "fresh"
	BranchModeContinue = "continue"

	// Delivery modes for ScheduleSpec.
	DeliveryModeWorktreeOnly     = "worktree_only"
	DeliveryModeAutoDraftPR      = "auto_draft_pr"
	DeliveryModeAutoMergeOnGreen = "auto_merge_on_green_ci"

	// Routing modes for ScheduleSpec.
	RoutingModeOrdered            = "ordered"
	RoutingModeCloudFirstHeadroom = "cloud_first_headroom"
	RoutingModeMostHeadroom       = "most_headroom"

	// maxCronSearchDays bounds CronExpr.NextAfter so it never loops indefinitely.
	maxCronSearchDays = 366

	// maxMissionBranchLen caps explicit mission branch names.
	maxMissionBranchLen = 200

	// maxFallbackPresets caps ScheduleSpec.FallbackPresets.
	maxFallbackPresets = 4

	// maxMinFreeMemoryMB caps ScheduleSpec.MinFreeMemoryMB (64 GiB).
	maxMinFreeMemoryMB int64 = 65536

	// maxOutboxInboxes caps ScheduleSpec.OutboxInboxes.
	maxOutboxInboxes = 16
)

var outboxInboxPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// isValidOutboxInbox reports whether inbox conforms to the strict outbox inbox grammar.
func isValidOutboxInbox(inbox string) bool {
	return outboxInboxPattern.MatchString(inbox)
}

var (
	ErrQuotaInvalid    = errors.New("approval: quota: invalid quota policy")
	ErrBreakerInvalid  = errors.New("approval: breaker: invalid circuit breaker policy")
	ErrCronInvalid     = errors.New("approval: cron: invalid cron expression")
	ErrScheduleInvalid = errors.New("approval: schedule: invalid schedule spec")
)

// QuotaWindow bounds runs and USD cost within a single time window.
// Zero means unbounded for that dimension; negative values are refused.
type QuotaWindow struct {
	MaxRuns    int     `json:"max_runs,omitempty"`
	MaxCostUSD float64 `json:"max_cost_usd,omitempty"`
}

// Validate checks that neither dimension is negative or non-finite.
func (w QuotaWindow) Validate(windowName string) error {
	if w.MaxRuns < 0 {
		return fmt.Errorf("%w: %s.max_runs is %d", ErrQuotaInvalid, windowName, w.MaxRuns)
	}
	if math.IsNaN(w.MaxCostUSD) || math.IsInf(w.MaxCostUSD, 0) || w.MaxCostUSD < 0 {
		return fmt.Errorf("%w: %s.max_cost_usd is %v", ErrQuotaInvalid, windowName, w.MaxCostUSD)
	}
	return nil
}

// QuotaPolicy enforces AND-semantics across daily, weekly, and monthly windows.
type QuotaPolicy struct {
	Daily   QuotaWindow `json:"daily,omitempty"`
	Weekly  QuotaWindow `json:"weekly,omitempty"`
	Monthly QuotaWindow `json:"monthly,omitempty"`
}

// Validate verifies all three quota windows.
func (p QuotaPolicy) Validate() error {
	if err := p.Daily.Validate("daily"); err != nil {
		return err
	}
	if err := p.Weekly.Validate("weekly"); err != nil {
		return err
	}
	if err := p.Monthly.Validate("monthly"); err != nil {
		return err
	}
	return nil
}

// QuotaUsage carries the observed run counts and USD spend across each rolling window.
type QuotaUsage struct {
	DailyRuns      int     `json:"daily_runs"`
	WeeklyRuns     int     `json:"weekly_runs"`
	MonthlyRuns    int     `json:"monthly_runs"`
	DailyCostUSD   float64 `json:"daily_cost_usd"`
	WeeklyCostUSD  float64 `json:"weekly_cost_usd"`
	MonthlyCostUSD float64 `json:"monthly_cost_usd"`
}

// QuotaCheckResult is the outcome of evaluating a QuotaPolicy against QuotaUsage.
type QuotaCheckResult struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
	Window  string `json:"window,omitempty"`
}

// EvaluateQuota checks daily, weekly, and monthly run and USD cost limits using AND-semantics.
// Every configured (non-zero) limit must have room for another run; otherwise the first exceeded
// window is reported with a clear reason.
func EvaluateQuota(policy QuotaPolicy, usage QuotaUsage) QuotaCheckResult {
	if err := policy.Validate(); err != nil {
		return QuotaCheckResult{Allowed: false, Reason: err.Error()}
	}
	windows := []struct {
		name  string
		limit QuotaWindow
		runs  int
		cost  float64
	}{
		{"daily", policy.Daily, usage.DailyRuns, usage.DailyCostUSD},
		{"weekly", policy.Weekly, usage.WeeklyRuns, usage.WeeklyCostUSD},
		{"monthly", policy.Monthly, usage.MonthlyRuns, usage.MonthlyCostUSD},
	}
	for _, w := range windows {
		if w.runs < 0 {
			return QuotaCheckResult{
				Allowed: false,
				Window:  w.name,
				Reason:  fmt.Sprintf("%s usage runs is negative (%d)", w.name, w.runs),
			}
		}
		if math.IsNaN(w.cost) || math.IsInf(w.cost, 0) || w.cost < 0 {
			return QuotaCheckResult{
				Allowed: false,
				Window:  w.name,
				Reason:  fmt.Sprintf("%s usage cost_usd is invalid (%v)", w.name, w.cost),
			}
		}
		if w.limit.MaxRuns > 0 && w.runs >= w.limit.MaxRuns {
			return QuotaCheckResult{
				Allowed: false,
				Window:  w.name,
				Reason:  fmt.Sprintf("%s run quota reached (%d/%d)", w.name, w.runs, w.limit.MaxRuns),
			}
		}
		if w.limit.MaxCostUSD > 0 && w.cost >= w.limit.MaxCostUSD {
			return QuotaCheckResult{
				Allowed: false,
				Window:  w.name,
				Reason:  fmt.Sprintf("%s cost quota reached ($%.2f/$%.2f)", w.name, w.cost, w.limit.MaxCostUSD),
			}
		}
	}
	return QuotaCheckResult{Allowed: true}
}

// CircuitBreakerPolicy configures automatic failure backoff and drift protection.
type CircuitBreakerPolicy struct {
	MaxConsecutiveFailures int   `json:"max_consecutive_failures,omitempty"`
	CooldownSeconds        int64 `json:"cooldown_seconds,omitempty"`
	PauseOnDrift           bool  `json:"pause_on_drift,omitempty"`
}

// Validate refuses negative circuit-breaker thresholds.
func (p CircuitBreakerPolicy) Validate() error {
	if p.MaxConsecutiveFailures < 0 {
		return fmt.Errorf("%w: max_consecutive_failures is %d", ErrBreakerInvalid, p.MaxConsecutiveFailures)
	}
	if p.CooldownSeconds < 0 {
		return fmt.Errorf("%w: cooldown_seconds is %d", ErrBreakerInvalid, p.CooldownSeconds)
	}
	return nil
}

// CircuitBreakerState tracks runtime failure streaks, pause status, and cooldown timestamps.
type CircuitBreakerState struct {
	ConsecutiveFailures int    `json:"consecutive_failures"`
	Paused              bool   `json:"paused"`
	PauseReason         string `json:"pause_reason,omitempty"`
	PausedAtUnix        int64  `json:"paused_at_unix,omitempty"`
	CooldownUntilUnix   int64  `json:"cooldown_until_unix,omitempty"`
}

// EvaluateCircuitBreaker reports whether a schedule may execute given its breaker policy,
// current state, whether the bound preset has drifted, and the current UTC unix timestamp.
func EvaluateCircuitBreaker(policy CircuitBreakerPolicy, state CircuitBreakerState, presetDrifted bool, nowUnix int64) (allowed bool, reason string) {
	if err := policy.Validate(); err != nil {
		return false, err.Error()
	}
	if state.Paused {
		if state.PauseReason != "" {
			return false, state.PauseReason
		}
		return false, "circuit breaker is paused"
	}
	if presetDrifted && policy.PauseOnDrift {
		return false, "preset digest drifted"
	}
	if state.CooldownUntilUnix > 0 && nowUnix < state.CooldownUntilUnix {
		return false, fmt.Sprintf("circuit breaker cooldown active (%ds remaining)", state.CooldownUntilUnix-nowUnix)
	}
	if policy.MaxConsecutiveFailures > 0 && state.ConsecutiveFailures >= policy.MaxConsecutiveFailures {
		return false, fmt.Sprintf("consecutive failure limit reached (%d/%d)", state.ConsecutiveFailures, policy.MaxConsecutiveFailures)
	}
	return true, ""
}

// RecordOutcome advances CircuitBreakerState after a run finishes.
// On success, ConsecutiveFailures and CooldownUntilUnix reset to 0.
// On failure, ConsecutiveFailures increments, CooldownUntilUnix is set when configured,
// and the breaker auto-pauses when ConsecutiveFailures >= MaxConsecutiveFailures.
func RecordOutcome(policy CircuitBreakerPolicy, state CircuitBreakerState, succeeded bool, errReason string, nowUnix int64) CircuitBreakerState {
	next := state
	if succeeded {
		next.ConsecutiveFailures = 0
		next.CooldownUntilUnix = 0
		return next
	}
	next.ConsecutiveFailures++
	if policy.CooldownSeconds > 0 {
		next.CooldownUntilUnix = nowUnix + policy.CooldownSeconds
	}
	if policy.MaxConsecutiveFailures > 0 && next.ConsecutiveFailures >= policy.MaxConsecutiveFailures {
		next.Paused = true
		next.PausedAtUnix = nowUnix
		if errReason != "" {
			next.PauseReason = fmt.Sprintf("auto-paused after %d consecutive failures: %s", next.ConsecutiveFailures, errReason)
		} else {
			next.PauseReason = fmt.Sprintf("auto-paused after %d consecutive failures", next.ConsecutiveFailures)
		}
	}
	return next
}

// CronExpr is a parsed 5-field cron expression (minute, hour, dom, month, dow) evaluated in UTC.
type CronExpr struct {
	raw     string
	minutes uint64 // bits 0..59
	hours   uint32 // bits 0..23
	dom     uint32 // bits 1..31
	months  uint16 // bits 1..12
	dow     uint8  // bits 0..6 (0 = Sunday)
	domWild bool
	dowWild bool
}

// String returns the original cron expression string.
func (c *CronExpr) String() string {
	if c == nil {
		return ""
	}
	return c.raw
}

// ParseCron parses a 5-field cron expression ("minute hour dom month dow") or one of
// the shorthands @hourly, @daily, @weekly.
func ParseCron(expr string) (*CronExpr, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: empty expression", ErrCronInvalid)
	}
	expanded := trimmed
	switch trimmed {
	case "@hourly":
		expanded = "0 * * * *"
	case "@daily":
		expanded = "0 0 * * *"
	case "@weekly":
		expanded = "0 0 * * 0"
	}
	fields := strings.Fields(expanded)
	if len(fields) != 5 {
		return nil, fmt.Errorf("%w: %q must have 5 fields, got %d", ErrCronInvalid, expr, len(fields))
	}

	mins, _, err := parseCronField(fields[0], 0, 59, false)
	if err != nil {
		return nil, fmt.Errorf("%w: minute: %v", ErrCronInvalid, err)
	}
	hrs, _, err := parseCronField(fields[1], 0, 23, false)
	if err != nil {
		return nil, fmt.Errorf("%w: hour: %v", ErrCronInvalid, err)
	}
	dom, domWild, err := parseCronField(fields[2], 1, 31, false)
	if err != nil {
		return nil, fmt.Errorf("%w: dom: %v", ErrCronInvalid, err)
	}
	months, _, err := parseCronField(fields[3], 1, 12, false)
	if err != nil {
		return nil, fmt.Errorf("%w: month: %v", ErrCronInvalid, err)
	}
	dow, dowWild, err := parseCronField(fields[4], 0, 6, true)
	if err != nil {
		return nil, fmt.Errorf("%w: dow: %v", ErrCronInvalid, err)
	}

	return &CronExpr{
		raw:     trimmed,
		minutes: mins,
		hours:   uint32(hrs),
		dom:     uint32(dom),
		months:  uint16(months),
		dow:     uint8(dow),
		domWild: domWild,
		dowWild: dowWild,
	}, nil
}

func parseCronField(field string, minVal, maxVal int, allowSevenAsZero bool) (mask uint64, wildcard bool, err error) {
	if field == "*" {
		for v := minVal; v <= maxVal; v++ {
			mask |= 1 << uint(v)
		}
		return mask, true, nil
	}
	parts := strings.Split(field, ",")
	for _, part := range parts {
		if part == "" {
			return 0, false, fmt.Errorf("empty list item in %q", field)
		}
		step := 1
		rangePart := part
		if strings.Contains(part, "/") {
			halves := strings.Split(part, "/")
			if len(halves) != 2 || halves[0] == "" || halves[1] == "" {
				return 0, false, fmt.Errorf("invalid step syntax %q", part)
			}
			rangePart = halves[0]
			step, err = parseCronInt(halves[1])
			if err != nil || step <= 0 {
				return 0, false, fmt.Errorf("invalid step %q", halves[1])
			}
		}

		var start, end int
		switch {
		case rangePart == "*":
			start, end = minVal, maxVal
		case strings.Contains(rangePart, "-"):
			bounds := strings.Split(rangePart, "-")
			if len(bounds) != 2 || bounds[0] == "" || bounds[1] == "" {
				return 0, false, fmt.Errorf("invalid range %q", rangePart)
			}
			start, err = parseCronInt(bounds[0])
			if err != nil {
				return 0, false, fmt.Errorf("invalid range start %q", bounds[0])
			}
			end, err = parseCronInt(bounds[1])
			if err != nil {
				return 0, false, fmt.Errorf("invalid range end %q", bounds[1])
			}
			upperBound := maxVal
			if allowSevenAsZero {
				upperBound = 7
			}
			if start < minVal || start > upperBound || end < minVal || end > upperBound || start > end {
				return 0, false, fmt.Errorf("range %q out of bounds [%d..%d]", rangePart, minVal, maxVal)
			}
		default:
			v, err := parseCronInt(rangePart)
			if err != nil {
				return 0, false, fmt.Errorf("invalid value %q", rangePart)
			}
			upperBound := maxVal
			if allowSevenAsZero {
				upperBound = 7
			}
			if v < minVal || v > upperBound {
				return 0, false, fmt.Errorf("value %d out of bounds [%d..%d]", v, minVal, maxVal)
			}
			if strings.Contains(part, "/") {
				start, end = v, maxVal
				if allowSevenAsZero && v == 7 {
					start = 0
				}
			} else {
				start, end = v, v
			}
		}

		for v := start; v <= end; v += step {
			bit := v
			if allowSevenAsZero && bit == 7 {
				bit = 0
			}
			mask |= 1 << uint(bit)
		}
	}
	if mask == 0 {
		return 0, false, fmt.Errorf("field %q matched no values", field)
	}
	return mask, false, nil
}

func parseCronInt(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("non-digit in %q", s)
		}
	}
	return strconv.Atoi(s)
}

func (c *CronExpr) matchesDay(u time.Time) bool {
	domMatch := (c.dom & (1 << uint(u.Day()))) != 0
	dowMatch := (c.dow & (1 << uint(u.Weekday()))) != 0
	if !c.domWild && !c.dowWild {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

// Matches reports whether t (evaluated in UTC) matches the cron expression.
func (c *CronExpr) Matches(t time.Time) bool {
	if c == nil {
		return false
	}
	u := t.UTC()
	if (c.months & (1 << uint(u.Month()))) == 0 {
		return false
	}
	if !c.matchesDay(u) {
		return false
	}
	if (c.hours & (1 << uint(u.Hour()))) == 0 {
		return false
	}
	return (c.minutes & (1 << uint(u.Minute()))) != 0
}

// NextAfter returns the earliest UTC minute strictly after t that matches c,
// searching up to 366 days ahead so it never loops indefinitely.
func (c *CronExpr) NextAfter(t time.Time) (time.Time, bool) {
	if c == nil {
		return time.Time{}, false
	}
	cur := t.UTC().Truncate(time.Minute).Add(time.Minute)
	limit := cur.Add(maxCronSearchDays * 24 * time.Hour)

	for !cur.After(limit) {
		if (c.months & (1 << uint(cur.Month()))) == 0 {
			cur = time.Date(cur.Year(), cur.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			continue
		}
		if !c.matchesDay(cur) {
			cur = time.Date(cur.Year(), cur.Month(), cur.Day()+1, 0, 0, 0, 0, time.UTC)
			continue
		}
		if (c.hours & (1 << uint(cur.Hour()))) == 0 {
			cur = time.Date(cur.Year(), cur.Month(), cur.Day(), cur.Hour()+1, 0, 0, 0, time.UTC)
			continue
		}
		if (c.minutes & (1 << uint(cur.Minute()))) == 0 {
			cur = cur.Add(time.Minute)
			continue
		}
		return cur, true
	}
	return time.Time{}, false
}

// DeliveryGuardrails bounds what a scheduled episode may auto-deliver (especially auto-merge).
type DeliveryGuardrails struct {
	AllowedPaths    []string `json:"allowed_paths,omitempty"`
	MaxFiles        int      `json:"max_files,omitempty"`
	MaxChangedLines int      `json:"max_changed_lines,omitempty"`
	RequireGreenCI  bool     `json:"require_green_ci,omitempty"`
}

// Validate checks that delivery guardrail thresholds and allowed path patterns are well-formed.
func (g DeliveryGuardrails) Validate() error {
	if g.MaxFiles < 0 {
		return fmt.Errorf("%w: delivery_guardrails.max_files is %d", ErrScheduleInvalid, g.MaxFiles)
	}
	if g.MaxChangedLines < 0 {
		return fmt.Errorf("%w: delivery_guardrails.max_changed_lines is %d", ErrScheduleInvalid, g.MaxChangedLines)
	}
	for i, pat := range g.AllowedPaths {
		if err := validateDeliveryPathPattern(pat); err != nil {
			return fmt.Errorf("%w: delivery_guardrails.allowed_paths[%d]: %v", ErrScheduleInvalid, i, err)
		}
	}
	return nil
}

func validateDeliveryPathPattern(pat string) error {
	if pat == "" || strings.TrimSpace(pat) != pat {
		return fmt.Errorf("pattern %q must be non-empty without surrounding whitespace", pat)
	}
	if strings.HasPrefix(pat, "/") || strings.Contains(pat, `\`) {
		return fmt.Errorf("pattern %q must be a relative slash path", pat)
	}
	for _, seg := range strings.Split(pat, "/") {
		if seg == ".." {
			return fmt.Errorf("pattern %q must not contain '..'", pat)
		}
	}
	// Verify any non-** segment is syntactically valid for path.Match.
	for _, seg := range strings.Split(pat, "/") {
		if seg == "" || seg == "**" {
			continue
		}
		if _, err := path.Match(seg, "x"); err != nil {
			return fmt.Errorf("invalid glob segment %q in %q: %v", seg, pat, err)
		}
	}
	return nil
}

// EvaluateDeliveryGuardrails enforces path, file-count, changed-line, and green-CI
// guardrails before host-side autonomous delivery proceeds.
func EvaluateDeliveryGuardrails(g DeliveryGuardrails, changedFiles []string, changedLines int, ciGreen bool) (allowed bool, reason string) {
	if err := g.Validate(); err != nil {
		return false, err.Error()
	}
	if changedLines < 0 {
		return false, fmt.Sprintf("changed lines is negative (%d)", changedLines)
	}
	if g.MaxFiles > 0 && len(changedFiles) > g.MaxFiles {
		return false, fmt.Sprintf("changed file count %d exceeds max_files %d", len(changedFiles), g.MaxFiles)
	}
	if g.MaxChangedLines > 0 && changedLines > g.MaxChangedLines {
		return false, fmt.Sprintf("changed lines %d exceeds max_changed_lines %d", changedLines, g.MaxChangedLines)
	}
	if len(g.AllowedPaths) > 0 {
		for _, f := range changedFiles {
			clean, ok := cleanDeliveryFilePath(f)
			if !ok {
				return false, fmt.Sprintf("invalid changed file path %q", f)
			}
			matched := false
			for _, pat := range g.AllowedPaths {
				if matchDeliveryPath(pat, clean) {
					matched = true
					break
				}
			}
			if !matched {
				return false, fmt.Sprintf("changed path %q is outside allowed_paths", f)
			}
		}
	}
	if g.RequireGreenCI && !ciGreen {
		return false, "CI is not green (require_green_ci)"
	}
	return true, ""
}

func cleanDeliveryFilePath(raw string) (string, bool) {
	if raw == "" || strings.HasPrefix(raw, "/") || strings.Contains(raw, `\`) || strings.ContainsRune(raw, 0) {
		return "", false
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == ".." {
			return "", false
		}
	}
	clean := path.Clean(raw)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", false
	}
	return clean, true
}

func matchDeliveryPath(pattern, cleanPath string) bool {
	if strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(cleanPath, pattern)
	}
	if !strings.Contains(pattern, "**") {
		ok, err := path.Match(pattern, cleanPath)
		return err == nil && ok
	}
	patSegs := strings.Split(pattern, "/")
	pathSegs := strings.Split(cleanPath, "/")
	return matchSegments(patSegs, pathSegs)
}

func matchSegments(patSegs, pathSegs []string) bool {
	if len(patSegs) == 0 {
		return len(pathSegs) == 0
	}
	if patSegs[0] == "**" {
		// "**" matches zero or more path segments.
		if matchSegments(patSegs[1:], pathSegs) {
			return true
		}
		if len(pathSegs) > 0 {
			return matchSegments(patSegs, pathSegs[1:])
		}
		return false
	}
	if len(pathSegs) == 0 {
		return false
	}
	ok, err := path.Match(patSegs[0], pathSegs[0])
	if err != nil || !ok {
		return false
	}
	return matchSegments(patSegs[1:], pathSegs[1:])
}

func isValidMissionBranch(branch string) bool {
	if len(branch) == 0 || len(branch) > maxMissionBranchLen {
		return false
	}
	if strings.HasPrefix(branch, "-") || strings.HasPrefix(branch, "/") || strings.HasSuffix(branch, "/") {
		return false
	}
	if strings.Contains(branch, "..") || strings.Contains(branch, "//") || strings.Contains(branch, "@{") {
		return false
	}
	if strings.HasSuffix(branch, ".lock") {
		return false
	}
	for i := 0; i < len(branch); i++ {
		c := branch[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '.' || c == '_' || c == '-' || c == '/'
		if !ok {
			return false
		}
	}
	for _, seg := range strings.Split(branch, "/") {
		if seg == "" || strings.HasPrefix(seg, ".") || strings.HasSuffix(seg, ".") {
			return false
		}
	}
	return true
}

// ScheduleSpec defines a standing recurring or event-triggered agent schedule.
type ScheduleSpec struct {
	Schema                    string               `json:"schema"`
	ID                        string               `json:"id"`
	Name                      string               `json:"name"`
	Preset                    string               `json:"preset"`
	PresetSHA256              string               `json:"preset_sha256,omitempty"`
	FallbackPresets           []string             `json:"fallback_presets,omitempty"`
	RoutingMode               string               `json:"routing_mode,omitempty"` // "" | "ordered" | "cloud_first_headroom" | "most_headroom"
	MinFreeMemoryMB           int64                `json:"min_free_memory_mb,omitempty"`
	Task                      string               `json:"task"`
	TriggerKind               string               `json:"trigger_kind"` // "cron" | "interval" | "event"
	CronExpr                  string               `json:"cron_expr,omitempty"`
	EverySeconds              int64                `json:"every_seconds,omitempty"`
	EventSource               string               `json:"event_source,omitempty"`
	Agent                     string               `json:"agent,omitempty"`
	Model                     string               `json:"model,omitempty"`
	AllowAutonomous           bool                 `json:"allow_autonomous,omitempty"`
	PauseUntilFinished        bool                 `json:"pause_until_finished,omitempty"`
	SkipWithoutOpenBadUINotes bool                 `json:"skip_without_open_bad_ui_notes,omitempty"`
	BranchMode                string               `json:"branch_mode,omitempty"`         // "" | "fresh" | "continue"
	MissionBranch             string               `json:"mission_branch,omitempty"`      // optional explicit branch; defaults to "world/mission/" + ID
	DeliveryMode              string               `json:"delivery_mode,omitempty"`       // "" | "worktree_only" | "auto_draft_pr" | "auto_merge_on_green_ci"
	DeliveryGuardrails        DeliveryGuardrails   `json:"delivery_guardrails,omitempty"` // guardrails for autonomous delivery
	Quotas                    QuotaPolicy          `json:"quotas,omitempty"`
	CircuitBreaker            CircuitBreakerPolicy `json:"circuit_breaker,omitempty"`
	OverlapPolicy             string               `json:"overlap_policy,omitempty"` // "skip" default
	OutboxInboxes             []string             `json:"outbox_inboxes,omitempty"` // optional allowlist of target ailang-messages inboxes
	FeedbackInbox             string               `json:"feedback_inbox,omitempty"` // optional target inbox for escalations (defaults to "user" when allowlisted)
}

// Validate checks every structural, trigger, quota, and circuit-breaker invariant on s.
func (s ScheduleSpec) Validate() error {
	if s.Schema != ScheduleSchema {
		return fmt.Errorf("%w: schema is %q, want %q", ErrSchema, s.Schema, ScheduleSchema)
	}
	if err := stringLeaves(reflect.ValueOf(s), "", func(path, val string) error {
		if !utf8.ValidString(val) || strings.ContainsRune(val, 0) {
			return fmt.Errorf("%w: %s", ErrString, path)
		}
		return nil
	}); err != nil {
		return err
	}
	if !episodePattern.MatchString(s.ID) {
		return fmt.Errorf("%w: bad id %q", ErrScheduleInvalid, s.ID)
	}
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrScheduleInvalid)
	}
	if len(s.Preset) == 0 || len(s.Preset) > maxAllowancePresetNameLen || !episodePattern.MatchString(s.Preset) {
		return fmt.Errorf("%w: bad preset %q", ErrScheduleInvalid, s.Preset)
	}
	if s.PresetSHA256 != "" && !isLowerHex64(s.PresetSHA256) {
		return fmt.Errorf("%w: preset_sha256 must be 64 lowercase hex", ErrScheduleInvalid)
	}
	if len(s.FallbackPresets) > maxFallbackPresets {
		return fmt.Errorf("%w: fallback_presets has %d entries, max %d", ErrScheduleInvalid, len(s.FallbackPresets), maxFallbackPresets)
	}
	if len(s.FallbackPresets) > 0 {
		seen := make(map[string]struct{}, len(s.FallbackPresets))
		for i, fb := range s.FallbackPresets {
			if len(fb) == 0 || len(fb) > maxAllowancePresetNameLen || !episodePattern.MatchString(fb) {
				return fmt.Errorf("%w: fallback_presets[%d]: bad preset %q", ErrScheduleInvalid, i, fb)
			}
			if fb == s.Preset {
				return fmt.Errorf("%w: fallback_presets[%d]: %q duplicates primary preset", ErrScheduleInvalid, i, fb)
			}
			if _, dup := seen[fb]; dup {
				return fmt.Errorf("%w: fallback_presets[%d]: duplicate preset %q", ErrScheduleInvalid, i, fb)
			}
			seen[fb] = struct{}{}
		}
	}
	if s.MinFreeMemoryMB < 0 || s.MinFreeMemoryMB > maxMinFreeMemoryMB {
		return fmt.Errorf("%w: min_free_memory_mb is %d, must be in [0, %d]", ErrScheduleInvalid, s.MinFreeMemoryMB, maxMinFreeMemoryMB)
	}
	if strings.TrimSpace(s.Task) == "" {
		return fmt.Errorf("%w: task is required", ErrScheduleInvalid)
	}

	switch s.TriggerKind {
	case TriggerCron:
		if strings.TrimSpace(s.CronExpr) == "" {
			return fmt.Errorf("%w: cron trigger requires cron_expr", ErrScheduleInvalid)
		}
		if _, err := ParseCron(s.CronExpr); err != nil {
			return err
		}
		if s.EverySeconds != 0 {
			return fmt.Errorf("%w: cron trigger must not set every_seconds", ErrScheduleInvalid)
		}
		if s.EventSource != "" {
			return fmt.Errorf("%w: cron trigger must not set event_source", ErrScheduleInvalid)
		}
	case TriggerInterval:
		if s.EverySeconds <= 0 {
			return fmt.Errorf("%w: interval trigger requires every_seconds > 0", ErrScheduleInvalid)
		}
		if s.CronExpr != "" {
			return fmt.Errorf("%w: interval trigger must not set cron_expr", ErrScheduleInvalid)
		}
		if s.EventSource != "" {
			return fmt.Errorf("%w: interval trigger must not set event_source", ErrScheduleInvalid)
		}
	case TriggerEvent:
		if strings.TrimSpace(s.EventSource) == "" {
			return fmt.Errorf("%w: event trigger requires event_source", ErrScheduleInvalid)
		}
		if s.CronExpr != "" {
			return fmt.Errorf("%w: event trigger must not set cron_expr", ErrScheduleInvalid)
		}
		if s.EverySeconds != 0 {
			return fmt.Errorf("%w: event trigger must not set every_seconds", ErrScheduleInvalid)
		}
	default:
		return fmt.Errorf("%w: unknown trigger_kind %q", ErrScheduleInvalid, s.TriggerKind)
	}

	if s.OverlapPolicy != "" && s.OverlapPolicy != OverlapSkip {
		return fmt.Errorf("%w: unsupported overlap_policy %q", ErrScheduleInvalid, s.OverlapPolicy)
	}
	switch s.RoutingMode {
	case "", RoutingModeOrdered, RoutingModeCloudFirstHeadroom, RoutingModeMostHeadroom:
	default:
		return fmt.Errorf("%w: unsupported routing_mode %q", ErrScheduleInvalid, s.RoutingMode)
	}
	switch s.BranchMode {
	case "", BranchModeFresh, BranchModeContinue:
	default:
		return fmt.Errorf("%w: unsupported branch_mode %q", ErrScheduleInvalid, s.BranchMode)
	}
	if s.MissionBranch != "" && !isValidMissionBranch(s.MissionBranch) {
		return fmt.Errorf("%w: invalid mission_branch %q", ErrScheduleInvalid, s.MissionBranch)
	}
	switch s.DeliveryMode {
	case "", DeliveryModeWorktreeOnly, DeliveryModeAutoDraftPR, DeliveryModeAutoMergeOnGreen:
	default:
		return fmt.Errorf("%w: unsupported delivery_mode %q", ErrScheduleInvalid, s.DeliveryMode)
	}
	if err := s.DeliveryGuardrails.Validate(); err != nil {
		return err
	}
	if err := s.Quotas.Validate(); err != nil {
		return err
	}
	if err := s.CircuitBreaker.Validate(); err != nil {
		return err
	}
	if len(s.OutboxInboxes) > maxOutboxInboxes {
		return fmt.Errorf("%w: outbox_inboxes has %d entries, max %d", ErrScheduleInvalid, len(s.OutboxInboxes), maxOutboxInboxes)
	}
	if len(s.OutboxInboxes) > 0 {
		seen := make(map[string]struct{}, len(s.OutboxInboxes))
		for i, inbox := range s.OutboxInboxes {
			if !isValidOutboxInbox(inbox) {
				return fmt.Errorf("%w: outbox_inboxes[%d]: invalid inbox %q", ErrScheduleInvalid, i, inbox)
			}
			if _, dup := seen[inbox]; dup {
				return fmt.Errorf("%w: outbox_inboxes[%d]: duplicate inbox %q", ErrScheduleInvalid, i, inbox)
			}
			seen[inbox] = struct{}{}
		}
	}
	if s.FeedbackInbox != "" && !isValidOutboxInbox(s.FeedbackInbox) {
		return fmt.Errorf("%w: invalid feedback_inbox %q", ErrScheduleInvalid, s.FeedbackInbox)
	}
	return nil
}
