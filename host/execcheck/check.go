package execcheck

import (
	"cmp"
	"slices"

	"github.com/sunholo-data/ailang-world/host/broker"
)

type Finding struct {
	Code, Project     string
	Commands, Presets []string
	Path, Detail, Fix string
}

// Check assembles findings from decoded evidence for one project.
func Check(profile *broker.ExecProfile, presets []Preset, facts []fact) []Finding {
	var findings []Finding
	long := Finding{Code: "long-grant-missing", Project: profile.Project, Detail: "long commands need Workspace.ExecLong", Fix: "Review Workspace.ExecLong in the named presets."}
	for name, cmd := range profile.Commands {
		if cmd.LongTimeoutMS > 0 {
			long.Commands = append(long.Commands, name)
		}
	}
	for _, preset := range presets {
		if longGrantMissing(preset.Exec, preset.Long, len(long.Commands)) {
			long.Presets = append(long.Presets, preset.Name)
		}
	}
	if len(long.Presets) > 0 {
		findings = append(findings, long)
	}
	groups := map[[2]string]int{}
	for _, f := range facts {
		item := Finding{Project: profile.Project, Path: f.path}
		switch toolPathFinding(f.known, f.absolute, f.underHome, f.covered, f.inBaseTree, f.inCheckout, f.linked) {
		case 1:
			item.Code, item.Detail, item.Fix = "toolchain-not-in-worktree", "missing from the local base tree", "Install dependencies in each worktree or review profile init."
		case 2:
			item.Code, item.Detail, item.Fix = "toolchain-outside-read-roots", "HOME path outside read_roots", "Review the tool and its symlink targets in read_roots."
		default:
			continue
		}
		key := [2]string{item.Code, item.Path}
		index, ok := groups[key]
		if !ok {
			index = len(findings)
			groups[key] = index
			findings = append(findings, item)
		}
		findings[index].Commands = append(findings[index].Commands, f.command)
		findings[index].Presets = append(findings[index].Presets, f.preset)
	}
	for i := range findings {
		slices.Sort(findings[i].Commands)
		slices.Sort(findings[i].Presets)
		findings[i].Commands = slices.Compact(findings[i].Commands)
		findings[i].Presets = slices.Compact(findings[i].Presets)
	}
	slices.SortFunc(findings, func(a, b Finding) int { return cmp.Or(cmp.Compare(a.Code, b.Code), cmp.Compare(a.Path, b.Path)) })
	return findings
}
