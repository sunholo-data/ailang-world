package daemon

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

const (
	// maxFollowRepos matches the surface.ValidateFollow partition cap so
	// auto-discovered preset repos never cause the publisher to reject snapshots.
	maxFollowRepos = surface.MaxFollowRepos

	defaultPresetFollowBranch = "main"
	defaultPresetFollowLimit  = 200
)

type presetFollowCandidate struct {
	baseSlug string
	repo     string
	branch   string
	charter  string
}

// discoverPresetFollowRepos scans presetsDir for *.json launch presets and
// returns fail-soft surfacefollow.Repo entries for any valid repo directories
// not already covered by existing. Output is sorted deterministically by ID.
func discoverPresetFollowRepos(presetsDir, home, cacheDir string, existing []surfacefollow.Repo) []surfacefollow.Repo {
	dir := expandFollowHome(presetsDir, home)
	if dir == "" {
		return nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	seenPaths := make(map[string]bool, len(existing))
	seenIDs := make(map[string]bool, len(existing))
	for _, r := range existing {
		seenIDs[r.ID] = true
		if c := canonicalExistingRepoPath(r.Repo, home); c != "" {
			seenPaths[c] = true
		}
		if r.Repo != "" {
			seenPaths[r.Repo] = true
		}
	}

	var candidates []presetFollowCandidate
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var doc struct {
			Name string `json:"name"`
			Repo string `json:"repo"`
			Base string `json:"base"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			continue
		}
		canonical, ok := resolvePresetRepoDir(doc.Repo, home)
		if !ok || seenPaths[canonical] {
			continue
		}
		if cacheDir != "" && broker.CheckPolicyOutsideRoot(cacheDir, canonical) != nil {
			continue
		}
		seenPaths[canonical] = true

		branch := strings.TrimSpace(doc.Base)
		if branch == "" || !validFollowBranch(branch) {
			branch = defaultPresetFollowBranch
		}
		charter := ""
		if fi, err := os.Stat(filepath.Join(canonical, "README.md")); err == nil && !fi.IsDir() {
			charter = "README.md"
		}
		baseSlug := slugifyFollowRepoID(filepath.Base(canonical))
		if baseSlug == "" {
			baseSlug = slugifyFollowRepoID(doc.Name)
		}
		if baseSlug == "" {
			baseSlug = slugifyFollowRepoID(strings.TrimSuffix(e.Name(), ".json"))
		}
		if baseSlug == "" {
			baseSlug = "repo"
		}
		candidates = append(candidates, presetFollowCandidate{
			baseSlug: baseSlug,
			repo:     canonical,
			branch:   branch,
			charter:  charter,
		})
	}
	if len(candidates) == 0 {
		return nil
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].baseSlug != candidates[j].baseSlug {
			return candidates[i].baseSlug < candidates[j].baseSlug
		}
		return candidates[i].repo < candidates[j].repo
	})

	out := make([]surfacefollow.Repo, 0, len(candidates))
	for _, c := range candidates {
		id := uniqueFollowRepoID(c.baseSlug, seenIDs)
		out = append(out, surfacefollow.Repo{
			ID:      id,
			Repo:    c.repo,
			Branch:  c.branch,
			Charter: c.charter,
			Limit:   defaultPresetFollowLimit,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func expandFollowHome(p, home string) string {
	p = strings.TrimSpace(p)
	if strings.HasPrefix(p, "~/") && home != "" {
		return filepath.Join(home, p[2:])
	}
	return p
}

func canonicalExistingRepoPath(p, home string) string {
	p = expandFollowHome(p, home)
	if p == "" {
		return ""
	}
	p = filepath.Clean(p)
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return resolved
	}
	return p
}

func resolvePresetRepoDir(raw, home string) (string, bool) {
	p := expandFollowHome(raw, home)
	if p == "" {
		return "", false
	}
	p = filepath.Clean(p)
	if !filepath.IsAbs(p) {
		return "", false
	}
	canonical, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(canonical)
	if err != nil || !info.IsDir() {
		return "", false
	}
	return canonical, true
}

// slugifyFollowRepoID converts a directory or preset name into a valid
// surface.QualifyID repo slug (^[a-z][a-z0-9-]{0,31}$).
func slugifyFollowRepoID(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	prevDash := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return ""
	}
	if s[0] >= '0' && s[0] <= '9' {
		s = "r-" + s
	}
	if len(s) > 32 {
		s = strings.TrimRight(s[:32], "-")
	}
	if _, err := surface.QualifyID(s, "episode", "check"); err != nil {
		return ""
	}
	return s
}

func uniqueFollowRepoID(base string, used map[string]bool) string {
	if !used[base] {
		used[base] = true
		return base
	}
	for n := 2; ; n++ {
		suffix := fmt.Sprintf("-%d", n)
		prefix := base
		if maxPrefix := 32 - len(suffix); len(prefix) > maxPrefix {
			prefix = strings.TrimRight(prefix[:maxPrefix], "-")
		}
		if prefix == "" {
			prefix = "r"
		}
		cand := prefix + suffix
		if !used[cand] {
			used[cand] = true
			return cand
		}
	}
}

func validFollowBranch(s string) bool {
	if s == "" || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "/") ||
		strings.Contains(s, "..") || strings.Contains(s, "@{") || s == "@" ||
		strings.ContainsAny(s, "~^:?*[\\") || strings.HasSuffix(s, "/") {
		return false
	}
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	for _, part := range strings.Split(s, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") || strings.HasSuffix(part, ".") {
			return false
		}
	}
	return true
}
