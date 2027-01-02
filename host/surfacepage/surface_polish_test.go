package surfacepage

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func readAppFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("app/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestA2UICardHeaderReadability(t *testing.T) {
	// A workspace column can be narrower than a single SHA-256 reference.
	// Allow both a second line for metadata and breaks within the ID itself.
	css := readAppFile(t, "a2ui.css")
	for _, rule := range []struct{ selector, declaration string }{
		{".a2ui-card-head", "flex-wrap: wrap"},
		{".a2ui-card-head", "overflow-wrap: anywhere"},
		{".a2ui-card-sub", "color: var(--sub)"},
	} {
		_, block, found := strings.Cut(css, "\n"+rule.selector+" {")
		block, _, _ = strings.Cut(block, "}")
		if !found || !strings.Contains(block, rule.declaration+";") {
			t.Errorf("%s missing %s", rule.selector, rule.declaration)
		}
	}
}

func TestA2UIClaimedBadgeContrast(t *testing.T) {
	// Unbound data must be identifiable without hovering, even in dense tables.
	css := readAppFile(t, "a2ui.css")
	_, badge, found := strings.Cut(css, "\n.a2ui-claimed {")
	badge, _, _ = strings.Cut(badge, "}")
	if !found || !strings.Contains(badge, "color: var(--sub);") || !strings.Contains(badge, "background: var(--panel);") {
		t.Error("CLAIMED should use the readable secondary text and panel pair")
	}
	if regexp.MustCompile(`\.a2ui-claimed\s*\{[^}]*opacity:\s*0?\.`).MatchString(css) {
		t.Error("dimming CLAIMED reduces provenance contrast in Paper and Night")
	}
}

func TestHeadsInspectionOverridesInlineDepth(t *testing.T) {
	css := readAppFile(t, "head-inspect.css")
	// Only the inspected HTML card should rise above its neighbors. SVG
	// miniatures share a layer and must keep their projected paint order.
	rule := regexp.MustCompile(`\.hc-space :is\(\.hc-face, \.hc-rear:not\(\.hc-mini\)\)\.is-inspected\s*\{[^}]*z-index:\s*2147483647\s*!important`)
	if !rule.MatchString(css) {
		t.Error("hovered or keyboard-inspected Heads cards must override inline camera depth")
	}
}

// The Repos page is one more view of the Surface: the same links, in the same order, with itself current.
func TestReposPageSharesSurfaceNavigation(t *testing.T) {
	link := regexp.MustCompile(`<a href="([^"]+)" id="([a-z]+-angle)"( aria-current="page")?>([A-Za-z]+)`)
	views := func(page string) [][]string {
		_, nav, ok := strings.Cut(page, `<nav class="camera-angles" aria-label="View angle">`)
		if !ok {
			t.Fatal("page has no view navigation")
		}
		nav, _, _ = strings.Cut(nav, "</nav>")
		return link.FindAllStringSubmatch(nav, -1)
	}
	app, repos := views(readAppFile(t, "index.html")), views(string(ReposPage))
	if len(app) != 5 || len(repos) != len(app) {
		t.Fatalf("%d Surface views, %d Repos views", len(app), len(repos))
	}
	for i, want := range app {
		got := repos[i]
		if got[1] != want[1] || got[2] != want[2] || got[4] != want[4] {
			t.Errorf("view %d is %q, want %q", i, got[0], want[0])
		}
		if current := got[3] != ""; current != (got[4] == "Repos") {
			t.Errorf("%s: aria-current %v", got[4], current)
		}
	}
}

// The call pulse must stay on the compositor: anything else in its keyframes repaints on every frame.
func TestCallPulseIsComposited(t *testing.T) {
	css := readAppFile(t, "app.css")
	_, frames, ok := strings.Cut(css, "@keyframes world-call-pulse {")
	if !ok {
		t.Fatal("no world-call-pulse keyframes")
	}
	frames, _, _ = strings.Cut(frames, "\n}")
	for _, property := range regexp.MustCompile(`([a-z-]+):`).FindAllStringSubmatch(frames, -1) {
		if property[1] != "transform" && property[1] != "opacity" {
			t.Errorf("the pulse animates %s", property[1])
		}
	}
	still := `:where(.node, .hc-face, .hc-rear:not(.hc-mini))::after { animation: none;`
	if strings.Count(css, still) != 2 || !strings.Contains(css, "#root.reduced "+still) {
		t.Error("the pulse must stop for prefers-reduced-motion and for #root.reduced")
	}
	if strings.Contains(readAppFile(t, "head-status.css"), "backdrop-filter") {
		t.Error("head-status.css blurs an opaque toolbar")
	}
}

// Motion: Full / Reduced in Settings (#look) controls camera flights, pan/zoom easing, and status
// pulses. Keep its DOM wiring, reduced-motion CSS hooks, and brief explanation aligned (fb-1798322987-7b583f).
func TestReducedMotionWiring(t *testing.T) {
	js := readAppFile(t, "app.js")
	for _, want := range []string{
		`document.documentElement.dataset.motion = look.motion;`,
		`$('root').classList.toggle('reduced', look.motion === 'reduced');`,
		`aria-label="Motion" aria-describedby="look-motion-hint"`,
		`id="look-motion-hint"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js missing reduced-motion wiring %q", want)
		}
	}
	css := readAppFile(t, "app.css")
	for _, want := range []string{
		`[data-motion="reduced"] .live-pulse`,
		`#root.reduced .live-pulse { animation: none; }`,
		`[data-motion="reduced"] .draft-voice-indicator.is-listening .draft-voice-dot { animation: none; }`,
		`[data-motion="reduced"] #tl .node[data-elevation="low"] .halo`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("app.css missing reduced-motion rule %q", want)
		}
	}
	headCSS := readAppFile(t, "head-scene.css")
	if !strings.Contains(headCSS, `[data-motion="reduced"] .hc-face`) {
		t.Error("head-scene.css must also honor [data-motion=\"reduced\"]")
	}
}

func parseHexColor(t *testing.T, hex string) [3]float64 {
	t.Helper()
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		t.Fatalf("invalid hex color %q", hex)
	}
	var rgb [3]float64
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(h[i*2:i*2+2], 16, 8)
		if err != nil {
			t.Fatalf("invalid hex color %q: %v", hex, err)
		}
		rgb[i] = float64(v) / 255.0
	}
	return rgb
}

func wcagContrast(t *testing.T, fgHex, bgHex string) float64 {
	t.Helper()
	lum := func(hex string) float64 {
		rgb := parseHexColor(t, hex)
		for i, c := range rgb {
			if c <= 0.03928 {
				rgb[i] = c / 12.92
			} else {
				rgb[i] = math.Pow((c+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
	}
	l1, l2 := lum(fgHex), lum(bgHex)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func cssVarValue(t *testing.T, block, name string) string {
	t.Helper()
	re := regexp.MustCompile(regexp.QuoteMeta(name) + `\s*:\s*([^;]+);`)
	m := re.FindStringSubmatch(block)
	if len(m) < 2 {
		t.Fatalf("missing CSS custom property %s", name)
	}
	return strings.TrimSpace(m[1])
}

// Runtime dark mode maps both 'slate' and 'night' (and system dark) to data-theme="night".
// Every selector written for [data-theme="slate"] must also cover [data-theme="night"],
// except the legacy :root[data-theme="slate"] patch-token block whose tokens live in [data-theme="night"].
func TestNightThemeParityForSlateSelectors(t *testing.T) {
	cssFiles, err := filepath.Glob("app/*.css")
	if err != nil {
		t.Fatal(err)
	}
	ruleRe := regexp.MustCompile(`(?m)([^{}]+)\{`)
	for _, path := range cssFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range ruleRe.FindAllStringSubmatch(string(data), -1) {
			sel := strings.TrimSpace(m[1])
			if !strings.Contains(sel, `data-theme="slate"`) {
				continue
			}
			if sel == `:root[data-theme="slate"]` {
				continue
			}
			if !strings.Contains(sel, `data-theme="night"`) {
				t.Errorf("%s has slate-only dark rule without night parity: %q", path, sel)
			}
		}
	}
}

// Teal accent CTAs must use --onApp so Paper (#fff on #0f766e) and Night (#04201d on #2dd4bf)
// both clear WCAG AA, never falling back to white-on-bright-teal (1.86:1).
func TestTealAccentContrastInPaperAndNight(t *testing.T) {
	appCSS := readAppFile(t, "app.css")

	_, paperAppBlock, ok := strings.Cut(appCSS, `:root { --app:`)
	if !ok {
		t.Fatal("app.css missing :root --app block")
	}
	paperAppBlock, _, _ = strings.Cut(paperAppBlock, "}")
	paperAppBlock = "--app:" + paperAppBlock

	_, nightAppBlock, ok := strings.Cut(appCSS, `:root[data-theme="slate"], :root[data-theme="night"] { --app:`)
	if !ok {
		t.Fatal("app.css missing night --app block")
	}
	nightAppBlock, _, _ = strings.Cut(nightAppBlock, "}")
	nightAppBlock = "--app:" + nightAppBlock

	if cr := wcagContrast(t, cssVarValue(t, paperAppBlock, "--onApp"), cssVarValue(t, paperAppBlock, "--app")); cr < 4.5 {
		t.Errorf("Paper --onApp on --app contrast %.2f:1 < 4.5:1", cr)
	}
	if cr := wcagContrast(t, cssVarValue(t, nightAppBlock, "--onApp"), cssVarValue(t, nightAppBlock, "--app")); cr < 7.0 {
		t.Errorf("Night --onApp on --app contrast %.2f:1 < 7.0:1", cr)
	}

	checks := []struct {
		file, selector, want string
	}{
		{"app.css", ".app-node.pub .app-pill {", "color: var(--onApp)"},
		{"app.css", ".draft-assistant-intent-btn:hover {", "color: var(--onApp)"},
		{"a2ui.css", `[data-theme="night"] .a2ui-btn-primary {`, "color: #0c1117"},
		{"head-inspect.css", ".hc-finish-confirm-link {", "color: var(--onApp"},
		{"ui-feedback.css", ".ui-feedback-save {", "color: var(--onApp"},
		{"files-workbench.css", ".fsw-primary-btn {", "color: var(--onApp"},
		{"files-workbench.css", ".fsw-banner-link {", "color: var(--onApp"},
		{"files-workbench.css", ".fsw-side-dl:hover {", "color: var(--onApp"},
		{"mcp-workbench.css", ".mcpw-primary-btn {", "color: var(--onApp"},
		{"mcp-workbench.css", ".mcpw-run-dl:hover {", "color: var(--onApp"},
		{"assistant-workbench.css", ".asw-spotlight-tip-badge {", "color: var(--onApp"},
		{"agentq-workbench.css", ".aqw-download-link:hover {", "color: var(--onApp"},
		{"docparse-workbench.css", ".dpw-download-link:hover {", "color: var(--onApp"},
	}
	for _, c := range checks {
		css := readAppFile(t, c.file)
		_, block, found := strings.Cut(css, c.selector)
		block, _, _ = strings.Cut(block, "}")
		if !found || !strings.Contains(block, c.want) {
			t.Errorf("%s %s missing %q", c.file, c.selector, c.want)
		}
	}
}

// Secondary muted text (--faint) and status pills must clear WCAG AA (4.5:1) in both Paper and Night.
func TestFaintAndStatusContrastInPaperAndNight(t *testing.T) {
	appCSS := readAppFile(t, "app.css")

	_, paperBlock, ok := strings.Cut(appCSS, ":root {")
	if !ok {
		t.Fatal("app.css missing :root block")
	}
	paperBlock, _, _ = strings.Cut(paperBlock, "}")

	_, nightBlock, ok := strings.Cut(appCSS, `[data-theme="night"] {`)
	if !ok {
		t.Fatal("app.css missing [data-theme=\"night\"] block")
	}
	nightBlock, _, _ = strings.Cut(nightBlock, "}")

	surfaces := []string{"--bg", "--stageBg", "--panel", "--card", "--cardHead"}
	for _, tc := range []struct {
		name, block string
	}{
		{"Paper", paperBlock},
		{"Night", nightBlock},
	} {
		faint := cssVarValue(t, tc.block, "--faint")
		for _, surf := range surfaces {
			bg := cssVarValue(t, tc.block, surf)
			if cr := wcagContrast(t, faint, bg); cr < 4.5 {
				t.Errorf("%s --faint (%s) on %s (%s) = %.2f:1 < 4.5:1 WCAG AA", tc.name, faint, surf, bg, cr)
			}
		}
	}

	// Night overrides for hardcoded light-mode semantic status text.
	if !strings.Contains(appCSS, `[data-theme="night"] .draft-launch-status[data-tone="ok"]`) ||
		!strings.Contains(appCSS, `[data-theme="night"] .draft-launch-status[data-tone="error"]`) {
		t.Error("app.css missing Night overrides for .draft-launch-status")
	}
	headScene := readAppFile(t, "head-scene.css")
	_, livePill, found := strings.Cut(headScene, ".hc-repo-live {")
	livePill, _, _ = strings.Cut(livePill, "}")
	if !found || !strings.Contains(livePill, "var(--sealSignedBg)") || !strings.Contains(livePill, "var(--sealSignedFg)") {
		t.Error("head-scene.css .hc-repo-live must use --sealSignedBg/--sealSignedFg tokens for Paper and Night contrast")
	}
	filesCSS := readAppFile(t, "files-workbench.css")
	if !strings.Contains(filesCSS, `:root[data-theme="night"] .fsw-banner.is-error`) {
		t.Error("files-workbench.css missing Night override for .fsw-banner.is-error")
	}
}
