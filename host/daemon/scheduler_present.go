package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/surface"
)

const (
	schedulerReviewBriefPurpose    = "review-brief"
	maxScheduledReviewBriefFiles   = 12
	maxScheduledReviewBriefSignals = 8
)

type scheduleBriefSignalState struct {
	EpisodeID      string
	HasDecision    bool
	HasRoadmapGap  bool
	HasNeedsDesign bool
	HasQuestion    bool
	Summary        string
}

type scheduleBriefSignalView struct {
	EpisodeID string
	Tag       string
	Tier      string
	Summary   string
}

type scheduledReviewBriefSignals struct {
	Tag                string
	Tier               string
	Tags               []string
	SummaryTags        []string
	Lines              []string
	DeliveryStatus     string
	DeliveryNote       string
	AwaitingReview     bool
	HasDecision        bool
	HasRoadmapGap      bool
	HasNeedsDesign     bool
	HasQuestion        bool
	HasSummaryHighTags bool
}

var (
	schedSanitizeSchemeRe = regexp.MustCompile(`(?i)\b(?:https?|javascript|vbscript|data)\s*:`)
	schedSanitizeHTMLRe   = regexp.MustCompile(`(?i)<\s*/?\s*(?:script|iframe|object|embed|style|svg|img|link|meta|form|input|base|applet)\b`)
	schedSanitizeEventRe  = regexp.MustCompile(`(?i)\bon[a-z]{2,20}\s*=`)
	schedSanitizeCSSRe    = regexp.MustCompile(`(?i)(?:@import\b|expression\s*\(|url\s*\()`)
)

// presentFinishedScheduledEpisode synthesizes and persists a deterministic,
// zero-LLM-cost world/a2ui-view/v1 Review Brief for a finished scheduled
// episode. It is strictly best-effort and fail-soft: errors are logged and
// never fail the scheduler tick. If the episode already has a review-brief
// view, it is left untouched.
func (d *Daemon) presentFinishedScheduledEpisode(ctx context.Context, rec schedule.ScheduleRecord, episodeID, outcome string) {
	d.presentFinishedScheduledEpisodeWithSummary(ctx, rec, episodeID, outcome, "")
}

func (d *Daemon) presentFinishedScheduledEpisodeWithSummary(ctx context.Context, rec schedule.ScheduleRecord, episodeID, outcome, summaryMD string) {
	if d == nil || episodeID == "" || !surface.EpisodeGrammar.MatchString(episodeID) {
		return
	}
	sig := extractScheduledReviewBriefSignals(rec, episodeID, outcome, summaryMD)
	d.recordScheduleBriefSignal(rec.Spec.ID, episodeID, sig)
	if d.store == nil || ctx.Err() != nil {
		return
	}

	deadline := d.readDeadline
	if deadline <= 0 {
		deadline = readDeadline
	}
	rctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()

	// Skip if a review-brief view has already been published for this episode.
	if _, exists, err := d.store.GetRegistryHead(rctx, episodeViewPurposeHead(episodeID, schedulerReviewBriefPurpose)); err != nil {
		d.logSchedulerPresentWarning(episodeID, fmt.Errorf("check existing review-brief: %w", err))
		return
	} else if exists {
		return
	}

	// Build the episode report in-process (fail-soft to a zero-call report if
	// the episode had no committed calls or report reading fails).
	var rep EpisodeReport
	if d.intents != nil && d.reads != nil {
		if r, found, err := d.episodeReport(rctx, episodeID); err == nil && found {
			rep = r
		}
	}
	if rep.Episode == "" {
		rep.Episode = episodeID
	}

	view := buildScheduledReviewBriefViewWithSummary(rec, rep, outcome, summaryMD)
	payload, err := json.Marshal(view)
	if err != nil {
		d.logSchedulerPresentWarning(episodeID, fmt.Errorf("marshal review-brief: %w", err))
		return
	}
	validated, err := surface.ValidateA2UIView(payload)
	if err != nil {
		d.logSchedulerPresentWarning(episodeID, fmt.Errorf("validate review-brief: %w", err))
		return
	}
	if _, _, err := d.persistEpisodeView(ctx, episodeID, validated, "scheduler"); err != nil {
		d.logSchedulerPresentWarning(episodeID, fmt.Errorf("persist review-brief: %w", err))
	}
}

func (d *Daemon) recordScheduleBriefSignal(scheduleID, episodeID string, sig scheduledReviewBriefSignals) {
	if d == nil || scheduleID == "" {
		return
	}
	summary := ""
	if len(sig.Lines) > 0 {
		summary = sig.Lines[0]
	}
	d.schedulerMu.Lock()
	if d.schedulerBriefSignals == nil {
		d.schedulerBriefSignals = map[string]scheduleBriefSignalState{}
	}
	d.schedulerBriefSignals[scheduleID] = scheduleBriefSignalState{
		EpisodeID:      episodeID,
		HasDecision:    sig.HasDecision,
		HasRoadmapGap:  sig.HasRoadmapGap,
		HasNeedsDesign: sig.HasNeedsDesign,
		HasQuestion:    sig.HasQuestion,
		Summary:        summary,
	}
	d.schedulerMu.Unlock()
}

func (d *Daemon) forgetScheduleBriefSignal(scheduleID string) {
	if d == nil || scheduleID == "" {
		return
	}
	d.schedulerMu.Lock()
	delete(d.schedulerBriefSignals, scheduleID)
	d.schedulerMu.Unlock()
}

func (d *Daemon) scheduleBriefSignalFor(rec schedule.ScheduleRecord) scheduleBriefSignalView {
	var st scheduleBriefSignalState
	var hasState bool
	if d != nil && rec.Spec.ID != "" {
		d.schedulerMu.Lock()
		st, hasState = d.schedulerBriefSignals[rec.Spec.ID]
		d.schedulerMu.Unlock()
	}
	deliveryStatus := strings.TrimSpace(rec.LastDeliveryStatus)
	deliveryDowngraded := deliveryStatus == "downgraded_to_draft"
	deliveryFailed := deliveryStatus == "delivery_failed"
	awaitingReview := strings.TrimSpace(rec.AwaitingReviewEpisode) != ""
	outcomeFailed := strings.TrimSpace(rec.LastOutcome) != "" &&
		strings.TrimSpace(rec.LastOutcome) != schedule.OutcomeOK &&
		strings.TrimSpace(rec.LastOutcome) != schedule.OutcomeRunning &&
		strings.TrimSpace(rec.LastOutcome) != schedule.OutcomeSkipped
	if !hasState && rec.LastRunAtUnix == 0 && rec.LastOutcome == "" && !awaitingReview && deliveryStatus == "" {
		return scheduleBriefSignalView{}
	}
	tag := assistantail.ReviewBriefSignalTag(
		st.HasDecision,
		st.HasRoadmapGap,
		st.HasNeedsDesign,
		st.HasQuestion,
		deliveryDowngraded,
		deliveryFailed,
		awaitingReview,
		outcomeFailed,
	)
	tier := assistantail.ReviewBriefSignalTier(tag)
	ep := st.EpisodeID
	if ep == "" {
		ep = strings.TrimSpace(rec.AwaitingReviewEpisode)
	}
	summary := st.Summary
	if summary == "" && (deliveryDowngraded || deliveryFailed) && strings.TrimSpace(rec.LastDeliveryNote) != "" {
		summary = sanitizeSchedulerA2UIText(redactOutboxText(rec.LastDeliveryNote), 180)
	}
	return scheduleBriefSignalView{
		EpisodeID: ep,
		Tag:       tag,
		Tier:      tier,
		Summary:   summary,
	}
}

func (d *Daemon) logSchedulerPresentWarning(episodeID string, err error) {
	if d != nil && d.errLog != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler review-brief for %s failed: %v\n", episodeID, err)
	}
}

type scheduledReviewFile struct {
	Path string
	Op   string
}

func extractScheduledReviewBriefSignals(rec schedule.ScheduleRecord, episodeID, outcome, summaryMD string) scheduledReviewBriefSignals {
	var sig scheduledReviewBriefSignals
	addTag := func(list *[]string, tag string) {
		for _, existing := range *list {
			if existing == tag {
				return
			}
		}
		*list = append(*list, tag)
	}
	seenLines := map[string]struct{}{}
	addLine := func(line string) {
		if len(sig.Lines) >= maxScheduledReviewBriefSignals {
			return
		}
		clean := sanitizeSchedulerA2UIText(line, 240)
		if clean == "" {
			return
		}
		if _, dup := seenLines[clean]; dup {
			return
		}
		seenLines[clean] = struct{}{}
		sig.Lines = append(sig.Lines, clean)
	}

	scanSource := func(raw string) {
		redacted := redactOutboxText(raw)
		if redacted == "" {
			return
		}
		for _, rawLine := range strings.Split(strings.ReplaceAll(redacted, "\r\n", "\n"), "\n") {
			trimmed := strings.TrimSpace(rawLine)
			if trimmed == "" {
				continue
			}
			kind := assistantail.ClassifySummarySignal(trimmed)
			switch kind {
			case "decision":
				sig.HasDecision = true
				sig.HasSummaryHighTags = true
				addTag(&sig.SummaryTags, "[DECISION]")
				addTag(&sig.Tags, "[DECISION]")
				addLine(stripSummaryBullet(trimmed))
			case "roadmap_gap":
				sig.HasRoadmapGap = true
				sig.HasSummaryHighTags = true
				addTag(&sig.SummaryTags, "[ROADMAP-GAP]")
				addTag(&sig.Tags, "[ROADMAP-GAP]")
				addLine(stripSummaryBullet(trimmed))
			case "needs_design":
				sig.HasNeedsDesign = true
				sig.HasSummaryHighTags = true
				addTag(&sig.SummaryTags, "[NEEDS-DESIGN]")
				addTag(&sig.Tags, "[NEEDS-DESIGN]")
				addLine(stripSummaryBullet(trimmed))
			case "question":
				sig.HasQuestion = true
				sig.HasSummaryHighTags = true
				addTag(&sig.SummaryTags, "[QUESTION]")
				addTag(&sig.Tags, "[QUESTION]")
				addLine(stripSummaryBullet(trimmed))
			}
		}
	}

	scanSource(summaryMD)
	scanSource(rec.LastDeliveryNote)

	sig.DeliveryStatus = strings.TrimSpace(rec.LastDeliveryStatus)
	sig.DeliveryNote = sanitizeSchedulerA2UIText(redactOutboxText(rec.LastDeliveryNote), 200)
	deliveryDowngraded := sig.DeliveryStatus == "downgraded_to_draft"
	deliveryFailed := sig.DeliveryStatus == "delivery_failed"
	sig.AwaitingReview = episodeID != "" && strings.TrimSpace(rec.AwaitingReviewEpisode) == episodeID
	outcomeTrim := strings.TrimSpace(outcome)
	outcomeFailed := outcomeTrim != "" && outcomeTrim != schedule.OutcomeOK

	if deliveryFailed {
		addTag(&sig.Tags, "[DELIVERY-FAILED]")
		if sig.DeliveryNote != "" {
			addLine("Delivery failed: " + sig.DeliveryNote)
		} else {
			addLine("Delivery failed")
		}
	}
	if deliveryDowngraded {
		addTag(&sig.Tags, "[DOWNGRADED]")
		if sig.DeliveryNote != "" {
			addLine("Delivery downgraded to draft PR: " + sig.DeliveryNote)
		} else {
			addLine("Delivery downgraded to draft PR")
		}
	}
	if sig.AwaitingReview {
		addTag(&sig.Tags, "[REVIEW-HOLD]")
		addLine("Schedule parked awaiting operator review")
	}

	sig.Tag = assistantail.ReviewBriefSignalTag(
		sig.HasDecision,
		sig.HasRoadmapGap,
		sig.HasNeedsDesign,
		sig.HasQuestion,
		deliveryDowngraded,
		deliveryFailed,
		sig.AwaitingReview,
		outcomeFailed,
	)
	sig.Tier = assistantail.ReviewBriefSignalTier(sig.Tag)
	return sig
}

func buildScheduledReviewBriefView(rec schedule.ScheduleRecord, rep EpisodeReport, outcome string) surface.A2UIView {
	return buildScheduledReviewBriefViewWithSummary(rec, rep, outcome, "")
}

func buildScheduledReviewBriefViewWithSummary(rec schedule.ScheduleRecord, rep EpisodeReport, outcome, summaryMD string) surface.A2UIView {
	files := collectScheduledReviewFiles(rep)
	extraTruncated := rep.Writes.WrittenTruncated + rep.Writes.ProducedTruncated
	totalFiles := len(files) + extraTruncated
	refusals := rep.PlanRefusals.Count + rep.HandlerRefusals.Count

	outcomeLabel := strings.TrimSpace(outcome)
	if outcomeLabel == "" {
		outcomeLabel = schedule.OutcomeOK
	}
	sig := extractScheduledReviewBriefSignals(rec, rep.Episode, outcomeLabel, summaryMD)

	schedName := sanitizeSchedulerA2UIText(strings.TrimSpace(rec.Spec.Name), 80)
	if schedName == "" {
		schedName = sanitizeSchedulerA2UIText(strings.TrimSpace(rec.Spec.ID), 80)
	}
	baseTitle := "Review Brief"
	if schedName != "" {
		baseTitle = "Review Brief · " + schedName
	}
	title := clipUTF8Bytes(baseTitle, surface.MaxA2UIViewTitleLen)
	if sig.Tier == "high" {
		title = clipUTF8Bytes(sig.Tag+" "+baseTitle, surface.MaxA2UIViewTitleLen)
	}

	outcomeTone := "warn"
	if outcomeLabel == schedule.OutcomeOK {
		outcomeTone = "good"
	}
	outcomeBadgeLabel := outcomeLabel
	if schedName != "" {
		outcomeBadgeLabel = sanitizeSchedulerA2UIText(schedName+" · "+outcomeLabel, 96)
	}

	signalTone := "neutral"
	if sig.Tier == "high" {
		signalTone = "warn"
	}

	refusalTone := "good"
	if refusals > 0 {
		refusalTone = "warn"
	}

	badgeChildren := []string{"badge-outcome", "badge-signal", "badge-calls", "badge-files", "badge-refusals"}
	badgeComponents := []surface.A2UIComponent{
		{
			ID:   "badge-outcome",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  outcomeBadgeLabel,
				"tone":   outcomeTone,
				"metric": "outcome",
			},
		},
		{
			ID:   "badge-signal",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  sig.Tag,
				"tone":   signalTone,
				"metric": "signal",
				"tier":   sig.Tier,
			},
		},
		{
			ID:   "badge-calls",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  fmt.Sprintf("%d %s", rep.TotalCalls, schedPluralWord(rep.TotalCalls, "call", "calls")),
				"tone":   "neutral",
				"metric": "calls",
			},
		},
		{
			ID:   "badge-files",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  fmt.Sprintf("%d %s changed", totalFiles, schedPluralWord(totalFiles, "file", "files")),
				"tone":   "neutral",
				"metric": "files",
			},
		},
		{
			ID:   "badge-refusals",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  fmt.Sprintf("%d %s", refusals, schedPluralWord(refusals, "refusal", "refusals")),
				"tone":   refusalTone,
				"metric": "refusals",
			},
		},
	}

	if rep.Cost != nil {
		badgeChildren = append(badgeChildren, "badge-cost")
		badgeComponents = append(badgeComponents, surface.A2UIComponent{
			ID:   "badge-cost",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  formatSchedulerCostBadge(*rep.Cost),
				"tone":   "neutral",
				"metric": "cost",
			},
		})
	}

	summaryText := buildScheduledSummaryLine(rec, rep, outcomeLabel, totalFiles, refusals)
	checklistItems := buildScheduledChecklistWithSignals(rec, rep, outcomeLabel, refusals, sig)

	rootChildren := []string{"badges"}
	var signalComponents []surface.A2UIComponent
	if sig.Tier == "high" && len(sig.Lines) > 0 {
		rootChildren = append(rootChildren, "signals")
		cardTitle := "Needs attention"
		if len(sig.Tags) > 0 {
			cardTitle = sanitizeSchedulerA2UIText("Needs attention · "+strings.Join(sig.Tags, " "), 96)
		}
		listItems := make([]any, 0, len(sig.Lines))
		for _, line := range sig.Lines {
			listItems = append(listItems, line)
		}
		signalComponents = append(signalComponents,
			surface.A2UIComponent{
				ID:       "signals",
				Type:     "card",
				Children: []string{"signals-list"},
				Props: map[string]any{
					"title": cardTitle,
				},
			},
			surface.A2UIComponent{
				ID:   "signals-list",
				Type: "list",
				Props: map[string]any{
					"items": listItems,
				},
			},
		)
	}
	rootChildren = append(rootChildren, "summary", "checklist")

	var fileComponents []surface.A2UIComponent
	if len(files) > 0 {
		rootChildren = append(rootChildren, "files")
		limit := min(len(files), maxScheduledReviewBriefFiles)
		listItems := make([]any, 0, limit+1)
		for i := 0; i < limit; i++ {
			f := files[i]
			listItems = append(listItems, sanitizeSchedulerA2UIText(fmt.Sprintf("%s: %s", f.Op, f.Path), 240))
		}
		if overflow := totalFiles - limit; overflow > 0 {
			listItems = append(listItems, fmt.Sprintf("+%d more", overflow))
		}
		fileComponents = append(fileComponents, surface.A2UIComponent{
			ID:   "files",
			Type: "list",
			Props: map[string]any{
				"items": listItems,
			},
		})
	}

	components := make([]surface.A2UIComponent, 0, 5+len(badgeComponents)+len(signalComponents)+len(fileComponents))
	components = append(components,
		surface.A2UIComponent{
			ID:       "root",
			Type:     "column",
			Children: rootChildren,
		},
		surface.A2UIComponent{
			ID:       "badges",
			Type:     "row",
			Children: badgeChildren,
		},
	)
	components = append(components, badgeComponents...)
	components = append(components, signalComponents...)
	components = append(components,
		surface.A2UIComponent{
			ID:       "summary",
			Type:     "card",
			Children: []string{"summary-text"},
			Props: map[string]any{
				"title": "Summary",
			},
		},
		surface.A2UIComponent{
			ID:   "summary-text",
			Type: "text",
			Props: map[string]any{
				"text": sanitizeSchedulerA2UIText(summaryText, 240),
			},
		},
		surface.A2UIComponent{
			ID:   "checklist",
			Type: "checklist",
			Props: map[string]any{
				"items": checklistItems,
			},
		},
	)
	components = append(components, fileComponents...)

	return surface.A2UIView{
		Schema:     surface.A2UIViewSchema,
		Version:    surface.A2UIProtocolVersion,
		CatalogID:  surface.A2UICatalogID,
		Purpose:    schedulerReviewBriefPurpose,
		Title:      title,
		Root:       "root",
		Components: components,
	}
}

func buildScheduledSummaryLine(rec schedule.ScheduleRecord, rep EpisodeReport, outcome string, totalFiles, refusals int) string {
	var parts []string
	if name := strings.TrimSpace(rec.Spec.Name); name != "" {
		parts = append(parts, "Schedule "+name)
	} else if id := strings.TrimSpace(rec.Spec.ID); id != "" {
		parts = append(parts, "Schedule "+id)
	}
	if preset := strings.TrimSpace(rec.Spec.Preset); preset != "" {
		parts = append(parts, "preset "+preset)
	}
	parts = append(parts, "outcome "+outcome)
	parts = append(parts, fmt.Sprintf("%d %s, %d %s changed, %d %s",
		rep.TotalCalls, schedPluralWord(rep.TotalCalls, "call", "calls"),
		totalFiles, schedPluralWord(totalFiles, "file", "files"),
		refusals, schedPluralWord(refusals, "refusal", "refusals")))
	return strings.Join(parts, " · ")
}

func buildScheduledChecklistWithSignals(rec schedule.ScheduleRecord, rep EpisodeReport, outcome string, refusals int, sig scheduledReviewBriefSignals) []any {
	items := make([]any, 0, 6)

	// 1. Scheduled run completed.
	runState := "blocked"
	runLabel := fmt.Sprintf("Scheduled run finished with outcome: %s", outcome)
	if outcome == schedule.OutcomeOK {
		runState = "done"
		if name := sanitizeSchedulerA2UIText(strings.TrimSpace(rec.Spec.Name), 80); name != "" {
			runLabel = fmt.Sprintf("Scheduled run completed (%s)", name)
		} else {
			runLabel = "Scheduled run completed"
		}
	}
	items = append(items, map[string]any{
		"label": runLabel,
		"state": runState,
	})

	// 2. Plan & handler refusals check.
	if refusals == 0 {
		items = append(items, map[string]any{
			"label": "Plan & handler refusals: none",
			"state": "done",
		})
	} else {
		items = append(items, map[string]any{
			"label": fmt.Sprintf("Plan & handler refusals: %d (%d plan, %d handler)",
				refusals, rep.PlanRefusals.Count, rep.HandlerRefusals.Count),
			"state": "blocked",
		})
	}

	// 3. High-signal tags & delivery/review holds (Rows 296b & 317).
	if sig.HasSummaryHighTags && len(sig.SummaryTags) > 0 {
		items = append(items, map[string]any{
			"label": sanitizeSchedulerA2UIText("High-signal items raised: "+strings.Join(sig.SummaryTags, " "), 200),
			"state": "waiting",
		})
	}
	if sig.DeliveryStatus == "downgraded_to_draft" {
		lbl := "Delivery downgraded to draft PR"
		if sig.DeliveryNote != "" {
			lbl += ": " + sig.DeliveryNote
		}
		items = append(items, map[string]any{
			"label": sanitizeSchedulerA2UIText(lbl, 200),
			"state": "blocked",
		})
	} else if sig.DeliveryStatus == "delivery_failed" {
		lbl := "Delivery failed"
		if sig.DeliveryNote != "" {
			lbl += ": " + sig.DeliveryNote
		}
		items = append(items, map[string]any{
			"label": sanitizeSchedulerA2UIText(lbl, 200),
			"state": "blocked",
		})
	}
	if sig.AwaitingReview {
		items = append(items, map[string]any{
			"label": "Schedule parked awaiting operator review",
			"state": "waiting",
		})
	}

	// 4. Review / export-patch ready.
	items = append(items, map[string]any{
		"label": sanitizeSchedulerA2UIText("Review ready · ailang-worldd episode export-patch "+rep.Episode, 200),
		"state": "waiting",
	})

	return items
}

func collectScheduledReviewFiles(rep EpisodeReport) []scheduledReviewFile {
	seen := map[string]bool{}
	var out []scheduledReviewFile
	add := func(path, op string) {
		p := filepath.ToSlash(strings.TrimSpace(path))
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		if op == "" {
			op = "modified"
		}
		out = append(out, scheduledReviewFile{Path: p, Op: op})
	}
	for _, w := range rep.Writes.Written {
		op := w.Op
		if op == "" {
			op = "write"
		}
		add(w.Path, op)
	}
	for _, p := range rep.Writes.Produced {
		add(p.Path, "produced")
	}
	for _, o := range rep.Outputs {
		add(o.Path, "output")
	}
	return out
}

func formatSchedulerCostBadge(c OutcomeCost) string {
	var price string
	switch {
	case c.ListPriceUSD == 0:
		price = "$0.00"
	case c.ListPriceUSD < 0.01:
		price = fmt.Sprintf("$%.4f", c.ListPriceUSD)
	default:
		price = fmt.Sprintf("$%.2f", c.ListPriceUSD)
	}
	tokens := formatSchedulerCompactTokens(c.TokensIn + c.TokensOut)
	return fmt.Sprintf("%s · %s · %d %s", price, tokens, c.ModelCalls, schedPluralWord(c.ModelCalls, "call", "calls"))
}

func formatSchedulerCompactTokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM tok", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk tok", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d tok", n)
	}
}

func schedPluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func sanitizeSchedulerA2UIText(s string, maxBytes int) string {
	s = strings.ToValidUTF8(s, "")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == 0 || (r < 0x20 && r != '\n' && r != '\t') || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	clean := b.String()
	clean = schedSanitizeSchemeRe.ReplaceAllString(clean, "")
	clean = schedSanitizeHTMLRe.ReplaceAllString(clean, "")
	clean = schedSanitizeEventRe.ReplaceAllString(clean, "")
	clean = schedSanitizeCSSRe.ReplaceAllString(clean, "")
	clean = strings.TrimSpace(clean)
	if maxBytes > 0 && len(clean) > maxBytes {
		clean = clipUTF8Bytes(clean, maxBytes)
	}
	return clean
}

func clipUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strings.TrimSpace(s[:cut])
}
