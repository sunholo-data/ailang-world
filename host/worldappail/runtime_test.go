package worldappail

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func resolvePinnedAilang(t *testing.T) string {
	t.Helper()
	if env := strings.TrimSpace(os.Getenv("AILANG_BIN")); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, rel := range []string{
			filepath.Join(".pinned-ailang", "v1.8.0", "ailang"),
			filepath.Join(".pinned-ailang", "ailang"),
		} {
			p := filepath.Join(home, rel)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	t.Skip("pinned ailang binary not found in environment or ~/.pinned-ailang")
	return ""
}

func TestRunFilesAppLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// 1. Describe action
	desc, err := Run(ctx, bin, "", Request{App: "files", Action: "describe"})
	if err != nil {
		t.Fatalf("describe failed: %v", err)
	}
	if !desc.OK || len(desc.A2UICards) != 1 {
		t.Fatalf("unexpected describe response: %+v", desc)
	}

	// 2. Open plan for Word document -> AILANG decides to chain docparse
	openResp, err := Run(ctx, bin, "", Request{
		App:    "files",
		Action: "open_plan",
		Params: map[string]any{"filename": "proposal.docx", "chain_depth": 0},
	})
	if err != nil {
		t.Fatalf("open_plan failed: %v", err)
	}
	if !openResp.OK || openResp.Chain == nil || openResp.Chain.NextApp != "docparse" {
		t.Fatalf("expected docparse chain for .docx, got %+v", openResp)
	}
	if openResp.Plan["format_label"] != "Word (.docx)" {
		t.Fatalf("unexpected format_label: %+v", openResp.Plan)
	}

	// 3. Export plan for PowerPoint -> AILANG decides docparse_convert + emits A2UI card
	expResp, err := Run(ctx, bin, "", Request{
		App:    "files",
		Action: "export_plan",
		Params: map[string]any{"filename": "deck.md", "export_ext": ".pptx", "content_bytes": 1200, "chain_depth": 1},
	})
	if err != nil {
		t.Fatalf("export_plan failed: %v", err)
	}
	if !expResp.OK || expResp.Chain == nil || expResp.Chain.NextApp != "docparse" || expResp.Chain.TargetExt != ".pptx" {
		t.Fatalf("expected docparse convert chain for .pptx, got %+v", expResp)
	}
	if len(expResp.A2UICards) != 1 || !strings.Contains(string(expResp.A2UICards[0]), "Export Plan") {
		t.Fatalf("expected Export Plan A2UI card, got %+v", expResp.A2UICards)
	}

	// 4. Disallowed extension refused by AILANG
	badResp, err := Run(ctx, bin, "", Request{
		App:    "files",
		Action: "export_plan",
		Params: map[string]any{"filename": "bad.md", "export_ext": ".exe", "content_bytes": 10},
	})
	if err != nil {
		t.Fatalf("bad export_plan run error: %v", err)
	}
	if badResp.OK || !strings.Contains(badResp.Error, "unsupported export extension") {
		t.Fatalf("expected AILANG refusal for .exe, got %+v", badResp)
	}

	// 5. Slug traversal refused before executing anything
	if _, err := Run(ctx, bin, "", Request{App: "../evil", Action: "describe"}); err == nil {
		t.Fatal("expected invalid slug error")
	}
}
