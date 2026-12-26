package worldappail

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunBrowserAppLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	appsDir := filepath.Join("..", "..", "apps")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// 1. Describe action
	desc, err := Run(ctx, bin, appsDir, Request{App: "browser", Action: "describe"})
	if err != nil {
		t.Fatalf("describe failed: %v", err)
	}
	if !desc.OK || desc.App != "browser" || len(desc.A2UICards) != 1 {
		t.Fatalf("unexpected describe response: %+v", desc)
	}
	if desc.Plan["session_scoped"] != true || desc.Plan["grant_scope"] != "connector:browser:read" {
		t.Fatalf("unexpected describe plan: %+v", desc.Plan)
	}

	// 2. browse_plan clamps viewport bounds and emits chain + A2UI card
	planResp, err := Run(ctx, bin, appsDir, Request{
		App:    "browser",
		Action: "browse_plan",
		Params: map[string]any{
			"url":        "https://example.com/docs",
			"tool":       "browser_take_screenshot",
			"viewport_w": 100,
			"viewport_h": 5000,
		},
	})
	if err != nil {
		t.Fatalf("browse_plan failed: %v", err)
	}
	if !planResp.OK || planResp.Chain == nil || planResp.Chain.NextApp != "browser" || planResp.Chain.Mode != "browser_take_screenshot" {
		t.Fatalf("unexpected browse_plan response: %+v", planResp)
	}
	if planResp.Plan["viewport_w"] != float64(320) || planResp.Plan["viewport_h"] != float64(1200) {
		t.Fatalf("expected clamped viewport 320x1200, got %+v", planResp.Plan)
	}
	if len(planResp.A2UICards) != 1 || !strings.Contains(string(planResp.A2UICards[0]), "Browse Plan") {
		t.Fatalf("expected Browse Plan A2UI card, got %+v", planResp.A2UICards)
	}

	// 3. browse_plan defaults viewport to 1280x800 and allows loopback http
	loopResp, err := Run(ctx, bin, appsDir, Request{
		App:    "browser",
		Action: "browse_plan",
		Params: map[string]any{
			"url": "http://127.0.0.1:7644/surface",
		},
	})
	if err != nil {
		t.Fatalf("loopback browse_plan failed: %v", err)
	}
	if !loopResp.OK || loopResp.Plan["viewport_w"] != float64(1280) || loopResp.Plan["viewport_h"] != float64(800) {
		t.Fatalf("expected default 1280x800 loopback plan, got %+v", loopResp)
	}

	// 4. Unsafe URLs and disallowed tools refused by AILANG
	for _, badURL := range []string{
		"file:///etc/passwd",
		"javascript:alert(1)",
		"data:text/html,hi",
		"https://169.254.169.254/latest/meta-data/",
		"http://example.com/",
	} {
		badResp, err := Run(ctx, bin, appsDir, Request{
			App:    "browser",
			Action: "browse_plan",
			Params: map[string]any{"url": badURL, "tool": "browser_snapshot"},
		})
		if err != nil {
			t.Fatalf("browse_plan (%s) run error: %v", badURL, err)
		}
		if badResp.OK || !strings.Contains(badResp.Error, "disallowed browser url") {
			t.Fatalf("expected AILANG refusal for %q, got %+v", badURL, badResp)
		}
	}

	badToolResp, err := Run(ctx, bin, appsDir, Request{
		App:    "browser",
		Action: "browse_plan",
		Params: map[string]any{"url": "https://example.com/", "tool": "browser_evaluate"},
	})
	if err != nil {
		t.Fatalf("bad tool run error: %v", err)
	}
	if badToolResp.OK || !strings.Contains(badToolResp.Error, "unsupported browser tool") {
		t.Fatalf("expected AILANG refusal for browser_evaluate, got %+v", badToolResp)
	}

	// 5. capture_card builds A2UI page-inspection card from title/url/console_count
	capResp, err := Run(ctx, bin, appsDir, Request{
		App:    "browser",
		Action: "capture_card",
		Params: map[string]any{
			"title":         "World Surface",
			"url":           "http://localhost:7644/surface",
			"console_count": 2,
		},
	})
	if err != nil {
		t.Fatalf("capture_card failed: %v", err)
	}
	if !capResp.OK || len(capResp.A2UICards) != 1 {
		t.Fatalf("unexpected capture_card response: %+v", capResp)
	}
	if !strings.Contains(string(capResp.A2UICards[0]), "Page Inspection") || !strings.Contains(string(capResp.A2UICards[0]), "World Surface") {
		t.Fatalf("unexpected capture_card A2UI card: %s", string(capResp.A2UICards[0]))
	}
	if capResp.Plan["console_count"] != float64(2) {
		t.Fatalf("expected console_count=2, got %+v", capResp.Plan)
	}

	// 6. capture_card refuses unsafe URL
	badCap, err := Run(ctx, bin, appsDir, Request{
		App:    "browser",
		Action: "capture_card",
		Params: map[string]any{"title": "XSS", "url": "javascript:alert(1)", "console_count": 0},
	})
	if err != nil {
		t.Fatalf("bad capture_card run error: %v", err)
	}
	if badCap.OK {
		t.Fatalf("expected capture_card refusal for javascript: url, got %+v", badCap)
	}

	// 7. Unsupported action refused by AILANG
	badAct, err := Run(ctx, bin, appsDir, Request{App: "browser", Action: "click"})
	if err != nil {
		t.Fatalf("bad action run error: %v", err)
	}
	if badAct.OK || !strings.Contains(badAct.Error, "unsupported browser app action") {
		t.Fatalf("expected unsupported action refusal, got %+v", badAct)
	}
}
