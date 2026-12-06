package surface

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestValidateA2UIViewAll15CatalogComponents(t *testing.T) {
	want := []string{
		"action-button", "card", "chart", "checklist", "choice",
		"column", "grade-badge", "list", "media", "object-link",
		"output-link", "row", "table", "text", "timeline",
	}
	got := A2UICatalogComponents()
	if len(got) != 15 || strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("catalog = %v, want %v", got, want)
	}

	raw := `{
		"schema": "world/a2ui-view/v1",
		"version": "1.0",
		"purpose": "plan",
		"title": "Episode Plan & Metrics",
		"root": "root",
		"components": [
			{"id": "root", "type": "column", "children": ["hdr", "split", "tbl", "chk", "tl", "ch", "med", "out", "obj", "gb", "ask", "act"]},
			{"id": "hdr", "type": "card", "children": ["intro"], "props": {"title": "Overview"}},
			{"id": "intro", "type": "text", "props": {"text": "Building backend views"}},
			{"id": "split", "type": "row", "children": ["lst"]},
			{"id": "lst", "type": "list", "props": {"items": ["First", "Second"]}},
			{"id": "tbl", "type": "table", "props": {"columns": ["File", "Status"], "rows": [["views.go", "done"]]}},
			{"id": "chk", "type": "checklist", "props": {"items": [{"label": "Schema", "state": "done"}, {"label": "Tests", "state": "working"}]}},
			{"id": "tl", "type": "timeline", "props": {"events": [{"label": "Started", "at": "2026-12-06T12:00:00Z"}]}},
			{"id": "ch", "type": "chart", "props": {"kind": "line", "series": [{"name": "ms", "points": [{"x": "1", "y": 12}, {"x": "2", "y": 9}]}]}},
			{"id": "med", "type": "media", "props": {"outputRef": "artifacts/plot.png", "mediaKind": "image"}},
			{"id": "out", "type": "output-link", "props": {"outputRef": "host/surface/views.go", "label": "View diff"}},
			{"id": "obj", "type": "object-link", "props": {"objectRef": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}},
			{"id": "gb", "type": "grade-badge", "props": {"objectRef": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}},
			{"id": "ask", "type": "choice", "props": {"label": "Ship now?", "options": ["yes", "no"]}},
			{"id": "act", "type": "action-button", "props": {"label": "Run tests", "action": "test"}}
		]
	}`

	view, err := ValidateA2UIView([]byte(raw))
	if err != nil {
		t.Fatalf("expected valid 15-component view, got error: %v", err)
	}
	if view.Purpose != "plan" || view.Root != "root" || len(view.Components) != 15 {
		t.Fatalf("unexpected decoded view: purpose=%q root=%q count=%d", view.Purpose, view.Root, len(view.Components))
	}
}

func TestValidateA2UIViewRejectsUnknownAndAppInputComponents(t *testing.T) {
	cases := []struct {
		name string
		kind string
		want string
	}{
		{"modal", "modal", "not in World's closed catalog"},
		{"tabs", "tabs", "not in World's closed catalog"},
		{"raw html div", "div", "not in World's closed catalog"},
		{"script tag", "script", "not in World's closed catalog"},
		{"text-input", "text-input", "requires app mode"},
		{"number-input", "number-input", "requires app mode"},
		{"toggle", "toggle", "requires app mode"},
		{"file-picker", "file-picker", "requires app mode"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"c1","type":%q}]}`, tc.kind)
			_, err := ValidateA2UIView([]byte(raw))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestValidateA2UIViewSecurityBans(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "script tag in text",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"hello <script>alert(1)</script>"}}]}`,
			want: "forbidden raw HTML or script tag",
		},
		{
			name: "script tag in title",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","title":"<SCRIPT>x</SCRIPT>","components":[{"id":"c1","type":"text","props":{"text":"ok"}}]}`,
			want: "forbidden raw HTML or script tag",
		},
		{
			name: "iframe tag",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"<iframe src=x>"}}]}`,
			want: "forbidden raw HTML or script tag",
		},
		{
			name: "inline event handler",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"x onerror=alert(1)"}}]}`,
			want: "forbidden inline event handler",
		},
		{
			name: "javascript uri",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"javascript:alert(1)"}}]}`,
			want: "forbidden URL scheme",
		},
		{
			name: "https external url",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"see https://evil.example/pwn"}}]}`,
			want: "forbidden URL scheme",
		},
		{
			name: "http external url",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"http://evil.example/a"}}]}`,
			want: "forbidden URL scheme",
		},
		{
			name: "data uri",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"data:text/html,hi"}}]}`,
			want: "forbidden URL scheme",
		},
		{
			name: "arbitrary css style prop",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"ok","style":"color:red"}}]}`,
			want: "no arbitrary CSS or raw HTML",
		},
		{
			name: "nested css className prop",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"nested":{"className":"x"}}}]}`,
			want: "no arbitrary CSS or raw HTML",
		},
		{
			name: "css @import in string",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"c1","type":"text","props":{"text":"@import 'a.css'"}}]}`,
			want: "forbidden CSS directive",
		},
		{
			name: "grade-badge with payload grade",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"summary","components":[{"id":"g1","type":"grade-badge","props":{"objectRef":"sha256:abc","grade":"PASS"}}]}`,
			want: "grade value in payload is unrepresentable",
		},
		{
			name: "media with url",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"outputs","components":[{"id":"m1","type":"media","props":{"outputRef":"out.png","url":"/surface/blob"}}]}`,
			want: "media refuses url",
		},
		{
			name: "media path traversal",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"outputs","components":[{"id":"m1","type":"media","props":{"outputRef":"../etc/passwd"}}]}`,
			want: "safe same-state output path",
		},
		{
			name: "output-link absolute path",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"outputs","components":[{"id":"o1","type":"output-link","props":{"outputRef":"/etc/passwd"}}]}`,
			want: "safe same-state output path",
		},
		{
			name: "chart too many series",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"perf","components":[{"id":"ch","type":"chart","props":{"kind":"bar","series":[{"points":[1]},{"points":[2]},{"points":[3]}]}}]}`,
			want: "exceeds 2 series limit",
		},
		{
			name: "unknown top-level field",
			raw:  `{"schema":"world/a2ui-view/v1","purpose":"plan","extra":true,"components":[{"id":"c1","type":"text","props":{"text":"ok"}}]}`,
			want: "invalid JSON",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateA2UIView([]byte(tc.raw))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestValidateA2UIViewLimitsAndGraph(t *testing.T) {
	t.Run("oversize payload > 64 KiB", func(t *testing.T) {
		big := strings.Repeat("a", MaxA2UIViewBytes+10)
		raw := fmt.Sprintf(`{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"c1","type":"text","props":{"text":%q}}]}`, big)
		_, err := ValidateA2UIView([]byte(raw))
		if err == nil || !strings.Contains(err.Error(), "exceeds 65536 byte cap") {
			t.Fatalf("expected oversize error, got %v", err)
		}
	})

	t.Run("too many components > 200", func(t *testing.T) {
		comps := make([]A2UIComponent, MaxA2UIViewComponents+1)
		for i := range comps {
			comps[i] = A2UIComponent{ID: fmt.Sprintf("c%d", i), Type: "text", Props: map[string]any{"text": "x"}}
		}
		b, _ := json.Marshal(A2UIView{Schema: A2UIViewSchema, Purpose: "plan", Components: comps})
		_, err := ValidateA2UIView(b)
		if err == nil || !strings.Contains(err.Error(), "exceeds 200 component cap") {
			t.Fatalf("expected component cap error, got %v", err)
		}
	})

	t.Run("cycle rejected", func(t *testing.T) {
		raw := `{"schema":"world/a2ui-view/v1","purpose":"plan","root":"a","components":[
			{"id":"a","type":"column","children":["b"]},
			{"id":"b","type":"column","children":["a"]}
		]}`
		_, err := ValidateA2UIView([]byte(raw))
		if err == nil || !strings.Contains(err.Error(), "cycle detected") {
			t.Fatalf("expected cycle error, got %v", err)
		}
	})

	t.Run("depth > 16 rejected", func(t *testing.T) {
		comps := make([]A2UIComponent, MaxA2UIViewDepth+2)
		for i := range comps {
			var ch []string
			if i+1 < len(comps) {
				ch = []string{fmt.Sprintf("n%d", i+1)}
			}
			comps[i] = A2UIComponent{ID: fmt.Sprintf("n%d", i), Type: "column", Children: ch}
		}
		b, _ := json.Marshal(A2UIView{Schema: A2UIViewSchema, Purpose: "plan", Root: "n0", Components: comps})
		_, err := ValidateA2UIView(b)
		if err == nil || !strings.Contains(err.Error(), "exceeds nesting depth 16") {
			t.Fatalf("expected depth error, got %v", err)
		}
	})

	t.Run("dangling child id rejected", func(t *testing.T) {
		raw := `{"schema":"world/a2ui-view/v1","purpose":"plan","components":[{"id":"a","type":"column","children":["missing"]}]}`
		_, err := ValidateA2UIView([]byte(raw))
		if err == nil || !strings.Contains(err.Error(), "does not resolve") {
			t.Fatalf("expected unresolved child error, got %v", err)
		}
	})
}

func TestNextA2UIViewRevisionAndTamperDetection(t *testing.T) {
	v1, err := ValidateA2UIView([]byte(`{"schema":"world/a2ui-view/v1","purpose":"plan","title":"Plan v1","components":[{"id":"t1","type":"text","props":{"text":"Step 1"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	rev1, err := NextA2UIViewRevision("wa1", v1, nil, t0, "agent")
	if err != nil {
		t.Fatal(err)
	}
	if rev1.Revision != 1 || rev1.Previous != "" || !strings.HasPrefix(rev1.Digest, "sha256:") {
		t.Fatalf("unexpected rev1: %+v", rev1)
	}
	if err := ValidateA2UIViewRevision(rev1); err != nil {
		t.Fatalf("rev1 failed validation: %v", err)
	}

	v2, err := ValidateA2UIView([]byte(`{"schema":"world/a2ui-view/v1","purpose":"plan","title":"Plan v2","components":[{"id":"t1","type":"text","props":{"text":"Step 2"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	rev2, err := NextA2UIViewRevision("wa1", v2, &rev1, t0.Add(time.Minute), "agent")
	if err != nil {
		t.Fatal(err)
	}
	if rev2.Revision != 2 || rev2.Previous != rev1.Digest || rev2.Digest == rev1.Digest {
		t.Fatalf("unexpected rev2: %+v", rev2)
	}
	if err := ValidateA2UIViewRevision(rev2); err != nil {
		t.Fatalf("rev2 failed validation: %v", err)
	}

	// Tamper with view content after revision creation — ValidateA2UIViewRevision must fail closed.
	tampered := rev2
	tampered.View.Title = "Tampered"
	if err := ValidateA2UIViewRevision(tampered); err == nil || !strings.Contains(err.Error(), "does not match content digest") {
		t.Fatalf("expected digest mismatch on tampered revision, got %v", err)
	}
}
