package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
)

const defaultScheduleDaemonAddr = "127.0.0.1:7644"

var scheduleRunNowHTTPClient = &http.Client{Timeout: 60 * time.Second}

const scheduleHelp = `usage: ailang-worldd schedule <list|add|pause|resume|remove|run-now> [flags]

Manage standing schedules and multi-window quotas (<worldDir>/schedules.json):
  ailang-worldd schedule list [--schedules-file P] [--json]
  ailang-worldd schedule add --file <schedule.json> [--schedules-file P] [--json]
  ailang-worldd schedule add --id <id> --name <name> --preset <preset> --task <text>
      (--cron "<expr>" | --every <seconds>)
      [--fallback-preset P]... [--min-free-memory-mb MB]
      [--max-day N] [--max-week N] [--max-month N]
      [--max-cost-day USD] [--max-cost-week USD] [--max-cost-month USD]
      [--allow-autonomous] [--schedules-file P] [--json]
  ailang-worldd schedule pause <id> [--reason TEXT] [--schedules-file P] [--json]
  ailang-worldd schedule resume <id> [--schedules-file P] [--json]
  ailang-worldd schedule remove <id> [--schedules-file P] [--json]
  ailang-worldd schedule run-now <id> [--schedules-file P] [--presets-dir D] [--addr HOST:PORT]

awaiting_review: the listed episode needs review before the next scheduled run.
blocked: the schedule was due and was not launched; kind and detail say why (awaiting_review, overlap, cooldown, quota, breaker_limit, allowance, exec_profile, claude_token)
claude_token means the daemon needs CLAUDE_CODE_OAUTH_TOKEN. Run claude setup-token and save the export in ~/.config/ailang/secrets.env with mode 600.
exec_profile means the preset names an exec profile left out at startup that is still being retried.
A host path that did not resolve is retried every minute for up to 24 hours after startup; once it resolves the profile is probed once.
If that probe fails, or the profile file was edited, restart serve to load it.
`

func defaultSchedulesFile() string {
	return filepath.Join(filepath.Dir(filepath.Clean(defaultWorldPaths().db)), "schedules.json")
}

func runSchedule(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}
	switch args[0] {
	case "list":
		return runScheduleList(args[1:], stdout, stderr, env)
	case "add":
		return runScheduleAdd(args[1:], stdout, stderr, env)
	case "pause":
		return runScheduleSetPaused(args[1:], true, stdout, stderr, env)
	case "resume":
		return runScheduleSetPaused(args[1:], false, stdout, stderr, env)
	case "remove":
		return runScheduleRemove(args[1:], stdout, stderr)
	case "run-now":
		return runScheduleRunNow(args[1:], stdout, stderr, env)
	case "--help", "-help", "-h", "help":
		fmt.Fprint(stdout, scheduleHelp)
		return exitOK
	default:
		fmt.Fprintf(stderr, "ailang-worldd schedule: unknown subcommand %q\n\n", args[0])
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}
}

type scheduleCLIItem struct {
	AwaitingReviewEpisode string `json:"awaiting_review_episode,omitempty"`
	LastDeliveryStatus    string `json:"last_delivery_status,omitempty"`
	LastPRNumber          int    `json:"last_pr_number,omitempty"`

	Blocked       schedule.BlockState          `json:"blocked,omitzero"`
	Spec          approval.ScheduleSpec        `json:"spec"`
	Paused        bool                         `json:"paused"`
	PauseReason   string                       `json:"pause_reason,omitempty"`
	Breaker       approval.CircuitBreakerState `json:"breaker"`
	ActiveEpisode string                       `json:"active_episode,omitempty"`
	LastRunAtUnix int64                        `json:"last_run_at_unix,omitempty"`
	LastOutcome   string                       `json:"last_outcome,omitempty"`
	NextRunAtUnix int64                        `json:"next_run_at_unix,omitempty"`
	Usage         approval.QuotaUsage          `json:"usage"`
	Autonomy      schedule.AutonomySummary     `json:"autonomy"`
}

func makeScheduleCLIItem(st *schedule.Store, rec schedule.ScheduleRecord, now time.Time) scheduleCLIItem {
	return scheduleCLIItem{
		AwaitingReviewEpisode: rec.AwaitingReviewEpisode,
		LastDeliveryStatus:    rec.LastDeliveryStatus,
		LastPRNumber:          rec.LastPRNumber,

		Blocked:       rec.Blocked,
		Spec:          rec.Spec,
		Paused:        rec.Paused,
		PauseReason:   rec.PauseReason,
		Breaker:       rec.Breaker,
		ActiveEpisode: rec.ActiveEpisode,
		LastRunAtUnix: rec.LastRunAtUnix,
		LastOutcome:   rec.LastOutcome,
		NextRunAtUnix: rec.NextRunAtUnix,
		Usage:         st.Usage(rec.Spec.ID, now),
		Autonomy:      st.AutonomySummary(rec.Spec.ID, now, schedule.DefaultAutonomyWindowDays),
	}
}

func runScheduleList(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	fs := flag.NewFlagSet("ailang-worldd schedule list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	schedFile := fs.String("schedules-file", defaultSchedulesFile(), "path to schedules.json")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, scheduleHelp)
			return exitOK
		}
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}

	st, err := schedule.Open(*schedFile)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule list: %v\n", err)
		return exitFatal
	}
	now := time.Unix(env.now(), 0).UTC()
	recs := st.List()
	items := make([]scheduleCLIItem, 0, len(recs))
	for _, r := range recs {
		items = append(items, makeScheduleCLIItem(st, r, now))
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(items)
		return exitOK
	}
	if len(items) == 0 {
		fmt.Fprintln(stdout, "no schedules configured")
		return exitOK
	}
	for _, it := range items {
		state := "active"
		if it.Paused {
			state = "paused"
		} else if it.AwaitingReviewEpisode != "" {
			state = "awaiting_review"
		}
		trigger := it.Spec.TriggerKind
		switch it.Spec.TriggerKind {
		case approval.TriggerCron:
			trigger = "cron:" + it.Spec.CronExpr
		case approval.TriggerInterval:
			trigger = fmt.Sprintf("every:%ds", it.Spec.EverySeconds)
		case approval.TriggerEvent:
			trigger = "event:" + it.Spec.EventSource
		}
		harmSuffix := ""
		if it.Autonomy.TotalRuns() > 0 {
			harmSuffix = fmt.Sprintf(" harm(%dd)=H0:%d/H1:%d/H2:%d/H3:%d streak=%d",
				it.Autonomy.WindowDays,
				it.Autonomy.CountH0, it.Autonomy.CountH1, it.Autonomy.CountH2, it.Autonomy.CountH3,
				it.Autonomy.CleanStreakH0)
			if it.Autonomy.Hint != "" {
				harmSuffix += " [" + it.Autonomy.Hint + "]"
			}
		}
		fmt.Fprintf(stdout, "%-20s %-16s %-8s %-18s today=%d/%d week=%d/%d month=%d/%d%s\n",
			it.Spec.ID, it.Spec.Preset, state, trigger,
			it.Usage.DailyRuns, it.Spec.Quotas.Daily.MaxRuns,
			it.Usage.WeeklyRuns, it.Spec.Quotas.Weekly.MaxRuns,
			it.Usage.MonthlyRuns, it.Spec.Quotas.Monthly.MaxRuns,
			harmSuffix)
		if it.AwaitingReviewEpisode != "" {
			fmt.Fprintf(stdout, "  review episode: %s\n", it.AwaitingReviewEpisode)
		}
		if it.LastDeliveryStatus == "downgraded_to_draft" {
			pr := ""
			if it.LastPRNumber > 0 {
				pr = fmt.Sprintf(" (PR #%d)", it.LastPRNumber)
			}
			fmt.Fprintf(stdout, "  last delivery: %s%s\n", it.LastDeliveryStatus, pr)
		}
		if len(it.Spec.FallbackPresets) > 0 {
			fmt.Fprintf(stdout, "  fallbacks: %s\n", strings.Join(it.Spec.FallbackPresets, ", "))
		}
		if it.Spec.MinFreeMemoryMB > 0 {
			fmt.Fprintf(stdout, "  admission: min_free_memory_mb=%d\n", it.Spec.MinFreeMemoryMB)
		}
		if it.Blocked.Kind != "" {
			fmt.Fprintf(stdout, "  blocked since %s: %s %s\n", formatUnixOrNone(it.Blocked.SinceUnix), it.Blocked.Kind, it.Blocked.Detail)
		}
	}
	return exitOK
}

type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ",") }

func (s *stringSliceFlag) Set(val string) error {
	for _, part := range strings.Split(val, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			*s = append(*s, p)
		}
	}
	return nil
}

func runScheduleAdd(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	fs := flag.NewFlagSet("ailang-worldd schedule add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	schedFile := fs.String("schedules-file", defaultSchedulesFile(), "path to schedules.json")
	specFile := fs.String("file", "", "path to schedule JSON spec file")
	id := fs.String("id", "", "schedule ID")
	name := fs.String("name", "", "human-readable schedule name")
	preset := fs.String("preset", "", "launch preset name")
	var fallbackPresets stringSliceFlag
	fs.Var(&fallbackPresets, "fallback-preset", "ordered backup preset name (repeatable or comma-separated)")
	minFreeMemoryMB := fs.Int64("min-free-memory-mb", 0, "minimum free host memory in MiB required before launch (0 = disabled)")
	task := fs.String("task", "", "task prompt text")
	cronExpr := fs.String("cron", "", "5-field UTC cron expression")
	every := fs.Int64("every", 0, "interval in seconds")
	agent := fs.String("agent", "", "optional agent override (agy|claude|codex)")
	model := fs.String("model", "", "optional model override")
	maxDay := fs.Int("max-day", 0, "max runs per UTC day")
	maxWeek := fs.Int("max-week", 0, "max runs per rolling 7 days")
	maxMonth := fs.Int("max-month", 0, "max runs per rolling 30 days")
	maxCostDay := fs.Float64("max-cost-day", 0, "max USD cost per UTC day")
	maxCostWeek := fs.Float64("max-cost-week", 0, "max USD cost per rolling 7 days")
	maxCostMonth := fs.Float64("max-cost-month", 0, "max USD cost per rolling 30 days")
	allowAutonomous := fs.Bool("allow-autonomous", false, "opt into bounded autonomous scheduling")
	skipWithoutBadUINotes := fs.Bool("skip-without-open-bad-ui-notes", false, "skip due Surface UI schedule runs when no open bad UI feedback notes exist")
	presetsDir := fs.String("presets-dir", defaultPresetsDir(), "presets directory used to resolve preset_sha256 when omitted")
	asJSON := fs.Bool("json", false, "emit JSON")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, scheduleHelp)
			return exitOK
		}
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}

	var spec approval.ScheduleSpec
	if *specFile != "" {
		raw, err := os.ReadFile(*specFile)
		if err != nil {
			fmt.Fprintf(stderr, "ailang-worldd schedule add: read %s: %v\n", *specFile, err)
			return exitUsage
		}
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&spec); err != nil {
			fmt.Fprintf(stderr, "ailang-worldd schedule add: parse %s: %v\n", *specFile, err)
			return exitUsage
		}
	} else {
		spec = approval.ScheduleSpec{
			Schema:                    approval.ScheduleSchema,
			ID:                        strings.TrimSpace(*id),
			Name:                      strings.TrimSpace(*name),
			Preset:                    strings.TrimSpace(*preset),
			FallbackPresets:           []string(fallbackPresets),
			MinFreeMemoryMB:           *minFreeMemoryMB,
			Task:                      strings.TrimSpace(*task),
			Agent:                     strings.TrimSpace(*agent),
			Model:                     strings.TrimSpace(*model),
			AllowAutonomous:           *allowAutonomous,
			SkipWithoutOpenBadUINotes: *skipWithoutBadUINotes,
			Quotas: approval.QuotaPolicy{
				Daily:   approval.QuotaWindow{MaxRuns: *maxDay, MaxCostUSD: *maxCostDay},
				Weekly:  approval.QuotaWindow{MaxRuns: *maxWeek, MaxCostUSD: *maxCostWeek},
				Monthly: approval.QuotaWindow{MaxRuns: *maxMonth, MaxCostUSD: *maxCostMonth},
			},
			CircuitBreaker: approval.CircuitBreakerPolicy{
				MaxConsecutiveFailures: 2,
				PauseOnDrift:           true,
			},
		}
		switch {
		case strings.TrimSpace(*cronExpr) != "" && *every > 0:
			fmt.Fprintln(stderr, "ailang-worldd schedule add: --cron and --every are mutually exclusive")
			return exitUsage
		case strings.TrimSpace(*cronExpr) != "":
			spec.TriggerKind = approval.TriggerCron
			spec.CronExpr = strings.TrimSpace(*cronExpr)
		case *every > 0:
			spec.TriggerKind = approval.TriggerInterval
			spec.EverySeconds = *every
		default:
			fmt.Fprintln(stderr, "ailang-worldd schedule add: specify --cron or --every (or --file)")
			return exitUsage
		}
	}

	if spec.Schema == "" {
		spec.Schema = approval.ScheduleSchema
	}
	if spec.PresetSHA256 == "" && *presetsDir != "" && spec.Preset != "" {
		if raw, err := os.ReadFile(filepath.Join(*presetsDir, spec.Preset+".json")); err == nil {
			sum := sha256.Sum256(raw)
			spec.PresetSHA256 = hex.EncodeToString(sum[:])
		}
	}

	st, err := schedule.Open(*schedFile)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule add: %v\n", err)
		return exitFatal
	}
	now := time.Unix(env.now(), 0).UTC()
	rec, err := st.Upsert(spec, now)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule add: %v\n", err)
		return exitUsage
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(makeScheduleCLIItem(st, rec, now))
		return exitOK
	}
	fmt.Fprintf(stdout, "saved schedule %s (preset %s, next run %s)\n",
		rec.Spec.ID, rec.Spec.Preset, formatUnixOrNone(rec.NextRunAtUnix))
	return exitOK
}

func splitScheduleTargetAndFlags(args []string, valueFlags map[string]bool) (string, []string) {
	var target string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			if valueFlags[a] && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else if target == "" {
			target = a
		} else {
			flagArgs = append(flagArgs, a)
		}
	}
	return target, flagArgs
}

func runScheduleSetPaused(args []string, paused bool, stdout, stderr io.Writer, env sessionEnv) int {
	verb := "pause"
	if !paused {
		verb = "resume"
	}
	fs := flag.NewFlagSet("ailang-worldd schedule "+verb, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	schedFile := fs.String("schedules-file", defaultSchedulesFile(), "path to schedules.json")
	reason := fs.String("reason", "", "optional pause reason")
	asJSON := fs.Bool("json", false, "emit JSON")

	target, flagArgs := splitScheduleTargetAndFlags(args, map[string]bool{
		"--schedules-file": true, "-schedules-file": true,
		"--reason": true, "-reason": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, scheduleHelp)
			return exitOK
		}
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}
	if target == "" && fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	if target == "" {
		fmt.Fprintf(stderr, "ailang-worldd schedule %s: <id> is required\n", verb)
		return exitUsage
	}

	st, err := schedule.Open(*schedFile)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule %s: %v\n", verb, err)
		return exitFatal
	}
	now := time.Unix(env.now(), 0).UTC()
	rec, err := st.SetPaused(target, paused, strings.TrimSpace(*reason), now)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule %s: %v\n", verb, err)
		return exitUsage
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(makeScheduleCLIItem(st, rec, now))
		return exitOK
	}
	if paused {
		fmt.Fprintf(stdout, "paused schedule %s\n", rec.Spec.ID)
	} else {
		fmt.Fprintf(stdout, "resumed schedule %s (next run %s)\n", rec.Spec.ID, formatUnixOrNone(rec.NextRunAtUnix))
	}
	return exitOK
}

func runScheduleRemove(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ailang-worldd schedule remove", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	schedFile := fs.String("schedules-file", defaultSchedulesFile(), "path to schedules.json")
	asJSON := fs.Bool("json", false, "emit JSON")

	target, flagArgs := splitScheduleTargetAndFlags(args, map[string]bool{
		"--schedules-file": true, "-schedules-file": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, scheduleHelp)
			return exitOK
		}
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}
	if target == "" && fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	if target == "" {
		fmt.Fprintln(stderr, "ailang-worldd schedule remove: <id> is required")
		return exitUsage
	}

	st, err := schedule.Open(*schedFile)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule remove: %v\n", err)
		return exitFatal
	}
	if err := st.Remove(target); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule remove: %v\n", err)
		return exitUsage
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"removed": true, "id": target})
		return exitOK
	}
	fmt.Fprintf(stdout, "removed schedule %s\n", target)
	return exitOK
}

func runScheduleRunNow(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	fs := flag.NewFlagSet("ailang-worldd schedule run-now", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	schedFile := fs.String("schedules-file", defaultSchedulesFile(), "path to schedules.json")
	presetsDir := fs.String("presets-dir", defaultPresetsDir(), "launch presets directory")
	addr := fs.String("addr", defaultScheduleDaemonAddr, "running daemon address for cloud_run delegation (default 127.0.0.1:7644)")
	confirmDuplicate := fs.Bool("confirm-duplicate", false, "allow running even when an identical preset+task episode is already running")

	target, flagArgs := splitScheduleTargetAndFlags(args, map[string]bool{
		"--schedules-file": true, "-schedules-file": true,
		"--presets-dir": true, "-presets-dir": true,
		"--addr": true, "-addr": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, scheduleHelp)
			return exitOK
		}
		fmt.Fprint(stderr, scheduleHelp)
		return exitUsage
	}
	if target == "" && fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	if target == "" {
		fmt.Fprintln(stderr, "ailang-worldd schedule run-now: <id> is required")
		return exitUsage
	}

	st, err := schedule.Open(*schedFile)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: %v\n", err)
		return exitFatal
	}
	rec, ok := st.Get(target)
	if !ok {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: schedule not found: %s\n", target)
		return exitUsage
	}

	// If the schedule's primary preset targets Cloud Run, delegate to the running
	// daemon's POST /surface/schedules action="run-now" instead of minting a
	// local worktree/session.
	if *presetsDir != "" && rec.Spec.Preset != "" {
		if rawPreset, readErr := os.ReadFile(filepath.Join(*presetsDir, rec.Spec.Preset+".json")); readErr == nil {
			runnerSpec, runnerErr := cloudrunner.ParsePresetRunner(rawPreset)
			if runnerErr != nil {
				fmt.Fprintf(stderr, "ailang-worldd schedule run-now: invalid preset runner for %s: %v\n", rec.Spec.Preset, runnerErr)
				return exitUsage
			}
			if runnerSpec != nil && runnerSpec.IsCloudRun() {
				return delegateCloudScheduleRunNow(target, *addr, *confirmDuplicate, stdout, stderr)
			}
		}
	}

	now := time.Unix(env.now(), 0).UTC()
	if q := approval.EvaluateQuota(rec.Spec.Quotas, st.Usage(target, now)); !q.Allowed {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: %s\n", q.Reason)
		return exitUsage
	}

	var randSuffix [4]byte
	_, _ = rand.Read(randSuffix[:])
	episodeID := fmt.Sprintf("sched-%s-%s", now.Format("20060102t150405z"), hex.EncodeToString(randSuffix[:]))

	worldDir := filepath.Dir(filepath.Clean(*schedFile))
	credPath := filepath.Join(worldDir, store.CredentialsFileName)
	worldDBPath := filepath.Join(worldDir, "world.db")
	fileDigest, rawDigest := episodeguard.TaskTextDigests(rec.Spec.Task)
	guardCtx, cancelGuard := budgetContext(15 * time.Second)
	guardRes, guardErr := episodeGuardCheck(guardCtx, episodeguard.Request{
		CredentialsPath:  credPath,
		WorldDBPath:      worldDBPath,
		Preset:           rec.Spec.Preset,
		EpisodeID:        episodeID,
		TaskSHA256:       fileDigest,
		AltTaskSHA256:    rawDigest,
		ConfirmDuplicate: *confirmDuplicate,
		Source:           "schedule",
		Now:              now.Unix(),
	})
	cancelGuard()
	if guardErr != nil {
		var dupErr *episodeguard.DuplicateError
		if errors.As(guardErr, &dupErr) {
			_ = st.RecordSkip(target, "duplicate: "+dupErr.Error(), now)
			fmt.Fprintf(stderr, "ailang-worldd schedule run-now: refused: %s (pass --confirm-duplicate to run anyway)\n", dupErr.Error())
			return exitUsage
		}
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: %v\n", guardErr)
		return exitFatal
	}

	sessionsDir := filepath.Join(worldDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		_ = guardRes.Release(now.Unix())
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: %v\n", err)
		return exitFatal
	}
	tmpTask, err := os.CreateTemp(sessionsDir, "sched-cli-*.task.md")
	if err != nil {
		_ = guardRes.Release(now.Unix())
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: %v\n", err)
		return exitFatal
	}
	taskPath := tmpTask.Name()
	_ = tmpTask.Chmod(0o600)
	_, _ = io.WriteString(tmpTask, rec.Spec.Task+"\n")
	_ = tmpTask.Close()

	if err := st.RecordStart(target, episodeID, now); err != nil {
		_ = os.Remove(taskPath)
		_ = guardRes.Release(now.Unix())
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: %v\n", err)
		return exitFatal
	}

	runArgs := []string{rec.Spec.Preset, "--episode", episodeID, "--task", taskPath}
	if guardRes.LaunchID != "" {
		runArgs = append(runArgs, "--launch-id", guardRes.LaunchID)
	}
	if *confirmDuplicate {
		runArgs = append(runArgs, "--confirm-duplicate")
	}
	if *presetsDir != "" {
		runArgs = append(runArgs, "--presets-dir", *presetsDir)
	}
	if rec.Spec.Agent != "" {
		runArgs = append(runArgs, "--agent", rec.Spec.Agent)
	}
	if rec.Spec.Model != "" {
		runArgs = append(runArgs, "--model", rec.Spec.Model)
	}
	code := runWrapper(runArgs, stdout, stderr, env)
	finishNow := time.Unix(env.now(), 0).UTC()
	if code == exitOK {
		_ = st.RecordFinish(target, episodeID, true, 0, "", finishNow)
	} else {
		_ = st.RecordFinish(target, episodeID, false, 0, fmt.Sprintf("exit %d", code), finishNow)
	}
	return code
}

func delegateCloudScheduleRunNow(target, addr string, confirmDuplicate bool, stdout, stderr io.Writer) int {
	addrVal := strings.TrimSpace(addr)
	if addrVal == "" {
		addrVal = defaultScheduleDaemonAddr
	}
	base := strings.TrimSuffix(clientBaseURL(addrVal), "/")

	payload := map[string]any{
		"v":      1,
		"action": "run-now",
		"id":     target,
	}
	if confirmDuplicate {
		payload["confirm_duplicate"] = true
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: marshal request: %v\n", err)
		return exitFatal
	}

	ctx, cancel := budgetContext(60 * time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/surface/schedules", bytes.NewReader(bodyBytes))
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: build request: %v\n", err)
		return exitUsage
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", base)
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	httpClient := scheduleRunNowHTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: POST %s/surface/schedules failed: %v\n", base, err)
		return exitFatal
	}
	defer func() { _ = resp.Body.Close() }()
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxClientResponseBytes+1))
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: read daemon response: %v\n", err)
		return exitFatal
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var refusal struct {
			Class  string `json:"class"`
			Reason string `json:"reason"`
		}
		if json.Unmarshal(respBytes, &refusal) == nil && (refusal.Reason != "" || refusal.Class != "") {
			fmt.Fprintf(stderr, "ailang-worldd schedule run-now: daemon refused (HTTP %d %s): %s\n", resp.StatusCode, refusal.Class, refusal.Reason)
		} else {
			fmt.Fprintf(stderr, "ailang-worldd schedule run-now: daemon returned HTTP %d: %s\n", resp.StatusCode, strings.TrimSpace(string(respBytes)))
		}
		return exitUsage
	}

	var result struct {
		EpisodeID      string `json:"episode_id"`
		CloudExecution string `json:"cloud_execution"`
		PresetUsed     string `json:"preset_used"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd schedule run-now: parse daemon response: %v\n", err)
		return exitFatal
	}
	fmt.Fprintf(stdout, "launched cloud schedule %s\n", target)
	fmt.Fprintf(stdout, "  episode_id:      %s\n", result.EpisodeID)
	if result.CloudExecution != "" {
		fmt.Fprintf(stdout, "  cloud_execution: %s\n", result.CloudExecution)
	}
	return exitOK
}

func formatUnixOrNone(ts int64) string {
	if ts <= 0 {
		return "none"
	}
	return time.Unix(ts, 0).UTC().Format(time.RFC3339)
}
