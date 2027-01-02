package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/egressproxy"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

const (
	trajectorySchema     = "world/surface-trajectory/v1"
	maxTrajectoryEvents  = 120
	maxTrajectoryScan    = 999
	maxTrajectoryLookups = 512
)

type surfaceTrajectory struct {
	Schema      string                      `json:"schema"`
	Episode     string                      `json:"episode"`
	SourceState string                      `json:"sourceState"`
	Harness     trajectoryHarness           `json:"harness"`
	World       trajectoryWorld             `json:"world"`
	Egress      *trajectoryEgressSection    `json:"egress,omitempty"`
	Connectors  *trajectoryConnectorSection `json:"connectors,omitempty"`
}

type trajectoryConnectorSection struct {
	Available bool                  `json:"available"`
	Calls     []trajectoryConnector `json:"calls"`
	Truncated bool                  `json:"truncated,omitempty"`
}

type trajectoryConnector struct {
	At             string `json:"at,omitempty"`
	Connector      string `json:"connector"`
	Tool           string `json:"tool"`
	Mode           string `json:"mode"`
	Truth          string `json:"truth"`
	Status         string `json:"status,omitempty"`
	StatusBadge    string `json:"statusBadge"`
	DurationMS     int64  `json:"durationMs,omitempty"`
	RequestDigest  string `json:"requestDigest,omitempty"`
	ResponseDigest string `json:"responseDigest,omitempty"`
	Replayed       bool   `json:"replayed,omitempty"`
	Refusal        string `json:"refusal,omitempty"`
}

type trajectoryEgressSection struct {
	Available bool               `json:"available"`
	Calls     []trajectoryEgress `json:"calls"`
	Truncated bool               `json:"truncated,omitempty"`
}

type trajectoryEgress struct {
	At              string `json:"at,omitempty"`
	Handle          string `json:"handle"`
	Host            string `json:"host"`
	Method          string `json:"method"`
	Path            string `json:"path"`
	StatusCode      int    `json:"statusCode,omitempty"`
	BudgetRemaining *int   `json:"budgetRemaining,omitempty"`
	RedactionCount  int    `json:"redactionCount,omitempty"`
	RedactionBadge  string `json:"redactionBadge"`
	Replayed        bool   `json:"replayed,omitempty"`
	Refusal         string `json:"refusal,omitempty"`
}

type trajectoryHarness struct {
	Available bool              `json:"available"`
	Events    []trajectoryEvent `json:"events"`
	Truncated bool              `json:"truncated,omitempty"`
	Latest    bool              `json:"latest,omitempty"` // a truncated list keeps its newest events, not its first
}

type trajectoryEvent struct {
	Launch int    `json:"launch"`
	Kind   string `json:"kind"`
	At     string `json:"at,omitempty"`
}

type trajectoryWorld struct {
	Available bool             `json:"available"`
	Total     int              `json:"total,omitempty"`
	Calls     []trajectoryCall `json:"calls"`
	Truncated bool             `json:"truncated,omitempty"`
}

type trajectoryCall struct {
	Entry     int64                `json:"entry"`
	At        string               `json:"at"`
	Tool      string               `json:"tool"`
	Surface   string               `json:"surface"`
	Target    string               `json:"target,omitempty"`
	Status    string               `json:"status,omitempty"`
	Reason    string               `json:"reason,omitempty"`
	Egress    *trajectoryEgress    `json:"egress,omitempty"`
	Connector *trajectoryConnector `json:"connector,omitempty"`
}

func (d *Daemon) handleSurfaceTrajectory(w http.ResponseWriter, r *http.Request) {
	refuse := func(status int, reason string) {
		d.writeSurfaceJSON(w, r, status, trajectorySchema, surfaceReason{Schema: trajectorySchema, Reason: reason})
	}
	if len(r.URL.RawQuery) > 2048 {
		refuse(http.StatusBadRequest, "expected a brane and state")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(q) != 2 || len(q["brane"]) != 1 || len(q["at"]) != 1 {
		refuse(http.StatusBadRequest, "expected a brane and state")
		return
	}
	if d.follow == nil {
		refuse(http.StatusNotFound, "no verified episode for this state")
		return
	}
	snapshot := d.followSnapshot()
	env := snapshot.Envelope
	selection, through, err := selectSurfaceEpisode(env, q.Get("brane"), q.Get("at"), time.Now())
	if errors.Is(err, errSurfaceEpisodeAddress) {
		refuse(http.StatusBadRequest, errSurfaceEpisodeAddress.Error())
		return
	}
	if err != nil {
		refuse(http.StatusNotFound, "no verified episode for this state")
		return
	}
	if d.follow.trajectoryReads.Add(1) > 1 {
		d.follow.trajectoryReads.Add(-1)
		refuse(http.StatusServiceUnavailable, "episode trajectory is busy")
		return
	}
	defer d.follow.trajectoryReads.Add(-1)

	ctx, cancel := d.readCtx(r)
	defer cancel()
	start := d.readFollowEpisodeStart(ctx, env, selection)
	if start == nil {
		refuse(http.StatusNotFound, "no verified episode for this state")
		return
	}
	harness := d.readTrajectoryHarness(ctx, start, through)
	result := surfaceTrajectory{Schema: trajectorySchema, Episode: start.Episode, SourceState: selection.Front.ID,
		Harness:    harness,
		World:      readTrajectoryWorld(ctx, d.intents, d.reads, start.Episode, through),
		Egress:     d.readTrajectoryEgress(ctx, start, through),
		Connectors: d.readTrajectoryConnectors(ctx, start, through),
	}
	d.writeSurfaceJSON(w, r, http.StatusOK, trajectorySchema, result)
}

// A shared merge has no launch of its own. For linked episode evidence, resolve
// its exact second-parent step; the episode binding is still verified against
// the follower alias and configured repository by readFollowEpisodeStart.
func trajectorySelection(env surface.FollowIndex, selection surfacepage.FollowStack) surfacepage.FollowStack {
	if selection.Front.Kind == surface.KindShared && selection.Front.PR > 0 {
		_, _, merge, _ := surface.ParseQualifiedID(selection.Front.ID)
		if head := surfacePRHead(env, selection.Repo, merge, selection.Front.PR); head != "" {
			selection.Front.ID, _ = surface.QualifyID(selection.Repo, "commit", head)
			selection.Front.Kind = surface.KindStep
		}
	}
	return selection
}

// readTrajectoryHarness opens only the daemon service's fixed transcript leaf.
// Decode only event discriminators and timestamps. Native content is private.
func (d *Daemon) readTrajectoryHarness(ctx context.Context, start *store.EpisodeStart, through time.Time) trajectoryHarness {
	empty := trajectoryHarness{Events: []trajectoryEvent{}}
	if !surface.EpisodeGrammar.MatchString(start.Episode) || d.cfg.DBPath == "" ||
		len(start.Launches) > maxSurfaceUsageLaunches {
		return empty
	}
	worldDir := filepath.Dir(d.cfg.DBPath)
	if len(start.Launches) == 0 {
		return readInflightHarness(ctx, worldDir, start, through)
	}
	last := start.Launches[len(start.Launches)-1]
	finalDigest, err := hashref.Parse(last.TranscriptSHA256)
	if err != nil || (last.TranscriptState != "kept" && last.TranscriptState != "scrubbed") {
		return empty
	}
	root := openSurfaceDir(filepath.Join(worldDir, "sessions"))
	if root == nil {
		return empty
	}
	defer root.Close()
	filename := start.Episode + ".transcript.jsonl"
	// A later launch is running and no sealed transcript is on disk; one that is there must match its digest.
	if _, err := root.Lstat(filename); errors.Is(err, fs.ErrNotExist) && start.LaunchesStarted > len(start.Launches) {
		return readInflightHarness(ctx, worldDir, start, through)
	}
	data := readSurfaceFile(root, filename, maxSurfaceUsageBytes)
	if len(data) == 0 || ctx.Err() != nil || hashref.SumSHA256(data) != finalDigest {
		return empty
	}
	if !utf8.Valid(data) || (start.Agent != "claude" && start.Agent != "codex" && start.Agent != "agy" && start.Agent != "oma" && start.Agent != "motoko") {
		return empty
	}
	digests := make([]hashref.HashRef, 0, len(start.Launches))
	for _, launch := range start.Launches {
		digest, err := hashref.Parse(launch.TranscriptSHA256)
		if err != nil || launch.TranscriptState != "kept" {
			return empty
		}
		digests = append(digests, digest)
	}
	return projectTrajectoryHarness(ctx, start, through, data, digests)
}

// readInflightHarness projects the launch that is still running. Its transcript has no digest to check yet;
// as with a sealed one, only event kinds and times leave the daemon. The newest events are kept.
func readInflightHarness(ctx context.Context, worldDir string, start *store.EpisodeStart, through time.Time) trajectoryHarness {
	out := trajectoryHarness{Events: []trajectoryEvent{}}
	if start.Agent != "claude" && start.Agent != "codex" && start.Agent != "agy" && start.Agent != "oma" && start.Agent != "motoko" {
		return out
	}
	for _, line := range bytes.Split(readInflightStdout(worldDir, start.Episode), []byte{'\n'}) {
		if ctx.Err() != nil {
			return trajectoryHarness{Events: []trajectoryEvent{}}
		}
		event := harnessTrajectoryEvent(line)
		if event.Kind == "" || !trajectoryThrough(through, event.At) {
			continue
		}
		event.Launch = len(start.Launches) + 1
		out.Events = append(out.Events, event)
	}
	if extra := len(out.Events) - maxTrajectoryEvents; extra > 0 {
		out.Events = out.Events[extra:]
		out.Truncated, out.Latest = true, true
	}
	out.Available = len(out.Events) > 0
	return out
}

func trajectoryThrough(through time.Time, ts string) bool {
	if through.IsZero() {
		return true
	}
	stamp, err := time.Parse(time.RFC3339, ts)
	return err == nil && !stamp.After(through)
}

func projectTrajectoryHarness(ctx context.Context, start *store.EpisodeStart, through time.Time, data []byte, digests []hashref.HashRef) trajectoryHarness {
	out := trajectoryHarness{Events: []trajectoryEvent{}}
	empty := trajectoryHarness{Events: []trajectoryEvent{}}
	launch := 0
	allowed := trajectoryThrough(through, start.Launches[0].EndedAt)
	for offset := 0; offset < len(data); {
		if ctx.Err() != nil {
			return empty
		}
		line, rest, separated := bytes.Cut(data[offset:], []byte{'\n'})
		if bytes.HasPrefix(line, []byte(`{"world_launch":`)) {
			if !separated || launch+1 >= len(digests) || string(line) != fmt.Sprintf(`{"world_launch": %d}`, launch+2) ||
				!trajectoryPrefixMatches(data[:offset], digests[launch]) {
				return empty
			}
			launch++
			allowed = trajectoryThrough(through, start.Launches[launch].EndedAt)
		} else if allowed {
			if event := harnessTrajectoryEvent(line); event.Kind != "" {
				event.Launch = launch + 1
				if len(out.Events) < maxTrajectoryEvents {
					out.Events = append(out.Events, event)
				} else {
					out.Truncated = true
				}
			}
		}
		offset = len(data) - len(rest)
	}
	if launch+1 != len(digests) {
		return empty
	}
	out.Available = len(out.Events) > 0
	return out
}

// The launch writer inserts a newline before a separator if the previous
// transcript ended with an incomplete line. That newline was not in its digest.
func trajectoryPrefixMatches(prefix []byte, want hashref.HashRef) bool {
	return hashref.SumSHA256(prefix) == want ||
		bytes.HasSuffix(prefix, []byte{'\n'}) && hashref.SumSHA256(prefix[:len(prefix)-1]) == want
}

func harnessTrajectoryEvent(line []byte) trajectoryEvent {
	var e struct {
		Type       string            `json:"type"`
		Subtype    string            `json:"subtype"`
		Event      string            `json:"event"`
		Timestamp  string            `json:"timestamp"`
		CreatedAt  string            `json:"created_at"`
		ToolCalls  []json.RawMessage `json:"tool_calls"`
		StepUpdate struct {
			State    string `json:"state"`
			StepType string `json:"step_type"`
		} `json:"step_update"`
		Payload struct {
			Type string `json:"type"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &e) != nil {
		return trajectoryEvent{}
	}
	var kind string
	switch e.Type {
	case "thread.started", "session_meta":
		kind = "session-started"
	case "system":
		if e.Subtype == "init" {
			kind = "session-started"
		}
	case "turn.started", "USER_INPUT":
		kind = "turn-started"
	case "turn.completed":
		kind = "turn-completed"
	case "turn.failed":
		kind = "turn-failed"
	case "item.completed":
		kind = "item-completed"
	case "assistant":
		kind = "assistant-event"
	case "PLANNER_RESPONSE":
		if len(e.ToolCalls) > 0 {
			kind = "tool-called"
		} else {
			kind = "assistant-event"
		}
	case "GENERIC":
		kind = "tool-result"
	case "result":
		kind = "run-result"
	case "event_msg":
		switch e.Payload.Type {
		case "task_started":
			kind = "turn-started"
		case "task_complete":
			kind = "turn-completed"
		case "turn_aborted":
			kind = "turn-failed"
		}
	case "response_item":
		switch e.Payload.Type {
		case "function_call":
			kind = "tool-called"
		case "function_call_output":
			kind = "tool-result"
		}
	case "": // Antigravity's headless stream names its events differently.
		done := e.StepUpdate.State == "DONE"
		switch {
		case e.Event == "result":
			kind = "run-result"
		case e.Event == "step_update" && e.StepUpdate.StepType == "agent_response" && done:
			kind = "assistant-event"
		case e.Event == "step_update" && e.StepUpdate.StepType == "tool" && (done || e.StepUpdate.State == "ERROR"):
			kind = "tool-result"
		}
	}
	event := trajectoryEvent{Kind: kind}
	ts := e.Timestamp
	if ts == "" {
		ts = e.CreatedAt
	}
	if stamp, err := time.Parse(time.RFC3339, ts); err == nil {
		event.At = stamp.UTC().Format(time.RFC3339)
	}
	return event
}

var (
	trajectoryToolName    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$`)
	trajectoryExecCommand = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
)

func sanitizeCallReason(raw string) string {
	s := scrubConversationText(raw)
	s = surface.SanitizeOpenText(s, 180)
	return strings.TrimSpace(s)
}

func isBenignNotFoundReason(s string) bool {
	low := strings.ToLower(s)
	return strings.Contains(low, "not_found") ||
		strings.Contains(low, "not found") ||
		strings.Contains(low, "no such file") ||
		strings.Contains(low, "enoent") ||
		strings.Contains(low, "does not exist")
}

func classifyHandlerResult(raw []byte) (status, reason string) {
	var res map[string]json.RawMessage
	if json.Unmarshal(raw, &res) != nil {
		return "", ""
	}
	v, hasOK := res["ok"]
	if !hasOK {
		return "", ""
	}
	var ok bool
	if json.Unmarshal(v, &ok) != nil || ok {
		return "", ""
	}
	getStr := func(keys ...string) string {
		for _, k := range keys {
			if rawVal, exists := res[k]; exists {
				var s string
				if json.Unmarshal(rawVal, &s) == nil && strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s)
				}
			}
		}
		return ""
	}
	refused := getStr("refused")
	code := getStr("error_code", "code")
	errMsg := getStr("error", "message", "reason", "stderr", "status")
	rawReason := refused
	if rawReason == "" {
		rawReason = errMsg
	}
	if rawReason == "" {
		rawReason = code
	}
	if rawReason == "" {
		if rawCode, exists := res["exit_code"]; exists {
			var exitCode int
			if json.Unmarshal(rawCode, &exitCode) == nil && exitCode != 0 {
				rawReason = fmt.Sprintf("exit code %d", exitCode)
			}
		}
	}
	reason = sanitizeCallReason(rawReason)
	if isBenignNotFoundReason(code) || isBenignNotFoundReason(errMsg) {
		if reason == "" {
			reason = "not_found"
		}
		return "not_found", reason
	}
	if refused != "" {
		return "refused", reason
	}
	return "error", reason
}

func parseTrajectoryEgress(payload []byte) *trajectoryEgress {
	if len(payload) == 0 {
		return nil
	}
	var rec egressproxy.EffectRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil
	}
	if rec.Schema == "" {
		var wrap struct {
			Egress *egressproxy.EffectRecord `json:"egress"`
		}
		if err := json.Unmarshal(payload, &wrap); err != nil || wrap.Egress == nil {
			return nil
		}
		rec = *wrap.Egress
	}
	return projectTrajectoryEgress(rec)
}

func boundEgressPath(p string, maxBytes int) string {
	if len(p) <= maxBytes {
		return p
	}
	return strings.ToValidUTF8(p[:maxBytes], "")
}

func projectTrajectoryEgress(rec egressproxy.EffectRecord) *trajectoryEgress {
	if egressproxy.ValidateAuditRecord(rec) != "allow" {
		return nil
	}
	rem := rec.BudgetRemaining
	out := &trajectoryEgress{
		Handle:          rec.Handle,
		Host:            rec.Host,
		Method:          rec.Method,
		Path:            boundEgressPath(rec.Path, 240),
		StatusCode:      rec.StatusCode,
		BudgetRemaining: &rem,
		RedactionCount:  rec.RedactionCount,
		RedactionBadge:  egressproxy.AuditRedactionBadge(rec),
		Replayed:        rec.Replayed,
		Refusal:         surface.SanitizeOpenText(rec.Refusal, 64),
	}
	if rec.TimestampUnix > 0 {
		out.At = time.Unix(rec.TimestampUnix, 0).UTC().Format(time.RFC3339)
	}
	return out
}

// readTrajectoryEgress reads an optional episode-scoped egress proxy audit log
// (`<worldDir>/sessions/<episode>.egress.jsonl`) through openSurfaceDir and
// projects only validated, non-secret audit summaries (Row 294 M3).
func (d *Daemon) readTrajectoryEgress(ctx context.Context, start *store.EpisodeStart, through time.Time) *trajectoryEgressSection {
	if start == nil || !surface.EpisodeGrammar.MatchString(start.Episode) || d.cfg.DBPath == "" {
		return nil
	}
	root := openSurfaceDir(filepath.Join(filepath.Dir(d.cfg.DBPath), "sessions"))
	if root == nil {
		return nil
	}
	defer root.Close()
	data := readSurfaceFile(root, start.Episode+".egress.jsonl", maxSurfaceUsageBytes)
	if len(data) == 0 || ctx.Err() != nil {
		return nil
	}
	records, err := egressproxy.DecodeRecordsJSONL(data)
	if err != nil {
		return nil
	}
	sec := &trajectoryEgressSection{Available: true, Calls: []trajectoryEgress{}}
	for _, rec := range records {
		if ctx.Err() != nil {
			return nil
		}
		if rec.EpisodeID != "" && rec.EpisodeID != start.Episode {
			continue
		}
		proj := projectTrajectoryEgress(rec)
		if proj == nil {
			continue
		}
		if proj.At != "" && !trajectoryThrough(through, proj.At) {
			continue
		}
		if len(sec.Calls) < maxTrajectoryEvents {
			sec.Calls = append(sec.Calls, *proj)
		} else {
			sec.Truncated = true
		}
	}
	if len(sec.Calls) == 0 {
		return nil
	}
	return sec
}

func parseTrajectoryConnector(payload []byte) *trajectoryConnector {
	if len(payload) == 0 {
		return nil
	}
	var rec connector.ProvenanceRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil
	}
	if rec.Schema == "" {
		var wrap struct {
			Connector *connector.ProvenanceRecord `json:"connector"`
		}
		if err := json.Unmarshal(payload, &wrap); err != nil || wrap.Connector == nil {
			return nil
		}
		rec = *wrap.Connector
	}
	return projectTrajectoryConnector(rec)
}

func projectTrajectoryConnector(rec connector.ProvenanceRecord) *trajectoryConnector {
	if connector.ValidateAuditRecord(rec) != "allow" {
		return nil
	}
	status := rec.Status
	if status == "" {
		if rec.Refusal != "" {
			status = "refused"
		} else if rec.Mode == connector.ModeDraft || rec.Draft != nil {
			status = "draft"
		} else {
			status = "ok"
		}
	}
	out := &trajectoryConnector{
		Connector:      surface.SanitizeOpenText(rec.Connector, 64),
		Tool:           surface.SanitizeOpenText(rec.Tool, 64),
		Mode:           rec.Mode,
		Truth:          rec.Truth,
		Status:         surface.SanitizeOpenText(status, 32),
		StatusBadge:    connector.StatusBadge(rec),
		DurationMS:     rec.DurationMS,
		RequestDigest:  rec.RequestSHA256,
		ResponseDigest: rec.ResponseSHA256,
		Replayed:       rec.Replayed,
		Refusal:        surface.SanitizeOpenText(rec.Refusal, 120),
	}
	if rec.TimestampUnix > 0 {
		out.At = time.Unix(rec.TimestampUnix, 0).UTC().Format(time.RFC3339)
	}
	return out
}

// readTrajectoryConnectors reads an optional episode-scoped connector audit log
// (`<worldDir>/sessions/<episode>.connectors.jsonl`) through openSurfaceDir and
// projects only validated, non-secret audit summaries carrying the CLAIMED
// truth boundary (Row 277 M3). Never returns raw response bodies or args.
func (d *Daemon) readTrajectoryConnectors(ctx context.Context, start *store.EpisodeStart, through time.Time) *trajectoryConnectorSection {
	if start == nil || !surface.EpisodeGrammar.MatchString(start.Episode) || d.cfg.DBPath == "" {
		return nil
	}
	root := openSurfaceDir(filepath.Join(filepath.Dir(d.cfg.DBPath), "sessions"))
	if root == nil {
		return nil
	}
	defer root.Close()
	data := readSurfaceFile(root, start.Episode+".connectors.jsonl", maxSurfaceUsageBytes)
	if len(data) == 0 || ctx.Err() != nil {
		return nil
	}
	records, err := connector.DecodeProvenanceJSONL(data)
	if err != nil {
		return nil
	}
	sec := &trajectoryConnectorSection{Available: true, Calls: []trajectoryConnector{}}
	for _, rec := range records {
		if ctx.Err() != nil {
			return nil
		}
		if rec.EpisodeID != "" && rec.EpisodeID != start.Episode {
			continue
		}
		proj := projectTrajectoryConnector(rec)
		if proj == nil {
			continue
		}
		if proj.At != "" && !trajectoryThrough(through, proj.At) {
			continue
		}
		if len(sec.Calls) < maxTrajectoryEvents {
			sec.Calls = append(sec.Calls, *proj)
		} else {
			sec.Truncated = true
		}
	}
	if len(sec.Calls) == 0 {
		return nil
	}
	return sec
}

func trajectoryCallMeta(ctx context.Context, reads objectWorldReader, lookups *int, tool, inputRef string, effects []string) (target, status string) {
	target, status, _, _, _ = trajectoryCallDetails(ctx, reads, lookups, tool, inputRef, "", effects)
	return target, status
}

func trajectoryCallDetails(ctx context.Context, reads objectWorldReader, lookups *int, tool, inputRef, planRef string, effects []string) (target, status, reason string, egress *trajectoryEgress, conn *trajectoryConnector) {
	if inHash, err := hashref.Parse(inputRef); err == nil && *lookups > 0 {
		*lookups--
		if inObj, ok, err := reads.GetObject(ctx, inHash); err == nil && ok && len(inObj.Payload) <= 64<<10 {
			var args struct {
				Path    string `json:"path"`
				Command string `json:"command"`
				Offset  int    `json:"offset"`
				Limit   int    `json:"limit"`
			}
			if json.Unmarshal(inObj.Payload, &args) == nil {
				switch {
				case args.Path != "":
					if (tool == "workspace-list" || tool == "workspace-search") && args.Path == "." {
						target = "."
					} else if safeEpisodeFilePath(args.Path) {
						if tool == "ailang-read" && args.Offset > 0 && args.Limit > 0 {
							target = fmt.Sprintf("%s:%d-%d", args.Path, args.Offset, args.Offset+args.Limit-1)
						} else {
							target = args.Path
						}
					}
				case tool == "workspace-list":
					target = "."
				case tool == "workspace-exec" && trajectoryExecCommand.MatchString(args.Command):
					target = args.Command
				}
			}
		}
	}
	if len(effects) == 0 {
		if planHash, err := hashref.Parse(planRef); err == nil && *lookups > 0 {
			*lookups--
			if planObj, ok, err := reads.GetObject(ctx, planHash); err == nil && ok && len(planObj.Payload) <= 64<<10 {
				var plan struct {
					Result json.RawMessage `json:"result"`
				}
				if json.Unmarshal(planObj.Payload, &plan) == nil {
					_, rawReason := resultVerdict(plan.Result)
					reason = sanitizeCallReason(rawReason)
				}
			}
		}
		return target, "refused", reason, nil, nil
	}
	resolved := false
	for _, effText := range effects {
		if *lookups <= 0 {
			break
		}
		effHash, err := hashref.Parse(effText)
		if err != nil {
			continue
		}
		*lookups--
		effObj, ok, err := reads.GetObject(ctx, effHash)
		if err != nil || !ok || effObj.SemanticID != broker.EffectRecordV1 {
			continue
		}
		rec, err := broker.DecodeRecord(effObj.Payload)
		if err != nil {
			continue
		}
		resolved = true
		if !rec.Allowed {
			return target, "denied", sanitizeCallReason(rec.Denial), egress, conn
		}
		if rec.Failed {
			return target, "failed", sanitizeCallReason(rec.Failure), egress, conn
		}
		if rec.ResultRef != (hashref.HashRef{}) && *lookups > 0 {
			*lookups--
			if resObj, ok, err := reads.GetObject(ctx, rec.ResultRef); err == nil && ok && len(resObj.Payload) <= 64<<10 {
				if rec.Effect == egressproxy.EffectNetProxy {
					if eg := parseTrajectoryEgress(resObj.Payload); eg != nil {
						egress = eg
						if target == "" {
							target = boundEgressPath(eg.Method+" "+eg.Host+eg.Path, 240)
						}
						if eg.Refusal != "" {
							return target, "refused", sanitizeCallReason(eg.Refusal), egress, conn
						}
					}
				}
				if rec.Effect == connector.EffectMcpCall {
					if cc := parseTrajectoryConnector(resObj.Payload); cc != nil {
						conn = cc
						if target == "" {
							target = cc.Connector + ":" + cc.Tool
						}
						if cc.Refusal != "" {
							return target, "refused", sanitizeCallReason(cc.Refusal), egress, conn
						}
					}
				}
				if st, rsn := classifyHandlerResult(resObj.Payload); st != "" {
					return target, st, rsn, egress, conn
				}
			}
		}
	}
	if resolved {
		return target, "ok", "", egress, conn
	}
	return target, "", "", egress, conn
}

// The report's journal ranges provide committed invocation receipts. Scan up to
// maxTrajectoryScan per namespace, verify exact episode and commit world, and
// project the tool identifier, committed entry, and sanitized target/status.
func readTrajectoryWorld(ctx context.Context, intents intentReader, reads objectWorldReader, episode string, through time.Time) trajectoryWorld {
	out := trajectoryWorld{Calls: []trajectoryCall{}}
	if intents == nil || reads == nil || !surface.EpisodeGrammar.MatchString(episode) {
		return out
	}
	lookups := maxTrajectoryLookups
	type pendingCall struct {
		call    trajectoryCall
		v2      bool
		input   string
		plan    string
		effects []string
	}
	var pending []pendingCall
	for _, via := range reportSurfaces {
		page, err := intents.InvocationIntents(ctx, string(via)+":"+episode+":", 0, maxTrajectoryScan+1)
		if err != nil {
			return trajectoryWorld{Calls: []trajectoryCall{}}
		}
		if len(page) > maxTrajectoryScan {
			page = page[:maxTrajectoryScan]
			out.Truncated = true
		}
		for _, it := range page {
			at := time.Unix(it.Intent.LogicalTime, 0).UTC()
			if it.Outcome == nil || it.Outcome.Status != "committed" || !through.IsZero() && at.After(through) {
				continue
			}
			obj, ok, err := reads.GetObject(ctx, it.Intent.TransitionRef)
			if err != nil {
				return trajectoryWorld{Calls: []trajectoryCall{}}
			}
			var rec struct {
				Episode    string   `json:"episodeId"`
				Invocation string   `json:"invocationId"`
				Tool       string   `json:"skillId"`
				Input      string   `json:"input"`
				Plan       string   `json:"plan"`
				Effects    []string `json:"effects"`
			}
			if !ok || (obj.SemanticID != coordinator.RecordV1 && obj.SemanticID != coordinator.RecordV2) ||
				json.Unmarshal(obj.Payload, &rec) != nil || rec.Episode != episode || rec.Invocation != it.Intent.InvocationID {
				continue
			}
			world, ok, err := reads.GetWorld(ctx, it.Outcome.ResultRef)
			if err != nil {
				return trajectoryWorld{Calls: []trajectoryCall{}}
			}
			if !ok {
				continue
			}
			tool := rec.Tool
			if !trajectoryToolName.MatchString(tool) || surface.SanitizeOpenText(tool, 96) != tool {
				tool = "Recorded tool"
			}
			pending = append(pending, pendingCall{
				call: trajectoryCall{
					Entry: world.Revision, At: at.Format(time.RFC3339),
					Tool: tool, Surface: string(via),
				},
				v2:      obj.SemanticID == coordinator.RecordV2,
				input:   rec.Input,
				plan:    rec.Plan,
				effects: rec.Effects,
			})
		}
	}
	sort.SliceStable(pending, func(i, j int) bool { return pending[i].call.Entry < pending[j].call.Entry })
	out.Total = len(pending)
	if len(pending) > maxTrajectoryEvents {
		pending = pending[len(pending)-maxTrajectoryEvents:]
		out.Truncated = true
	}
	for _, p := range pending {
		if p.v2 {
			p.call.Target, p.call.Status, p.call.Reason, p.call.Egress, p.call.Connector = trajectoryCallDetails(ctx, reads, &lookups, p.call.Tool, p.input, p.plan, p.effects)
		}
		out.Calls = append(out.Calls, p.call)
	}
	out.Available = true
	return out
}
