package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/surface"
)

const (
	schedulerReviewBriefPurpose  = "review-brief"
	maxScheduledReviewBriefFiles = 12
)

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
	if d == nil || d.store == nil || episodeID == "" || !surface.EpisodeGrammar.MatchString(episodeID) {
		return
	}
	if ctx.Err() != nil {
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

	view := buildScheduledReviewBriefView(rec, rep, outcome)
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

func (d *Daemon) logSchedulerPresentWarning(episodeID string, err error) {
	if d != nil && d.errLog != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler review-brief for %s failed: %v\n", episodeID, err)
	}
}

type scheduledReviewFile struct {
	Path string
	Op   string
}

func buildScheduledReviewBriefView(rec schedule.ScheduleRecord, rep EpisodeReport, outcome string) surface.A2UIView {
	files := collectScheduledReviewFiles(rep)
	extraTruncated := rep.Writes.WrittenTruncated + rep.Writes.ProducedTruncated
	totalFiles := len(files) + extraTruncated
	refusals := rep.PlanRefusals.Count + rep.HandlerRefusals.Count

	schedName := sanitizeSchedulerA2UIText(strings.TrimSpace(rec.Spec.Name), 80)
	if schedName == "" {
		schedName = sanitizeSchedulerA2UIText(strings.TrimSpace(rec.Spec.ID), 80)
	}
	title := "Review Brief"
	if schedName != "" {
		title = clipUTF8Bytes("Review Brief · "+schedName, surface.MaxA2UIViewTitleLen)
	}

	outcomeLabel := strings.TrimSpace(outcome)
	if outcomeLabel == "" {
		outcomeLabel = schedule.OutcomeOK
	}
	outcomeTone := "warn"
	if outcomeLabel == schedule.OutcomeOK {
		outcomeTone = "good"
	}
	outcomeBadgeLabel := outcomeLabel
	if schedName != "" {
		outcomeBadgeLabel = sanitizeSchedulerA2UIText(schedName+" · "+outcomeLabel, 96)
	}

	refusalTone := "good"
	if refusals > 0 {
		refusalTone = "warn"
	}

	badgeChildren := []string{"badge-outcome", "badge-calls", "badge-files", "badge-refusals"}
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
	checklistItems := buildScheduledChecklist(rec, rep, outcomeLabel, refusals)

	rootChildren := []string{"badges", "summary", "checklist"}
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

	components := make([]surface.A2UIComponent, 0, 5+len(badgeComponents)+len(fileComponents))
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

func buildScheduledChecklist(rec schedule.ScheduleRecord, rep EpisodeReport, outcome string, refusals int) []any {
	items := make([]any, 0, 3)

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

	// 3. Review / export-patch ready.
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
