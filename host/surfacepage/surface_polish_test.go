package surfacepage

import (
	"os"
	"regexp"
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

func TestA2UICardReadability(t *testing.T) {
	// A workspace column can be narrower than a single SHA-256 reference.
	// Let IDs wrap while leaving space for checklist state and provenance.
	css := readAppFile(t, "a2ui.css")
	for _, rule := range []struct{ selector, declaration string }{
		{".a2ui-card-head", "flex-wrap: wrap"},
		{".a2ui-card-head", "overflow-wrap: anywhere"},
		{".a2ui-card-sub", "color: var(--sub)"},
		{".a2ui-step-label", "flex: 1 1 10ch"},
		{".a2ui-step-label", "overflow-wrap: anywhere"},
	} {
		_, block, found := strings.Cut(css, "\n"+rule.selector+" {")
		block, _, _ = strings.Cut(block, "}")
		if !found || !strings.Contains(block, rule.declaration+";") {
			t.Errorf("%s missing %s", rule.selector, rule.declaration)
		}
	}
}

func TestA2UITableLongValues(t *testing.T) {
	// A digest must be able to shrink without splitting adjacent CLAIMED badges.
	css := readAppFile(t, "a2ui.css")
	_, block, found := strings.Cut(css, "\n.a2ui-table td .a2ui-text-span {")
	block, _, _ = strings.Cut(block, "}")
	if !found || !strings.Contains(block, "overflow-wrap: anywhere;") {
		t.Error("long table values should wrap within the workspace column")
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
