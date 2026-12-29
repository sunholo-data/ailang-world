package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

const cloudHMACKeyEnvName = "WORLD_CLOUD_HMAC_KEY"

// SetCloudRunner injects a custom cloudrunner.Dispatcher (used by tests and
// custom control-plane configurations). Passing nil restores the default GCPClient.
func (d *Daemon) SetCloudRunner(disp cloudrunner.Dispatcher) {
	d.cloudRunnerMu.Lock()
	defer d.cloudRunnerMu.Unlock()
	d.cloudRunner = disp
}

func (d *Daemon) getCloudRunner() cloudrunner.Dispatcher {
	d.cloudRunnerMu.Lock()
	defer d.cloudRunnerMu.Unlock()
	if d.cloudRunner == nil {
		d.cloudRunner = cloudrunner.NewGCPClient()
	}
	return d.cloudRunner
}

// SetCloudHMACKey configures the symmetric HMAC-SHA256 signing key for cloud
// episode request/result envelopes.
func (d *Daemon) SetCloudHMACKey(key []byte) {
	d.cloudRunnerMu.Lock()
	defer d.cloudRunnerMu.Unlock()
	if len(key) == 0 {
		d.cloudHMACKey = nil
		return
	}
	d.cloudHMACKey = append([]byte(nil), key...)
}

func (d *Daemon) getCloudHMACKey() []byte {
	d.cloudRunnerMu.Lock()
	defer d.cloudRunnerMu.Unlock()
	if len(d.cloudHMACKey) > 0 {
		return append([]byte(nil), d.cloudHMACKey...)
	}
	if envKey := strings.TrimSpace(os.Getenv(cloudHMACKeyEnvName)); envKey != "" {
		d.cloudHMACKey = []byte(envKey)
		return append([]byte(nil), d.cloudHMACKey...)
	}
	var generated [32]byte
	_, _ = rand.Read(generated[:])
	d.cloudHMACKey = generated[:]
	return append([]byte(nil), d.cloudHMACKey...)
}

// presetRunnerSpec parses and validates the optional "runner" block from raw preset JSON bytes.
// When raw is empty/unparseable or "runner" is omitted or null, it returns (nil, nil),
// letting malformed presets fall through to the normal local preset validation path.
func presetRunnerSpec(raw []byte) (*cloudrunner.RunnerSpec, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	var env struct {
		Runner json.RawMessage `json:"runner"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(env.Runner)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	var spec cloudrunner.RunnerSpec
	if err := dec.Decode(&spec); err != nil {
		return nil, fmt.Errorf("parse preset runner: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("parse preset runner: unexpected trailing data")
	}
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	return &spec, nil
}

type cloudPresetFields struct {
	Repo   string                     `json:"repo"`
	Remote string                     `json:"remote"`
	Base   string                     `json:"base"`
	Agent  string                     `json:"agent"`
	Model  string                     `json:"model"`
	Grants []cloudrunner.RequestGrant `json:"grants"`
}

func parseCloudPresetFields(raw []byte) cloudPresetFields {
	var fields cloudPresetFields
	_ = json.Unmarshal(raw, &fields)
	return fields
}

func resolveCloudRepoURL(repo, remote string) string {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return ""
	}
	if strings.HasPrefix(repo, "https://") || strings.HasPrefix(repo, "http://") || strings.HasPrefix(repo, "git@") || strings.HasPrefix(repo, "ssh://") {
		return repo
	}
	if remote == "" {
		remote = "origin"
	}
	cfgPath := filepath.Join(repo, ".git", "config")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return repo
	}
	sectionHeader := fmt.Sprintf(`[remote %q]`, remote)
	inSection := false
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			inSection = trimmed == sectionHeader
			continue
		}
		if !inSection {
			continue
		}
		if k, v, ok := strings.Cut(trimmed, "="); ok && strings.TrimSpace(k) == "url" {
			if urlVal := strings.TrimSpace(v); urlVal != "" {
				return urlVal
			}
		}
	}
	return repo
}

func (d *Daemon) activeCloudRunsForPreset(preset string) int {
	if d.schedules == nil || strings.TrimSpace(preset) == "" {
		return 0
	}
	count := 0
	for _, rec := range d.schedules.List() {
		if rec.ActiveEpisode == "" || rec.ActiveCloudExecution == "" {
			continue
		}
		used := strings.TrimSpace(rec.ActiveCloudPreset)
		if used == "" {
			used = strings.TrimSpace(rec.Spec.Preset)
		}
		if used == preset {
			count++
		}
	}
	return count
}

func (d *Daemon) dispatchCloudScheduledEpisode(
	ctx context.Context,
	rec schedule.ScheduleRecord,
	presetName string,
	presetSHA string,
	presetRaw []byte,
	runnerSpec cloudrunner.RunnerSpec,
	nowUTC time.Time,
) (episodeID string, ref cloudrunner.ExecutionRef, err error) {
	task := strings.TrimSpace(rec.Spec.Task)
	if task == "" || !utf8.ValidString(task) || strings.ContainsRune(task, 0) {
		return "", cloudrunner.ExecutionRef{}, errors.New("invalid task brief")
	}

	var randSuffix [4]byte
	_, _ = rand.Read(randSuffix[:])
	episodeID = fmt.Sprintf("sched-%s-%x", nowUTC.Format("20060102t150405z"), randSuffix)

	resObjPath, err := cloudrunner.ResultObjectPath(episodeID)
	if err != nil {
		return "", cloudrunner.ExecutionRef{}, err
	}
	resultURI, err := cloudrunner.GCSURI(runnerSpec.GCSBucket, resObjPath)
	if err != nil {
		return "", cloudrunner.ExecutionRef{}, err
	}

	fields := parseCloudPresetFields(presetRaw)
	agent := strings.TrimSpace(rec.Spec.Agent)
	if agent == "" {
		agent = strings.TrimSpace(fields.Agent)
	}
	model := strings.TrimSpace(rec.Spec.Model)
	if model == "" {
		model = strings.TrimSpace(fields.Model)
	}
	targetBranch := "world/" + episodeID
	if effectiveBranchMode(rec.Spec) == approval.BranchModeContinue {
		if mb := missionBranchForSpec(rec.Spec); mb != "" {
			targetBranch = mb
		}
	}

	req := cloudrunner.EpisodeRequest{
		Schema:       cloudrunner.RequestSchema,
		EpisodeID:    episodeID,
		ScheduleID:   rec.Spec.ID,
		PresetName:   presetName,
		PresetSHA256: presetSHA,
		RepoURL:      resolveCloudRepoURL(fields.Repo, fields.Remote),
		BaseBranch:   strings.TrimSpace(fields.Base),
		TargetBranch: targetBranch,
		Agent:        agent,
		Model:        model,
		TaskMD:       task,
		Grants:       fields.Grants,
		DeadlineUnix: nowUTC.Unix() + int64(runnerSpec.EffectiveTimeoutS()),
		ResultURI:    resultURI,
	}
	if _, err := cloudrunner.SignRequest(&req, d.getCloudHMACKey()); err != nil {
		return "", cloudrunner.ExecutionRef{}, err
	}

	ref, err = d.getCloudRunner().Dispatch(ctx, runnerSpec, req)
	if err != nil {
		return "", cloudrunner.ExecutionRef{}, err
	}
	return episodeID, ref, nil
}

// reconcileCloudActiveEpisode polls an active Cloud Run execution and cleanly
// transitions terminal executions out of active state without touching local
// session/worktree probes (preventing count_absent false positives).
// It returns (updatedRec, activeLive, keepProcessingSchedule).
func (d *Daemon) reconcileCloudActiveEpisode(
	ctx context.Context,
	rec schedule.ScheduleRecord,
	nowUTC time.Time,
) (schedule.ScheduleRecord, bool, bool) {
	id := rec.Spec.ID
	ep := rec.ActiveEpisode
	nowUnix := nowUTC.Unix()

	// Clear any local early-end wait diagnostic for cloud episodes.
	d.noteEarlyEnd(id, "", "", nowUnix)

	presetName := strings.TrimSpace(rec.ActiveCloudPreset)
	if presetName == "" {
		presetName = scheduleRunPresetUsed(d.schedules.Runs(id), ep, rec.Spec.Preset)
	}
	raw, _ := d.readSchedulePreset(presetName)
	runnerSpec, specErr := presetRunnerSpec(raw)
	if specErr != nil || runnerSpec == nil || !runnerSpec.IsCloudRun() {
		reason := "cloud runner preset missing or no longer cloud_run"
		if specErr != nil {
			reason = fmt.Sprintf("cloud runner preset invalid: %v", specErr)
		}
		if err := d.schedules.RecordFinish(id, ep, false, 0, reason, nowUTC); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud record finish %s failed: %v\n", id, err)
			return rec, false, false
		}
		updated, exists := d.schedules.Get(id)
		if !exists {
			d.forgetScheduleRefusals(id)
			return rec, false, false
		}
		return updated, false, true
	}

	status, pollErr := d.getCloudRunner().Poll(ctx, *runnerSpec, rec.ActiveCloudExecution)
	if pollErr != nil {
		if ctx.Err() != nil {
			return rec, true, false
		}
		if nowUnix < rec.LastRunAtUnix+schedulerUnreadLimitSeconds {
			d.logScheduleRefusal(id, "episode unread",
				fmt.Sprintf("ailang-worldd: scheduler %s cloud execution %s poll failed; retrying: %v", id, rec.ActiveCloudExecution, pollErr),
				rec.ActiveCloudExecution)
			return rec, true, false
		}
		reason := fmt.Sprintf("cloud execution poll timed out: %v", pollErr)
		if err := d.schedules.RecordFinish(id, ep, false, 0, reason, nowUTC); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud record finish %s failed: %v\n", id, err)
			return rec, false, false
		}
		updated, exists := d.schedules.Get(id)
		if !exists {
			d.forgetScheduleRefusals(id)
			return rec, false, false
		}
		return updated, false, true
	}
	d.logScheduleRefusal(id, "episode unread", "", "")

	if status.State == cloudrunner.StateRunning {
		return rec, true, true
	}

	succeeded := status.State == cloudrunner.StateSucceeded
	reason := strings.TrimSpace(status.ExitReason)
	if reason == "" {
		if succeeded {
			reason = "cloud execution succeeded"
		} else {
			reason = "cloud execution " + status.State
		}
	}

	resultURI := strings.TrimSpace(rec.ActiveCloudResultURI)
	if resultURI == "" {
		if objPath, err := cloudrunner.ResultObjectPath(ep); err == nil {
			resultURI, _ = cloudrunner.GCSURI(runnerSpec.GCSBucket, objPath)
		}
	}
	if resultURI != "" {
		res, fetchErr := d.getCloudRunner().FetchResult(ctx, *runnerSpec, resultURI)
		switch {
		case fetchErr == nil && res != nil:
			if err := cloudrunner.VerifyResult(res, d.getCloudHMACKey()); err != nil {
				succeeded = false
				reason = fmt.Sprintf("cloud result HMAC invalid: %v", err)
			} else if res.EpisodeID != ep {
				succeeded = false
				reason = fmt.Sprintf("cloud result episode_id %q does not match %q", res.EpisodeID, ep)
			} else {
				bundleMatch := true
				if strings.TrimSpace(res.BundleURI) != "" {
					bundleMatch = cloudrunner.IsValidHex64(res.BundleSHA256)
				}
				verdict := assistantail.CloudResultBoundsVerdict(
					len(res.ChangedFiles),
					res.DiffLines,
					rec.Spec.DeliveryGuardrails.MaxFiles,
					rec.Spec.DeliveryGuardrails.MaxChangedLines,
					bundleMatch,
				)
				if verdict != "ok" {
					succeeded = false
					reason = "cloud result bounds rejected: " + verdict
				} else if res.ExitCode != 0 || (res.Outcome != "" && res.Outcome != schedule.OutcomeOK && res.Outcome != cloudrunner.StateSucceeded) {
					succeeded = false
					if fl := strings.TrimSpace(res.FailureLine); fl != "" {
						reason = fl
					} else {
						reason = fmt.Sprintf("cloud episode exit %d (%s)", res.ExitCode, res.Outcome)
					}
				} else if summary := strings.TrimSpace(res.SummaryMD); summary != "" {
					reason = clipCloudSummary(summary)
				}
			}
		case errors.Is(fetchErr, cloudrunner.ErrResultNotFound):
			if succeeded {
				reason = "cloud execution succeeded (result.json unavailable)"
			}
		default:
			succeeded = false
			reason = fmt.Sprintf("cloud result fetch failed: %v", fetchErr)
		}
	}

	if err := d.schedules.RecordFinish(id, ep, succeeded, 0, reason, nowUTC); err != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud record finish %s failed: %v\n", id, err)
		return rec, false, false
	}
	updated, exists := d.schedules.Get(id)
	if !exists {
		d.forgetScheduleRefusals(id)
		return rec, false, false
	}
	return updated, false, true
}

func clipCloudSummary(s string) string {
	s = strings.TrimSpace(s)
	if line, _, ok := strings.Cut(s, "\n"); ok {
		s = strings.TrimSpace(line)
	}
	if len(s) > 240 {
		s = s[:240]
	}
	return s
}

func (d *Daemon) scheduleRunnerInfo(rec schedule.ScheduleRecord) (kind, job, execution string) {
	presetName := strings.TrimSpace(rec.ActiveCloudPreset)
	if presetName == "" {
		presetName = strings.TrimSpace(rec.Spec.Preset)
	}
	raw, _ := d.readSchedulePreset(presetName)
	spec, err := presetRunnerSpec(raw)
	if err == nil && spec != nil && spec.IsCloudRun() {
		kind = cloudrunner.RunnerKindCloudRun
		job = spec.Job
	} else {
		kind = assistantail.NormalizeRunnerKind("")
	}
	if rec.ActiveEpisode != "" && rec.ActiveCloudExecution != "" {
		kind = cloudrunner.RunnerKindCloudRun
		execution = rec.ActiveCloudExecution
	}
	return kind, job, execution
}
