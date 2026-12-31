package daemon

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const (
	cloudHMACKeyEnvName  = "WORLD_CLOUD_HMAC_KEY"
	cloudHMACKeyFileName = "cloud-hmac.key"
)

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

func (d *Daemon) peekCloudHMACKey() []byte {
	d.cloudRunnerMu.Lock()
	defer d.cloudRunnerMu.Unlock()
	if len(d.cloudHMACKey) == 0 {
		return nil
	}
	return append([]byte(nil), d.cloudHMACKey...)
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
	// Fall back to a private 0600 key file beside world.db so launchd plists
	// never need to embed the shared HMAC secret in 0644 XML.
	if dbPath := strings.TrimSpace(d.cfg.DBPath); dbPath != "" {
		keyPath := filepath.Join(filepath.Dir(dbPath), cloudHMACKeyFileName)
		if info, err := os.Lstat(keyPath); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o077 == 0 {
			if raw, readErr := os.ReadFile(keyPath); readErr == nil {
				if trimmed := strings.TrimSpace(string(raw)); trimmed != "" {
					d.cloudHMACKey = []byte(trimmed)
					return append([]byte(nil), d.cloudHMACKey...)
				}
			}
		}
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
	return cloudrunner.ParsePresetRunner(raw)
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

func effectiveJobMaxConcurrent(spec cloudrunner.RunnerSpec) int {
	return spec.EffectiveJobMaxConcurrent()
}

func (d *Daemon) activeCloudRunJobKey(rec schedule.ScheduleRecord) (jobKey string, presetSpec *cloudrunner.RunnerSpec) {
	if rec.ActiveEpisode == "" || rec.ActiveCloudExecution == "" {
		return "", nil
	}
	// Prefer the authoritative Cloud Run v2 execution resource path so job
	// serialization remains accurate even if the preset file changed after launch.
	if p, r, j, ok := cloudrunner.ParseExecutionJobKey(rec.ActiveCloudExecution); ok {
		jobKey = cloudrunner.JobKey(p, r, j)
	}
	used := strings.TrimSpace(rec.ActiveCloudPreset)
	if used == "" {
		used = strings.TrimSpace(rec.Spec.Preset)
	}
	if used != "" {
		if raw, _ := d.readSchedulePreset(used); len(raw) > 0 {
			if spec, err := presetRunnerSpec(raw); err == nil && spec != nil && spec.IsCloudRun() {
				presetSpec = spec
				if jobKey == "" {
					jobKey = spec.JobKey()
				}
			}
		}
	}
	return jobKey, presetSpec
}

func (d *Daemon) activeCloudRunsForJob(project, region, job string) int {
	targetKey := cloudrunner.JobKey(project, region, job)
	if d.schedules == nil || targetKey == "" {
		return 0
	}
	count := 0
	for _, rec := range d.schedules.List() {
		if key, _ := d.activeCloudRunJobKey(rec); key == targetKey {
			count++
		}
	}
	return count
}

func (d *Daemon) effectiveJobConcurrencyCap(spec cloudrunner.RunnerSpec) (activeJob, maxJob int) {
	targetKey := spec.JobKey()
	maxJob = effectiveJobMaxConcurrent(spec)
	if d.schedules == nil || targetKey == "" {
		return 0, maxJob
	}
	for _, rec := range d.schedules.List() {
		key, activeSpec := d.activeCloudRunJobKey(rec)
		if key != targetKey {
			continue
		}
		activeJob++
		if activeSpec != nil && activeSpec.JobKey() == targetKey {
			if activeCap := effectiveJobMaxConcurrent(*activeSpec); activeCap > 0 && (maxJob == 0 || activeCap < maxJob) {
				maxJob = activeCap
			}
		}
	}
	return activeJob, maxJob
}

// checkCloudConcurrency enforces both per-preset and per-job Cloud Run concurrency caps.
// Returns (true, detail, skipReason) when blocked (non-punitive cloud_concurrency).
func (d *Daemon) checkCloudConcurrency(preset string, spec cloudrunner.RunnerSpec) (blocked bool, detail, skipReason string) {
	activePreset := d.activeCloudRunsForPreset(preset)
	maxPreset := spec.EffectiveMaxConcurrent()
	if !assistantail.CloudConcurrencyAllows(activePreset, maxPreset) {
		detail = fmt.Sprintf("%s (%d/%d active)", preset, activePreset, maxPreset)
		skipReason = fmt.Sprintf("%s: cloud_concurrency (%d/%d)", preset, activePreset, maxPreset)
		return true, detail, skipReason
	}
	activeJob, maxJob := d.effectiveJobConcurrencyCap(spec)
	if !assistantail.CloudConcurrencyAllows(activeJob, maxJob) {
		detail = fmt.Sprintf("job %s (%d/%d active)", spec.Job, activeJob, maxJob)
		skipReason = fmt.Sprintf("%s: cloud_concurrency job %s (%d/%d)", preset, spec.Job, activeJob, maxJob)
		return true, detail, skipReason
	}
	return false, "", ""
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

	var execProfileJSON json.RawMessage
	if profName := presetProfile(presetRaw); profName != "" && strings.TrimSpace(d.execProfilesDir) != "" {
		profPath := filepath.Join(filepath.Clean(d.execProfilesDir), profName+".json")
		if rawProf, rErr := os.ReadFile(profPath); rErr == nil && len(rawProf) > 0 && len(rawProf) <= 64<<10 && json.Valid(rawProf) {
			execProfileJSON = json.RawMessage(rawProf)
		}
	}

	req := cloudrunner.EpisodeRequest{
		Schema:          cloudrunner.RequestSchema,
		EpisodeID:       episodeID,
		ScheduleID:      rec.Spec.ID,
		PresetName:      presetName,
		PresetSHA256:    presetSHA,
		RepoURL:         resolveCloudRepoURL(fields.Repo, fields.Remote),
		BaseBranch:      strings.TrimSpace(fields.Base),
		TargetBranch:    targetBranch,
		Agent:           agent,
		Model:           model,
		TaskMD:          task,
		Grants:          fields.Grants,
		OutboxInboxes:   append([]string(nil), rec.Spec.OutboxInboxes...),
		ExecProfileJSON: execProfileJSON,
		DeadlineUnix:    nowUTC.Unix() + int64(runnerSpec.EffectiveTimeoutS()),
		ResultURI:       resultURI,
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

	var (
		settleNoChanges bool
		readyToDeliver  bool
		refusalStatus   string
		refusalNote     string
		noChangesHead   string
		localRepoDir    string
		baseBranch      string
		targetBranch    string
		summaryMD       string
		unbundled       cloudrunner.UnbundleInfo
		verifiedResult  *cloudrunner.EpisodeResult
	)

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
				summaryMD = strings.TrimSpace(res.SummaryMD)
				verifiedResult = res
				if res.ExitCode != 0 || (res.Outcome != "" && res.Outcome != schedule.OutcomeOK && res.Outcome != cloudrunner.StateSucceeded) {
					succeeded = false
					if fl := strings.TrimSpace(res.FailureLine); fl != "" {
						reason = fl
					} else {
						reason = fmt.Sprintf("cloud episode exit %d (%s)", res.ExitCode, res.Outcome)
					}
				} else if succeeded {
					bundleURI := strings.TrimSpace(res.BundleURI)
					if bundleURI == "" {
						verdict := assistantail.CloudResultBoundsVerdict(
							len(res.ChangedFiles),
							res.DiffLines,
							rec.Spec.DeliveryGuardrails.MaxFiles,
							rec.Spec.DeliveryGuardrails.MaxChangedLines,
							true,
						)
						if verdict != "ok" {
							succeeded = false
							reason = "cloud_result_bounds:" + verdict
							refusalStatus = "delivery_refused"
							refusalNote = reason
						} else {
							settleNoChanges = true
							noChangesHead = strings.TrimSpace(res.HeadSHA)
							if summary := strings.TrimSpace(res.SummaryMD); summary != "" {
								reason = clipCloudSummary(summary)
							}
						}
					} else {
						// 1. Download diff.bundle from GCS (bounded to 32 MiB, same-bucket confined).
						bundleBytes, bErr := d.getCloudRunner().FetchObject(ctx, *runnerSpec, bundleURI, cloudrunner.MaxBundleBytes)
						if bErr != nil {
							succeeded = false
							reason = fmt.Sprintf("cloud bundle fetch failed: %v", bErr)
							refusalStatus = "delivery_refused"
							refusalNote = reason
						} else {
							// 2. Verify actual SHA-256 digest in constant time.
							actualSum := sha256.Sum256(bundleBytes)
							actualHex := hex.EncodeToString(actualSum[:])
							actualMatch := cloudrunner.IsValidHex64(res.BundleSHA256) &&
								subtle.ConstantTimeCompare([]byte(actualHex), []byte(res.BundleSHA256)) == 1

							// 3. Enforce Z3-verified bounds & bundle match law BEFORE unbundling.
							verdict := assistantail.CloudResultBoundsVerdict(
								len(res.ChangedFiles),
								res.DiffLines,
								rec.Spec.DeliveryGuardrails.MaxFiles,
								rec.Spec.DeliveryGuardrails.MaxChangedLines,
								actualMatch,
							)
							if verdict != "ok" {
								succeeded = false
								reason = "cloud_result_bounds:" + verdict
								refusalStatus = "delivery_refused"
								refusalNote = reason
							} else {
								// 4. Verify & unbundle into local repo on refs/heads/<targetBranch>.
								localRepoDir, baseBranch = d.presetRepoAndBase(presetName)
								targetBranch = "world/" + ep
								if effectiveBranchMode(rec.Spec) == approval.BranchModeContinue {
									if mb := missionBranchForSpec(rec.Spec); mb != "" {
										targetBranch = mb
									}
								}
								info, statErr := os.Stat(localRepoDir)
								if localRepoDir == "" || statErr != nil || !info.IsDir() {
									succeeded = false
									reason = fmt.Sprintf("cloud bundle settlement requires local preset repo directory (got %q)", localRepoDir)
									refusalStatus = "delivery_refused"
									refusalNote = reason
								} else {
									presetRemote := "origin"
									if rawPreset, _ := d.readSchedulePreset(presetName); len(rawPreset) > 0 {
										if r := strings.TrimSpace(parseCloudPresetFields(rawPreset).Remote); r != "" {
											presetRemote = r
										}
									}
									fetchAuthCtx, fetchAuthErr := d.withRepoGitHubAuth(ctx, localRepoDir, presetRemote, false)
									if fetchAuthErr != nil {
										succeeded = false
										reason = fmt.Sprintf("cloud bundle base fetch auth failed: %v", fetchAuthErr)
										refusalStatus = "delivery_refused"
										refusalNote = reason
									} else if fetchBaseErr := ensureCloudBaseCommit(fetchAuthCtx, localRepoDir, presetRemote, baseBranch, res.BaseSHA); fetchBaseErr != nil {
										succeeded = false
										reason = fmt.Sprintf("cloud bundle base fetch failed: %v", fetchBaseErr)
										refusalStatus = "delivery_refused"
										refusalNote = reason
									} else {
										var unbundleErr error
										unbundled, unbundleErr = cloudrunner.VerifyAndUnbundle(ctx, localRepoDir, bundleBytes, res.BundleSHA256, res.BaseSHA, targetBranch)
										if unbundleErr != nil {
											succeeded = false
											reason = fmt.Sprintf("cloud bundle verify/unbundle failed: %v", unbundleErr)
											refusalStatus = "delivery_refused"
											refusalNote = reason
										} else {
											// 5. Enforce Z3 bounds & delivery_guardrails against authoritative unbundled diff.
											authVerdict := assistantail.CloudResultBoundsVerdict(
												len(unbundled.ChangedFiles),
												unbundled.DiffLines,
												rec.Spec.DeliveryGuardrails.MaxFiles,
												rec.Spec.DeliveryGuardrails.MaxChangedLines,
												true,
											)
											if authVerdict != "ok" {
												succeeded = false
												reason = "cloud_result_bounds:" + authVerdict
												refusalStatus = "delivery_refused"
												refusalNote = reason
											} else {
												staticGuardrails := rec.Spec.DeliveryGuardrails
												staticGuardrails.RequireGreenCI = false
												if allowed, guardReason := approval.EvaluateDeliveryGuardrails(staticGuardrails, unbundled.ChangedFiles, unbundled.DiffLines, true); !allowed {
													succeeded = false
													reason = "delivery_guardrail_refused: " + guardReason
													refusalStatus = "delivery_refused"
													refusalNote = guardReason
												} else if unbundled.HeadSHA == res.BaseSHA || (len(unbundled.ChangedFiles) == 0 && unbundled.DiffLines == 0) {
													settleNoChanges = true
													noChangesHead = unbundled.HeadSHA
													if summary := strings.TrimSpace(res.SummaryMD); summary != "" {
														reason = clipCloudSummary(summary)
													}
												} else {
													readyToDeliver = true
													if summary := strings.TrimSpace(res.SummaryMD); summary != "" {
														reason = clipCloudSummary(summary)
													}
												}
											}
										}
									}
								}
							}
						}
					}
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

	durSec := cloudRunDurationSeconds(verifiedResult, d.schedules.Runs(id), ep, rec.LastRunAtUnix, nowUTC)
	costUSD := float64(assistantail.EstimateCloudRunCostMicroUSD(durSec, runnerSpec.EffectiveVCPU(), runnerSpec.EffectiveMemoryGiB())) / 1e6
	if err := d.schedules.RecordFinish(id, ep, succeeded, costUSD, reason, nowUTC); err != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud record finish %s failed: %v\n", id, err)
		return rec, false, false
	}
	if verifiedResult != nil && verifiedResult.WorldReport != nil {
		if err := d.schedules.RecordWorldReport(id, ep, toScheduleWorldReport(verifiedResult.WorldReport)); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud record world_report %s failed: %v\n", id, err)
		}
	}
	updated, exists := d.schedules.Get(id)
	if !exists {
		d.forgetScheduleRefusals(id)
		return rec, false, false
	}

	switch {
	case refusalStatus != "":
		_ = d.schedules.RecordDelivery(id, unbundled.HeadSHA, refusalStatus, 0, "", refusalNote, nowUTC)
		grade, harmReason := schedule.ComputeHarmGrade(updated.LastOutcome, "failed", refusalNote, updated.Breaker.Paused)
		_ = d.schedules.RecordHarmGrade(id, ep, grade, harmReason)
	case settleNoChanges:
		_ = d.schedules.RecordDelivery(id, noChangesHead, "no_changes", 0, "", "no changes produced", nowUTC)
		_ = d.schedules.RecordHarmGrade(id, ep, schedule.HarmH0, "clean run (no changes)")
	case readyToDeliver:
		deliveryMode := effectiveDeliveryMode(updated.Spec)
		if deliveryMode == approval.DeliveryModeAutoMergeOnGreen || deliveryMode == approval.DeliveryModeAutoDraftPR {
			deliveryRes, deliveryErr := d.runCloudDelivery(ctx, updated, ep, localRepoDir, baseBranch, targetBranch, unbundled.HeadSHA, unbundled, nowUTC)
			if deliveryErr != nil {
				fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud delivery %s (%s) failed: %v\n", id, ep, deliveryErr)
				_ = d.schedules.RecordDelivery(id, deliveryRes.CommitSHA, "delivery_failed", deliveryRes.PRNumber, deliveryRes.PRURL, deliveryErr.Error(), nowUTC)
				grade, harmReason := schedule.ComputeHarmGrade(updated.LastOutcome, "failed", deliveryErr.Error(), updated.Breaker.Paused)
				_ = d.schedules.RecordHarmGrade(id, ep, grade, harmReason)
			} else if deliveryRes.Status != "" {
				_ = d.schedules.RecordDelivery(id, deliveryRes.CommitSHA, deliveryRes.Status, deliveryRes.PRNumber, deliveryRes.PRURL, deliveryRes.Note, nowUTC)
				if err := d.recordUINotePR(ep, deliveryRes.PRNumber, deliveryRes.PRURL); err != nil {
					fmt.Fprintf(d.errLog, "ailang-worldd: record UI note PR for %s failed: %v\n", ep, err)
				}
				grade, harmReason := schedule.ComputeHarmGrade(updated.LastOutcome, deliveryRes.Status, deliveryRes.Note, updated.Breaker.Paused)
				_ = d.schedules.RecordHarmGrade(id, ep, grade, harmReason)
			}
			if updated.Spec.PauseUntilFinished && (deliveryRes.NeedsReview || deliveryErr != nil) {
				_, _ = d.schedules.SetAwaitingReview(id, ep, nowUTC)
			}
		} else {
			_ = d.schedules.RecordDelivery(id, unbundled.HeadSHA, "unbundled", 0, "", fmt.Sprintf("unbundled %s into %s", shortCommitSHA(unbundled.HeadSHA), targetBranch), nowUTC)
			_ = d.schedules.RecordHarmGrade(id, ep, schedule.HarmH0, "clean run (unbundled)")
		}
	}

	updated, exists = d.schedules.Get(id)
	if !exists {
		d.forgetScheduleRefusals(id)
		return rec, false, false
	}
	var structuredOutbox []cloudrunner.OutboxMessageWire
	if verifiedResult != nil && len(verifiedResult.OutboxMessages) > 0 {
		structuredOutbox = verifiedResult.OutboxMessages
	}
	d.emitSettlementOutbox(ctx, updated, settlementOutboxInput{
		EpisodeID:          ep,
		SummaryMD:          summaryMD,
		DeliveryNote:       updated.LastDeliveryNote,
		PRURL:              updated.LastPRURL,
		OriginInbox:        outboxOriginInbox(updated.Spec),
		StructuredMessages: structuredOutbox,
	})
	return updated, false, true
}

func toScheduleWorldReport(r *cloudrunner.WorldReportSummary) *schedule.WorldReportSummary {
	if r == nil {
		return nil
	}
	out := &schedule.WorldReportSummary{
		TotalCalls:      r.TotalCalls,
		CheckCalls:      r.CheckCalls,
		VerifyCalls:     r.VerifyCalls,
		PlanRefusals:    r.PlanRefusals,
		HandlerRefusals: r.HandlerRefusals,
		FirstAt:         r.FirstAt,
		LastAt:          r.LastAt,
	}
	if len(r.CallsByTool) > 0 {
		out.CallsByTool = make(map[string]int, len(r.CallsByTool))
		for k, v := range r.CallsByTool {
			out.CallsByTool[k] = v
		}
	}
	return out
}

func (d *Daemon) runCloudDelivery(
	ctx context.Context,
	rec schedule.ScheduleRecord,
	episodeID, localRepoDir, baseBranch, targetBranch, headSHA string,
	unbundled cloudrunner.UnbundleInfo,
	now time.Time,
) (schedulerDeliveryResult, error) {
	if d.cloudDeliverFunc != nil {
		return d.cloudDeliverFunc(ctx, rec, episodeID, localRepoDir, baseBranch, targetBranch, headSHA, unbundled, now)
	}
	return d.defaultCloudDeliver(ctx, rec, episodeID, localRepoDir, baseBranch, targetBranch, headSHA, unbundled, now)
}

func (d *Daemon) defaultCloudDeliver(
	ctx context.Context,
	rec schedule.ScheduleRecord,
	episodeID, localRepoDir, baseBranch, targetBranch, headSHA string,
	_ cloudrunner.UnbundleInfo,
	_ time.Time,
) (schedulerDeliveryResult, error) {
	deliveryMode := effectiveDeliveryMode(rec.Spec)

	if ahead, ok := cloudCommitsAheadOfBase(ctx, localRepoDir, baseBranch, headSHA); ok && ahead == 0 {
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "no_changes",
			Note:      fmt.Sprintf("no commits ahead of %s", baseBranch),
		}, nil
	}

	authCtx, err := d.withRepoGitHubAuth(ctx, localRepoDir, "origin", true)
	if err != nil {
		return schedulerDeliveryResult{CommitSHA: headSHA}, err
	}
	ctx = authCtx

	// Push unbundled commit ref directly from the control plane (zero push creds in containers).
	if _, err := gitOutputWithAuth(ctx, []string{
		"-C", localRepoDir,
		"-c", "core.hooksPath=/dev/null",
		"push", "-u", "origin", headSHA + ":refs/heads/" + targetBranch,
	}); err != nil {
		return schedulerDeliveryResult{CommitSHA: headSHA}, fmt.Errorf("git push %s: %w", targetBranch, err)
	}

	prNum, prURL, _ := lookupScheduledPR(ctx, localRepoDir, targetBranch, false)
	if prNum == 0 {
		var err error
		prNum, prURL, err = createScheduledPR(ctx, localRepoDir, rec.Spec, episodeID, targetBranch, baseBranch, deliveryMode == approval.DeliveryModeAutoDraftPR)
		if err != nil {
			return schedulerDeliveryResult{CommitSHA: headSHA}, err
		}
	}

	if deliveryMode == approval.DeliveryModeAutoDraftPR {
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "draft_pr",
			PRNumber:  prNum,
			PRURL:     prURL,
			Note:      fmt.Sprintf("draft PR #%d updated on %s", prNum, targetBranch),
		}, nil
	}

	// deliveryMode == approval.DeliveryModeAutoMergeOnGreen
	if !rec.Spec.AllowAutonomous {
		_, _ = runGH(ctx, localRepoDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
		return schedulerDeliveryResult{
			CommitSHA:   headSHA,
			Status:      "downgraded_to_draft",
			PRNumber:    prNum,
			PRURL:       prURL,
			Note:        "auto_merge_on_green_ci requires allow_autonomous=true",
			NeedsReview: true,
		}, nil
	}

	switch classifyPRChecks(ctx, localRepoDir, prNum) {
	case "failed":
		_, _ = runGH(ctx, localRepoDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
		return schedulerDeliveryResult{
			CommitSHA:   headSHA,
			Status:      "downgraded_to_draft",
			PRNumber:    prNum,
			PRURL:       prURL,
			Note:        "CI checks failed (require_green_ci)",
			NeedsReview: true,
		}, nil
	case "green":
		if _, err := runGH(ctx, localRepoDir, "pr", "merge", strconv.Itoa(prNum), "--squash", "--delete-branch"); err != nil {
			_, _ = runGH(ctx, localRepoDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
			return schedulerDeliveryResult{
				CommitSHA:   headSHA,
				Status:      "downgraded_to_draft",
				PRNumber:    prNum,
				PRURL:       prURL,
				Note:        fmt.Sprintf("gh pr merge failed: %v", err),
				NeedsReview: true,
			}, nil
		}
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "merged",
			PRNumber:  prNum,
			PRURL:     prURL,
			Note:      fmt.Sprintf("squash-merged PR #%d on green CI", prNum),
		}, nil
	default: // "pending"
		if _, err := runGH(ctx, localRepoDir, "pr", "merge", strconv.Itoa(prNum), "--auto", "--squash", "--delete-branch"); err != nil {
			return schedulerDeliveryResult{
				CommitSHA:   headSHA,
				Status:      "awaiting_ci",
				PRNumber:    prNum,
				PRURL:       prURL,
				Note:        fmt.Sprintf("PR #%d open awaiting green CI (gh pr merge --auto unavailable: %v)", prNum, err),
				NeedsReview: true,
			}, nil
		}
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "auto_merge_armed",
			PRNumber:  prNum,
			PRURL:     prURL,
			Note:      fmt.Sprintf("auto-merge armed on PR #%d (will squash-merge on green CI)", prNum),
		}, nil
	}
}

func scheduleRunStartedAtUnix(runs []schedule.RunRecord, episodeID string, fallbackStartUnix int64) int64 {
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].EpisodeID == episodeID && runs[i].StartedAtUnix > 0 {
			return runs[i].StartedAtUnix
		}
	}
	return fallbackStartUnix
}

func cloudRunDurationSeconds(res *cloudrunner.EpisodeResult, runs []schedule.RunRecord, episodeID string, fallbackStartUnix int64, nowUTC time.Time) int {
	if res != nil {
		if start, err1 := time.Parse(time.RFC3339Nano, strings.TrimSpace(res.StartedAt)); err1 == nil {
			if end, err2 := time.Parse(time.RFC3339Nano, strings.TrimSpace(res.FinishedAt)); err2 == nil {
				dur := int(end.Sub(start) / time.Second)
				if dur < 0 {
					return 0
				}
				return dur
			}
		}
	}
	startUnix := scheduleRunStartedAtUnix(runs, episodeID, fallbackStartUnix)
	if startUnix <= 0 {
		return 0
	}
	dur := int(nowUTC.Unix() - startUnix)
	if dur < 0 {
		return 0
	}
	return dur
}

func isValidGitCommitSHA(s string) bool {
	if len(s) != 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// ensureCloudBaseCommit ensures localRepoDir has baseSHA in its object database
// before cloudrunner.VerifyAndUnbundle runs. When the remote base branch advances
// after localRepoDir last fetched, Cloud Run clones the newer commit and produces
// a bundle rooted at that commit; fetching the preset's remote/baseBranch brings
// the prerequisite commit into localRepoDir without touching HEAD or worktree.
func ensureCloudBaseCommit(ctx context.Context, localRepoDir, remote, baseBranch, baseSHA string) error {
	baseSHA = strings.TrimSpace(baseSHA)
	if !isValidGitCommitSHA(baseSHA) {
		return nil
	}
	if _, err := worktree.Output(ctx, "git", []string{
		"-C", localRepoDir,
		"-c", "core.fsmonitor=false",
		"cat-file", "-e", baseSHA + "^{commit}",
	}); err == nil {
		return nil
	}
	remote = strings.TrimSpace(remote)
	if remote == "" {
		remote = "origin"
	}
	if strings.HasPrefix(remote, "-") {
		return fmt.Errorf("invalid git remote %q", remote)
	}
	baseBranch = strings.TrimSpace(baseBranch)
	if strings.HasPrefix(baseBranch, "-") {
		return fmt.Errorf("invalid git base branch %q", baseBranch)
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	args := []string{
		"-C", localRepoDir,
		"-c", "core.fsmonitor=false",
		"fetch", "--no-tags", remote,
	}
	if baseBranch != "" {
		args = append(args, baseBranch)
	}
	if _, err := gitOutputWithAuth(fetchCtx, args); err != nil {
		return fmt.Errorf("git fetch %s %s for base %s: %w", remote, baseBranch, shortCommitSHA(baseSHA), err)
	}
	if _, err := worktree.Output(ctx, "git", []string{
		"-C", localRepoDir,
		"-c", "core.fsmonitor=false",
		"cat-file", "-e", baseSHA + "^{commit}",
	}); err != nil {
		// Fall back to fetching the exact commit object (e.g. if baseBranch moved or was force-pushed).
		if _, exactErr := gitOutputWithAuth(fetchCtx, []string{
			"-C", localRepoDir,
			"-c", "core.fsmonitor=false",
			"fetch", "--no-tags", remote, baseSHA,
		}); exactErr != nil {
			return fmt.Errorf("base commit %s still missing after fetch %s %s: %w", shortCommitSHA(baseSHA), remote, baseBranch, exactErr)
		}
	}
	return nil
}

func cloudCommitsAheadOfBase(ctx context.Context, localRepoDir, baseBranch, headSHA string) (int, bool) {
	if strings.TrimSpace(localRepoDir) == "" || strings.TrimSpace(baseBranch) == "" || strings.TrimSpace(headSHA) == "" {
		return 0, false
	}
	for _, baseRef := range []string{"origin/" + baseBranch, baseBranch} {
		out, err := worktree.Output(ctx, "git", []string{
			"-C", localRepoDir,
			"-c", "core.fsmonitor=false",
			"rev-list", "--count", baseRef + ".." + headSHA,
		})
		if err != nil {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(out))
		if err == nil {
			return n, true
		}
	}
	return 0, false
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
