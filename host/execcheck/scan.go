package execcheck

import (
	"cmp"
	"context"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/broker"
)

type Report struct {
	Findings  []Finding
	Unchecked map[string]string
}

func budgetSpent(profiles map[string]*broker.ExecProfile) Report {
	r := Report{Unchecked: map[string]string{}}
	for project := range profiles {
		r.Unchecked[project] = "budget spent"
	}
	return r
}

func Scan(ctx context.Context, profiles map[string]*broker.ExecProfile, in Inputs) Report {
	r := Report{Unchecked: map[string]string{}}
	projects := slices.Sorted(maps.Keys(profiles))
	for _, project := range projects {
		r.Unchecked[project] = "no preset"
	}
	mark := func(project, reason string) {
		if r.Unchecked[project] == "" || r.Unchecked[project] == "no preset" {
			r.Unchecked[project] = reason
		}
	}
	unavailable := func() {
		for _, project := range projects {
			mark(project, "presets unavailable")
		}
	}
	matched := map[string][]Preset{}
	if ctx.Err() != nil {
		return budgetSpent(profiles)
	}
	entries, err := os.ReadDir(in.PresetsDir)
	if err != nil {
		unavailable()
	}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return budgetSpent(profiles)
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if info, err := os.Lstat(filepath.Join(in.PresetsDir, entry.Name())); err != nil {
			unavailable()
			continue
		} else if !info.Mode().IsRegular() {
			continue
		}
		file, err := os.Open(filepath.Join(in.PresetsDir, entry.Name()))
		if err != nil {
			unavailable()
			continue
		}
		const maxPresetBytes = 1 << 20
		data, err := io.ReadAll(io.LimitReader(file, maxPresetBytes+1))
		_ = file.Close()
		if err != nil || len(data) > maxPresetBytes {
			unavailable()
			continue
		}
		p, err := ParsePreset(data)
		if p.Profile == "" && err != nil {
			unavailable()
		}
		if _, ok := profiles[p.Profile]; !ok {
			continue
		}
		if p.Repo == "~" || strings.HasPrefix(p.Repo, "~/") {
			if in.Home == "" {
				mark(p.Profile, "invalid preset")
				continue
			}
			p.Repo = filepath.Join(in.Home, strings.TrimPrefix(strings.TrimPrefix(p.Repo, "~"), "/"))
		}
		repo, pathErr := filepath.Abs(p.Repo)
		if err != nil || pathErr != nil || p.Name != strings.TrimSuffix(entry.Name(), ".json") {
			mark(p.Profile, "invalid preset")
			continue
		}
		p.Repo = repo
		matched[p.Profile] = append(matched[p.Profile], p)
		if r.Unchecked[p.Profile] == "no preset" {
			delete(r.Unchecked, p.Profile)
		}
	}
	batches := map[[2]string][]*fact{}
	rows := map[string][]*fact{}
	for _, project := range projects {
		profile := profiles[project]
		if len(matched[project]) == 0 {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(profile.Commands)) {
			if ctx.Err() != nil {
				return budgetSpent(profiles)
			}
			cmd := profile.Commands[name]
			tokens, complete := words(profile.Root, cmd.Argv)
			if !complete {
				mark(project, "script not judged")
			}
			for _, preset := range matched[project] {
				for _, token := range tokens {
					if ctx.Err() != nil {
						return budgetSpent(profiles)
					}
					f := fact{path: token.path, linked: token.linked, known: token.linked}
					if filepath.IsAbs(token.path) {
						f = absoluteFact(token.path, profile.ReadRoots, in)
					} else if !token.linked {
						key := [2]string{preset.Repo, preset.Base}
						batches[key] = append(batches[key], &f)
					}
					f.command, f.preset = name, preset.Name
					rows[project] = append(rows[project], &f)
				}
			}
		}
	}
	for _, key := range slices.SortedFunc(maps.Keys(batches), func(a, b [2]string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) }) {
		if err := fillTree(ctx, key[0], key[1], batches[key]); err != nil {
			return budgetSpent(profiles)
		}
	}
	for _, project := range projects {
		if len(matched[project]) == 0 {
			continue
		}
		var values []fact
		for _, row := range rows[project] {
			if ctx.Err() != nil {
				return budgetSpent(profiles)
			}
			if !row.known {
				reason := "base or checkout not judged"
				if row.absolute {
					reason = "absolute path not judged"
				}
				mark(project, reason)
			}
			values = append(values, *row)
		}
		r.Findings = append(r.Findings, Check(profiles[project], matched[project], values)...)
	}
	if ctx.Err() != nil {
		return budgetSpent(profiles)
	}
	return r
}
