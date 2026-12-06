package surface

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Row 151 (D-WORLD-143 = A): Agent-Generated A2UI v1.0 Views.
//
// A view is a flat list of components under World's closed 15-component catalog
// matching host/surfacepage/app/a2ui.js. Views are validated fail-closed on
// commit and on read: unknown component types, App Mode input primitives,
// raw HTML/<script>, javascript:/vbscript:/data:/http(s):// external URLs,
// arbitrary CSS, cycles, excessive depth, and oversize payloads are refused.

const (
	A2UIViewSchema         = "world/a2ui-view/v1"
	A2UISurfaceViewsSchema = "world/surface-episode-views/v1"
	A2UIProtocolVersion    = "1.0"
	A2UICatalogID          = "world/a2ui-catalog/v1"

	MaxA2UIViewBytes       = 65536 // 64 KiB (matches a2ui.js LIMITS.maxPayloadBytes)
	MaxA2UIViewComponents  = 200   // matches a2ui.js LIMITS.maxComponents
	MaxA2UIViewDepth       = 16    // matches a2ui.js LIMITS.maxDepth
	MaxA2UIChartSeries     = 2     // matches a2ui.js LIMITS.maxChartSeries
	MaxA2UIChartPoints     = 200   // matches a2ui.js LIMITS.maxChartPoints
	MaxA2UIViewsPerEpisode = 8     // matches design doc §3
	MaxA2UIViewPurposeLen  = 32
	MaxA2UIViewTitleLen    = 120
	MaxA2UIPropDepth       = 16
)

var (
	a2uiPurposePattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	a2uiComponentIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,63}$`)
	a2uiSchemePattern      = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	a2uiExternalURLPattern = regexp.MustCompile(`(?i)\b(?:https?|javascript|vbscript|data)\s*:`)
	a2uiHTMLTagPattern     = regexp.MustCompile(`(?i)<\s*/?\s*(?:script|iframe|object|embed|style|svg|img|link|meta|form|input|base|applet)\b`)
	a2uiEventAttrPattern   = regexp.MustCompile(`(?i)\bon[a-z]{2,20}\s*=`)
	a2uiCSSFuncPattern     = regexp.MustCompile(`(?i)(?:@import\b|expression\s*\(|url\s*\()`)
)

// a2uiClosedCatalog is the exact 15-component closed catalog from
// host/surfacepage/app/a2ui.js (BASE_CATALOG).
var a2uiClosedCatalog = map[string]bool{
	"text":          true,
	"row":           true,
	"column":        true,
	"list":          true,
	"table":         true,
	"card":          true,
	"checklist":     true,
	"timeline":      true,
	"chart":         true,
	"media":         true,
	"output-link":   true,
	"object-link":   true,
	"grade-badge":   true,
	"choice":        true,
	"action-button": true,
}

// a2uiAppInputCatalog is the 4 App Mode input primitives that agent views must
// always refuse (matches a2ui.js APP_INPUT_CATALOG).
var a2uiAppInputCatalog = map[string]bool{
	"text-input":   true,
	"number-input": true,
	"toggle":       true,
	"file-picker":  true,
}

// a2uiForbiddenPropKeys bans arbitrary CSS/styling and raw HTML injection keys
// at any nesting level inside component props.
var a2uiForbiddenPropKeys = map[string]bool{
	"style":       true,
	"styles":      true,
	"css":         true,
	"class":       true,
	"classname":   true,
	"stylesheet":  true,
	"sx":          true,
	"inlinestyle": true,
	"html":        true,
	"innerhtml":   true,
	"outerhtml":   true,
	"dangerouslysetinnerhtml": true,
}

var a2uiChecklistStates = map[string]bool{
	"done":    true,
	"working": true,
	"waiting": true,
	"blocked": true,
}

// A2UIComponent is a single flat-list component in a world/a2ui-view/v1 payload.
type A2UIComponent struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Children []string       `json:"children,omitempty"`
	Props    map[string]any `json:"props,omitempty"`
}

// A2UIView is the canonical flat-list A2UI v1.0 view committed by an episode.
type A2UIView struct {
	Schema     string          `json:"schema"`
	Version    string          `json:"version,omitempty"`
	CatalogID  string          `json:"catalogId,omitempty"`
	Purpose    string          `json:"purpose"`
	Title      string          `json:"title,omitempty"`
	Root       string          `json:"root,omitempty"`
	Components []A2UIComponent `json:"components"`
}

// A2UIViewRevision is an immutable, versioned revision for one (episode, purpose).
type A2UIViewRevision struct {
	Schema     string   `json:"schema"`
	Episode    string   `json:"episode"`
	Purpose    string   `json:"purpose"`
	Revision   int      `json:"revision"`
	RecordedAt string   `json:"recordedAt"`
	Digest     string   `json:"digest"`
	Previous   string   `json:"previous,omitempty"`
	Actor      string   `json:"actor,omitempty"`
	View       A2UIView `json:"view"`
}

// SurfaceEpisodeViews is the read-only JSON response for GET /surface/episode-views.json.
type SurfaceEpisodeViews struct {
	Schema      string             `json:"schema"`
	Episode     string             `json:"episode"`
	SourceState string             `json:"sourceState,omitempty"`
	ViewCount   int                `json:"viewCount"`
	Views       []A2UIViewRevision `json:"views"`
	UpdatedAt   string             `json:"updatedAt"`
}

// A2UICatalogComponents returns the sorted list of the 15 allowed component types.
func A2UICatalogComponents() []string {
	out := make([]string, 0, len(a2uiClosedCatalog))
	for k := range a2uiClosedCatalog {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// IsAllowedA2UIComponent reports whether kind is in World's closed 15-component catalog.
func IsAllowedA2UIComponent(kind string) bool {
	return a2uiClosedCatalog[kind]
}

// ValidateA2UIView decodes and validates raw JSON bytes as a world/a2ui-view/v1 payload.
func ValidateA2UIView(raw []byte) (A2UIView, error) {
	if len(raw) == 0 {
		return A2UIView{}, fmt.Errorf("a2ui view: empty payload")
	}
	if len(raw) > MaxA2UIViewBytes {
		return A2UIView{}, fmt.Errorf("a2ui view: payload %d bytes exceeds %d byte cap", len(raw), MaxA2UIViewBytes)
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return A2UIView{}, fmt.Errorf("a2ui view: payload must be valid UTF-8 without NUL bytes")
	}
	var view A2UIView
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&view); err != nil {
		return A2UIView{}, fmt.Errorf("a2ui view: invalid JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return A2UIView{}, fmt.Errorf("a2ui view: payload must be a single JSON object")
	}
	if view.Version == "" {
		view.Version = A2UIProtocolVersion
	}
	if view.CatalogID == "" {
		view.CatalogID = A2UICatalogID
	}
	if err := ValidateA2UIViewStruct(view); err != nil {
		return A2UIView{}, err
	}
	if view.Root == "" && len(view.Components) > 0 {
		view.Root = view.Components[0].ID
	}
	return view, nil
}

// ValidateA2UIViewStruct validates a decoded A2UIView against World's closed catalog,
// structural limits, and security bans.
func ValidateA2UIViewStruct(view A2UIView) error {
	if view.Schema != A2UIViewSchema {
		return fmt.Errorf("a2ui view: schema %q, want %q", view.Schema, A2UIViewSchema)
	}
	if view.Version != "" && view.Version != A2UIProtocolVersion {
		return fmt.Errorf("a2ui view: version %q, want %q", view.Version, A2UIProtocolVersion)
	}
	if view.CatalogID != "" && view.CatalogID != A2UICatalogID {
		return fmt.Errorf("a2ui view: catalogId %q, want %q", view.CatalogID, A2UICatalogID)
	}
	if !a2uiPurposePattern.MatchString(view.Purpose) {
		return fmt.Errorf("a2ui view: purpose %q must match %s", view.Purpose, a2uiPurposePattern.String())
	}
	if len(view.Title) > MaxA2UIViewTitleLen {
		return fmt.Errorf("a2ui view: title exceeds %d bytes", MaxA2UIViewTitleLen)
	}
	if err := validateA2UIString("title", view.Title); err != nil {
		return err
	}
	if len(view.Components) == 0 {
		return fmt.Errorf("a2ui view: components must contain at least 1 component")
	}
	if len(view.Components) > MaxA2UIViewComponents {
		return fmt.Errorf("a2ui view: %d components exceeds %d component cap", len(view.Components), MaxA2UIViewComponents)
	}

	// Enforce serialized byte cap even when constructed in Go.
	encoded, err := json.Marshal(view)
	if err != nil {
		return fmt.Errorf("a2ui view: marshal: %w", err)
	}
	if len(encoded) > MaxA2UIViewBytes {
		return fmt.Errorf("a2ui view: payload %d bytes exceeds %d byte cap", len(encoded), MaxA2UIViewBytes)
	}

	byID := make(map[string]int, len(view.Components))
	for i, c := range view.Components {
		if !a2uiComponentIDPattern.MatchString(c.ID) {
			return fmt.Errorf("a2ui view: components[%d].id %q is invalid", i, c.ID)
		}
		if prev, dup := byID[c.ID]; dup {
			return fmt.Errorf("a2ui view: components[%d].id %q duplicates components[%d]", i, c.ID, prev)
		}
		byID[c.ID] = i

		if a2uiAppInputCatalog[c.Type] {
			return fmt.Errorf("a2ui view: components[%d] (%s): input component %q requires app mode", i, c.ID, c.Type)
		}
		if !a2uiClosedCatalog[c.Type] {
			return fmt.Errorf("a2ui view: components[%d] (%s): component %q is not in World's closed catalog", i, c.ID, c.Type)
		}
		if err := validateA2UIProps(fmt.Sprintf("components[%d].props", i), c.Props, 0); err != nil {
			return err
		}
		if err := validateA2UIComponentRules(i, c); err != nil {
			return err
		}
	}

	rootID := view.Root
	if rootID == "" {
		rootID = view.Components[0].ID
	} else if _, ok := byID[rootID]; !ok {
		return fmt.Errorf("a2ui view: root %q does not match any component id", rootID)
	}

	// Validate child references exist, graph is acyclic, and nesting depth <= MaxA2UIViewDepth.
	for i, c := range view.Components {
		for j, childID := range c.Children {
			if _, ok := byID[childID]; !ok {
				return fmt.Errorf("a2ui view: components[%d].children[%d] %q does not resolve", i, j, childID)
			}
		}
	}
	const (
		visitUnseen = 0
		visitActive = 1
		visitDone   = 2
	)
	state := make([]uint8, len(view.Components))
	memoDepth := make([]int, len(view.Components))
	var dfs func(idx int, depth int) (int, error)
	dfs = func(idx int, depth int) (int, error) {
		if depth > MaxA2UIViewDepth {
			return 0, fmt.Errorf("a2ui view: component %q exceeds nesting depth %d", view.Components[idx].ID, MaxA2UIViewDepth)
		}
		if state[idx] == visitActive {
			return 0, fmt.Errorf("a2ui view: cycle detected involving component %q", view.Components[idx].ID)
		}
		if state[idx] == visitDone {
			if depth+memoDepth[idx] > MaxA2UIViewDepth {
				return 0, fmt.Errorf("a2ui view: component %q exceeds nesting depth %d", view.Components[idx].ID, MaxA2UIViewDepth)
			}
			return memoDepth[idx], nil
		}
		state[idx] = visitActive
		maxSub := 0
		for _, childID := range view.Components[idx].Children {
			sub, err := dfs(byID[childID], depth+1)
			if err != nil {
				return 0, err
			}
			if sub+1 > maxSub {
				maxSub = sub + 1
			}
		}
		state[idx] = visitDone
		memoDepth[idx] = maxSub
		return maxSub, nil
	}
	if _, err := dfs(byID[rootID], 0); err != nil {
		return err
	}
	for i := range view.Components {
		if state[i] == visitUnseen {
			if _, err := dfs(i, 0); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateA2UIComponentRules(idx int, c A2UIComponent) error {
	prefix := fmt.Sprintf("a2ui view: components[%d] (%s)", idx, c.ID)
	switch c.Type {
	case "grade-badge":
		if _, hasGrade := c.Props["grade"]; hasGrade {
			return fmt.Errorf("%s: grade value in payload is unrepresentable", prefix)
		}
		if _, hasValue := c.Props["value"]; hasValue {
			return fmt.Errorf("%s: grade value in payload is unrepresentable", prefix)
		}
	case "chart":
		kind, _ := c.Props["kind"].(string)
		if kind != "bar" && kind != "line" {
			return fmt.Errorf("%s: chart kind must be bar or line", prefix)
		}
		rawSeries, ok := c.Props["series"].([]any)
		if !ok || len(rawSeries) == 0 {
			return fmt.Errorf("%s: chart requires at least 1 series", prefix)
		}
		if len(rawSeries) > MaxA2UIChartSeries {
			return fmt.Errorf("%s: chart exceeds %d series limit", prefix, MaxA2UIChartSeries)
		}
		totalPoints := 0
		for _, item := range rawSeries {
			sm, ok := item.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: chart series entry must be an object", prefix)
			}
			pts, _ := sm["points"].([]any)
			totalPoints += len(pts)
		}
		if totalPoints > MaxA2UIChartPoints {
			return fmt.Errorf("%s: chart exceeds %d points limit", prefix, MaxA2UIChartPoints)
		}
	case "media":
		if _, hasURL := c.Props["url"]; hasURL {
			return fmt.Errorf("%s: media refuses url in committed view payload", prefix)
		}
		if _, hasSrc := c.Props["src"]; hasSrc {
			return fmt.Errorf("%s: media refuses src in committed view payload", prefix)
		}
		ref := firstNonEmptyString(c.Props, "outputRef", "path")
		if !isSafeA2UIWorktreePath(ref) {
			return fmt.Errorf("%s: media must name a safe same-state output path", prefix)
		}
	case "output-link":
		ref := firstNonEmptyString(c.Props, "outputRef", "path")
		if !isSafeA2UIWorktreePath(ref) {
			return fmt.Errorf("%s: output-link %q is not a safe same-state output path", prefix, ref)
		}
	case "object-link":
		ref, _ := c.Props["objectRef"].(string)
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("%s: object-link requires a non-empty objectRef", prefix)
		}
	case "checklist":
		if items, ok := c.Props["items"].([]any); ok {
			for j, it := range items {
				if im, ok := it.(map[string]any); ok {
					if st, ok := im["state"].(string); ok && st != "" && !a2uiChecklistStates[st] {
						return fmt.Errorf("%s: checklist items[%d] has invalid state %q", prefix, j, st)
					}
				}
			}
		}
	}
	return nil
}

func firstNonEmptyString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func isSafeA2UIWorktreePath(p string) bool {
	if len(p) == 0 || len(p) > 256 {
		return false
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "-") || strings.HasPrefix(p, "//") {
		return false
	}
	if strings.ContainsRune(p, '\\') {
		return false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	if a2uiSchemePattern.MatchString(p) {
		return false
	}
	if p == ".." || strings.HasPrefix(p, "../") || strings.HasSuffix(p, "/..") || strings.Contains(p, "/../") {
		return false
	}
	return true
}

func validateA2UIProps(path string, v any, depth int) error {
	if depth > MaxA2UIPropDepth {
		return fmt.Errorf("a2ui view: %s exceeds maximum nesting depth %d", path, MaxA2UIPropDepth)
	}
	switch val := v.(type) {
	case nil, bool, float64, int, int64, json.Number:
		return nil
	case string:
		return validateA2UIString(path, val)
	case []any:
		for i, elem := range val {
			if err := validateA2UIProps(fmt.Sprintf("%s[%d]", path, i), elem, depth+1); err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		for k, elem := range val {
			if a2uiForbiddenPropKeys[strings.ToLower(strings.TrimSpace(k))] {
				return fmt.Errorf("a2ui view: %s.%s is forbidden (no arbitrary CSS or raw HTML)", path, k)
			}
			if err := validateA2UIString(path+"."+k, k); err != nil {
				return err
			}
			if err := validateA2UIProps(path+"."+k, elem, depth+1); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("a2ui view: %s has unsupported value type %T", path, v)
	}
}

func validateA2UIString(path, s string) error {
	if !utf8.ValidString(s) {
		return fmt.Errorf("a2ui view: %s must be valid UTF-8", path)
	}
	for _, r := range s {
		if r == 0 || (unicode.IsControl(r) && r != '\n' && r != '\t') {
			return fmt.Errorf("a2ui view: %s contains forbidden control character", path)
		}
	}
	if a2uiHTMLTagPattern.MatchString(s) {
		return fmt.Errorf("a2ui view: %s contains forbidden raw HTML or script tag", path)
	}
	if a2uiEventAttrPattern.MatchString(s) {
		return fmt.Errorf("a2ui view: %s contains forbidden inline event handler", path)
	}
	if a2uiExternalURLPattern.MatchString(s) {
		return fmt.Errorf("a2ui view: %s contains forbidden URL scheme (external http/https, javascript:, vbscript:, or data: URLs are refused)", path)
	}
	if a2uiCSSFuncPattern.MatchString(s) {
		return fmt.Errorf("a2ui view: %s contains forbidden CSS directive", path)
	}
	return nil
}

// ComputeA2UIViewDigest returns the canonical SHA-256 digest ("sha256:<hex>") of view.
func ComputeA2UIViewDigest(view A2UIView) (string, error) {
	b, err := json.Marshal(view)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// NextA2UIViewRevision validates view and builds the next monotonic revision for (episode, purpose).
func NextA2UIViewRevision(episode string, view A2UIView, prev *A2UIViewRevision, recordedAt time.Time, actor string) (A2UIViewRevision, error) {
	if !EpisodeGrammar.MatchString(episode) {
		return A2UIViewRevision{}, fmt.Errorf("a2ui view revision: invalid episode id %q", episode)
	}
	if view.Version == "" {
		view.Version = A2UIProtocolVersion
	}
	if view.CatalogID == "" {
		view.CatalogID = A2UICatalogID
	}
	if err := ValidateA2UIViewStruct(view); err != nil {
		return A2UIViewRevision{}, err
	}
	if view.Root == "" && len(view.Components) > 0 {
		view.Root = view.Components[0].ID
	}
	revNum := 1
	prevDigest := ""
	if prev != nil {
		if prev.Episode != episode || prev.Purpose != view.Purpose {
			return A2UIViewRevision{}, fmt.Errorf("a2ui view revision: previous revision (%s/%s) does not match (%s/%s)", prev.Episode, prev.Purpose, episode, view.Purpose)
		}
		if prev.Revision < 1 {
			return A2UIViewRevision{}, fmt.Errorf("a2ui view revision: previous revision number %d must be >= 1", prev.Revision)
		}
		revNum = prev.Revision + 1
		prevDigest = prev.Digest
	}
	digest, err := ComputeA2UIViewDigest(view)
	if err != nil {
		return A2UIViewRevision{}, err
	}
	if actor == "" {
		actor = "agent"
	}
	return A2UIViewRevision{
		Schema:     A2UIViewSchema,
		Episode:    episode,
		Purpose:    view.Purpose,
		Revision:   revNum,
		RecordedAt: recordedAt.UTC().Format(time.RFC3339),
		Digest:     digest,
		Previous:   prevDigest,
		Actor:      actor,
		View:       view,
	}, nil
}

// ValidateA2UIViewRevision performs fail-closed validation on a stored revision before serving.
func ValidateA2UIViewRevision(rev A2UIViewRevision) error {
	if rev.Schema != A2UIViewSchema {
		return fmt.Errorf("a2ui view revision: schema %q, want %q", rev.Schema, A2UIViewSchema)
	}
	if !EpisodeGrammar.MatchString(rev.Episode) {
		return fmt.Errorf("a2ui view revision: invalid episode %q", rev.Episode)
	}
	if !a2uiPurposePattern.MatchString(rev.Purpose) {
		return fmt.Errorf("a2ui view revision: invalid purpose %q", rev.Purpose)
	}
	if rev.Revision < 1 {
		return fmt.Errorf("a2ui view revision: revision %d must be >= 1", rev.Revision)
	}
	if _, err := time.Parse(time.RFC3339, rev.RecordedAt); err != nil {
		return fmt.Errorf("a2ui view revision: recordedAt %q is not RFC 3339", rev.RecordedAt)
	}
	if rev.View.Purpose != rev.Purpose {
		return fmt.Errorf("a2ui view revision: purpose mismatch (%q vs %q)", rev.Purpose, rev.View.Purpose)
	}
	if err := ValidateA2UIViewStruct(rev.View); err != nil {
		return err
	}
	wantDigest, err := ComputeA2UIViewDigest(rev.View)
	if err != nil {
		return err
	}
	if rev.Digest != wantDigest {
		return fmt.Errorf("a2ui view revision: digest %q does not match content digest %q", rev.Digest, wantDigest)
	}
	return nil
}
