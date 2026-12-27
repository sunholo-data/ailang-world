package daemon

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sunholo-data/ailang-world/host/worldappail"
)

// formatDocsConnectorMarkdown hands a stored docs connector response to
// apps/docs/app.ail, which unwraps, parses and formats it. There is no Go copy
// of those rules: a failure is returned for the caller to show.
func (d *Daemon) formatDocsConnectorMarkdown(ctx context.Context, raw []byte, tool string, args map[string]any) (string, error) {
	resp, err := worldappail.RunInDirs(ctx, d.resolveAssistantAilangBin(), d.appAILSearchDirs(), worldappail.Request{
		App:    "docs",
		Action: "format_output",
		Params: map[string]any{"raw": string(raw), "tool": tool, "args": args},
	})
	if err != nil {
		return "", fmt.Errorf("format docs output: %w", err)
	}
	if !resp.OK {
		return "", fmt.Errorf("format docs output: %s", resp.Error)
	}
	md := strings.TrimRight(resp.SummaryMarkdown, "\n")
	if md == "" {
		return "", errors.New("format docs output: docs/app.ail returned no document")
	}
	return md + "\n", nil
}
