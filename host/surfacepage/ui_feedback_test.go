package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUIFeedbackPickerAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`id="ui-note-btn"`,
		`id="ui-note-count"`,
		`aria-keyshortcuts="Shift+F"`,
		`.ui-picker-banner`,
		`.ui-feedback-popover`,
		`.ui-feedback-drawer`,
		`.ui-picker-hover`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing %q", token)
		}
	}
	for _, token := range []string{
		`WorldUIFeedback`,
		`/surface/ui-feedback.json`,
		`/surface/ui-feedback`,
		`buildCompactSelector`,
		`computePopoverPosition`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing %q", token)
		}
	}
}

func TestUIFeedbackHelpersNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "ui-feedback.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
require(process.argv[1]);
const api = globalThis.WorldUIFeedback;
assert.ok(api, 'WorldUIFeedback must be registered on globalThis');

// buildCompactSelector stops at nearest ID and skips ui-picker-hover
const parent = {
  nodeType: 1,
  tagName: 'SECTION',
  id: 'head-space',
  classList: ['head'],
  parentElement: null,
  children: [],
};
const child = {
  nodeType: 1,
  tagName: 'BUTTON',
  id: '',
  classList: ['hbtn', 'ui-picker-hover', 'primary'],
  parentElement: parent,
  children: [],
  getAttribute(k) { return k === 'aria-label' ? 'Branch heads toolbar' : null; },
};
parent.children = [child];

assert.equal(api.buildCompactSelector(child), '#head-space > button.hbtn.primary');
assert.equal(api.extractElementLabel(child), 'Branch heads toolbar');

// computePopoverPosition clamps within viewport bounds
const pos = api.computePopoverPosition({ left: 1350, right: 1420, top: 820, bottom: 860 }, 1440, 900, 340, 250);
assert.ok(pos.left >= 12 && pos.left + 340 <= 1440, 'left clamped: ' + pos.left);
assert.ok(pos.top >= 62 && pos.top + 250 <= 900, 'top clamped: ' + pos.top);

// isEditableTarget guards Shift+F hotkey
assert.equal(api.isEditableTarget({ tagName: 'INPUT' }), true);
assert.equal(api.isEditableTarget({ tagName: 'TEXTAREA' }), true);
assert.equal(api.isEditableTarget({ tagName: 'DIV', isContentEditable: true }), true);
assert.equal(api.isEditableTarget({ tagName: 'BUTTON', isContentEditable: false }), false);

// formatShortTime formats RFC3339 cleanly
assert.equal(api.formatShortTime('2026-12-16T10:09:20Z'), '2026-12-16 10:09Z');
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node ui-feedback helper test failed: %v\n%s", err, out)
	}
}
