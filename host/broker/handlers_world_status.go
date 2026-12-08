package broker

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// WorldStatusMaxBytes is the hard JSON response cap (< 4 KiB) for world-status.
	WorldStatusMaxBytes = 4096

	WorldStatusDefaultRecentLimit = 10
	WorldStatusMinRecentLimit     = 1
	WorldStatusMaxRecentLimit     = 50
	WorldStatusMaxDeclaredOutputs = 32
)

var (
	ErrWorldStatusBadArgs = errors.New("EpisodeContextArgumentsRefused")
	ErrWorldStatusBadPath = errors.New("InvalidWorkspacePath")
)

// Go twins of the Z3-verified laws in packages/se-tools/se_tools/status.ail.
func WorldStatusArgumentOK(key string) bool {
	return key == "declared_outputs" || key == "recent_limit"
}

func WorldStatusRecentLimitOK(n int) bool {
	return n >= WorldStatusMinRecentLimit && n <= WorldStatusMaxRecentLimit
}

func WorldStatusDeclaredOutputsCountOK(n int) bool {
	return n >= 0 && n <= WorldStatusMaxDeclaredOutputs
}

func WorldStatusPathOK(p string) bool {
	return worktreeDiffPathOK(p)
}

// WorldStatusBudget reports one (effect, scope) grant's budget and spend.
type WorldStatusBudget struct {
	Effect string `json:"effect"`
	Scope  string `json:"scope"`
	Budget int64  `json:"budget"`
	Spent  int64  `json:"spent"`
	Left   int64  `json:"left"`
}

// WorldStatusFile describes one dirty (uncommitted or untracked) worktree path.
type WorldStatusFile struct {
	Path          string `json:"path"`
	Size          int64  `json:"size"`
	SHA256        string `json:"sha256,omitempty"`
	Kind          string `json:"kind,omitempty"`
	Hashed        *bool  `json:"hashed,omitempty"`
	PathTruncated bool   `json:"path_truncated,omitempty"`
}

// WorldStatusDeclaredOutput reports presence, size and sha256 for one declared output.
type WorldStatusDeclaredOutput struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	Size   int64  `json:"size,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Hashed *bool  `json:"hashed,omitempty"`
}

// WorldStatusAnomalies summarizes recent timeouts, non-zero exits, and policy refusals.
type WorldStatusAnomalies struct {
	Window         int `json:"window"`
	Scanned        int `json:"scanned"`
	Timeouts       int `json:"timeouts"`
	NonZeroExits   int `json:"non_zero_exits"`
	PolicyRefusals int `json:"policy_refusals"`
}

// WorldStatusResult is the compact (< 4 KiB) JSON snapshot returned by world-status.
type WorldStatusResult struct {
	OK               bool                        `json:"ok"`
	Episode          string                      `json:"episode"`
	Budgets          []WorldStatusBudget         `json:"budgets"`
	DirtyFiles       []WorldStatusFile           `json:"dirty_files"`
	DirtyTotal       int                         `json:"dirty_total"`
	DirtyTruncated   bool                        `json:"dirty_truncated"`
	DirtyBasis       string                      `json:"dirty_basis,omitempty"`
	DirtyError       string                      `json:"dirty_error,omitempty"`
	DeclaredOutputs  []WorldStatusDeclaredOutput `json:"declared_outputs"`
	OutputsTruncated bool                        `json:"outputs_truncated,omitempty"`
	RecentAnomalies  WorldStatusAnomalies        `json:"recent_anomalies"`
}

// WorldStatusRequest carries the daemon-supplied inputs for BuildWorldStatus.
type WorldStatusRequest struct {
	Episode         string
	Root            string
	Budgets         []WorldStatusBudget
	DeclaredOutputs []string
	RecentLimit     int
	Anomalies       WorldStatusAnomalies
}

// BuildWorldStatus assembles one compact (< 4 KiB) WorldStatusResult and its
// JSON encoding for the caller's episode and worktree.
func BuildWorldStatus(ctx context.Context, req WorldStatusRequest) (WorldStatusResult, []byte, error) {
	limit := req.RecentLimit
	if limit == 0 {
		limit = WorldStatusDefaultRecentLimit
	}
	if !WorldStatusRecentLimitOK(limit) {
		return WorldStatusResult{}, nil, ErrWorldStatusBadArgs
	}
	if !WorldStatusDeclaredOutputsCountOK(len(req.DeclaredOutputs)) {
		return WorldStatusResult{}, nil, ErrWorldStatusBadArgs
	}
	for _, p := range req.DeclaredOutputs {
		if !WorldStatusPathOK(p) {
			return WorldStatusResult{}, nil, ErrWorldStatusBadPath
		}
	}

	budgets := req.Budgets
	if budgets == nil {
		budgets = []WorldStatusBudget{}
	}
	anomalies := req.Anomalies
	if anomalies.Window == 0 {
		anomalies.Window = limit
	}

	res := WorldStatusResult{
		OK:              true,
		Episode:         req.Episode,
		Budgets:         budgets,
		DirtyFiles:      []WorldStatusFile{},
		DeclaredOutputs: []WorldStatusDeclaredOutput{},
		RecentAnomalies: anomalies,
	}

	if req.Root != "" {
		snap := snapshotWorktree(ctx, req.Root, nil)
		res.DirtyBasis = snap.basis
		switch {
		case snap.err != nil:
			res.DirtyError = boundedDeltaError("status", snap.err)
		case snap.basis == WorktreeBasisWalkCapped:
			res.DirtyTruncated = true
		default:
			paths := make([]string, 0, len(snap.entries))
			for p, st := range snap.entries {
				if st.exists {
					paths = append(paths, p)
				}
			}
			sort.Strings(paths)
			dirty := make([]WorldStatusFile, 0, len(paths))
			for _, p := range paths {
				st := snap.entries[p]
				f := WorldStatusFile{
					Size:   st.size,
					SHA256: st.sha,
					Kind:   st.kind,
				}
				f.Path, f.PathTruncated = boundPathJSON(p)
				if st.unhashed {
					no := false
					f.Hashed = &no
				}
				dirty = append(dirty, f)
			}
			res.DirtyTotal = len(dirty)
			res.DirtyFiles = dirty
		}

		if len(req.DeclaredOutputs) > 0 {
			res.DeclaredOutputs = resolveDeclaredOutputs(req.Root, req.DeclaredOutputs)
		}
	} else if len(req.DeclaredOutputs) > 0 {
		for _, p := range req.DeclaredOutputs {
			res.DeclaredOutputs = append(res.DeclaredOutputs, WorldStatusDeclaredOutput{
				Path:   filepath.ToSlash(filepath.Clean(p)),
				Exists: false,
			})
		}
	}

	raw, err := capWorldStatusJSON(&res)
	if err != nil {
		return WorldStatusResult{}, nil, err
	}
	return res, raw, nil
}

func resolveDeclaredOutputs(root string, requested []string) []WorldStatusDeclaredOutput {
	canon, err := filepath.EvalSymlinks(root)
	if err != nil {
		out := make([]WorldStatusDeclaredOutput, 0, len(requested))
		for _, p := range requested {
			out = append(out, WorldStatusDeclaredOutput{Path: filepath.ToSlash(filepath.Clean(p)), Exists: false})
		}
		return out
	}

	out := make([]WorldStatusDeclaredOutput, 0, len(requested))
	seen := make(map[string]bool, len(requested))
	addEntry := func(rel string, st pathState) {
		if seen[rel] {
			return
		}
		seen[rel] = true
		if !st.exists || st.kind == "outside" {
			out = append(out, WorldStatusDeclaredOutput{Path: rel, Exists: false})
			return
		}
		item := WorldStatusDeclaredOutput{
			Path:   rel,
			Exists: true,
			Size:   st.size,
			SHA256: st.sha,
			Kind:   st.kind,
		}
		if st.unhashed {
			no := false
			item.Hashed = &no
		}
		out = append(out, item)
	}

	for _, raw := range requested {
		clean := filepath.ToSlash(filepath.Clean(raw))
		if strings.ContainsAny(clean, "*?[") {
			pattern := filepath.Join(canon, filepath.FromSlash(clean))
			matches, globErr := filepath.Glob(pattern)
			matchedAny := false
			if globErr == nil && len(matches) > 0 {
				sort.Strings(matches)
				for _, m := range matches {
					if !within(m, canon) || m == canon {
						continue
					}
					rel, relErr := filepath.Rel(canon, m)
					if relErr != nil {
						continue
					}
					relSlash := filepath.ToSlash(rel)
					st := statePath(canon, relSlash)
					if st.exists && st.kind != "outside" {
						addEntry(relSlash, st)
						matchedAny = true
					}
				}
			}
			if !matchedAny {
				addEntry(clean, pathState{})
			}
			continue
		}
		addEntry(clean, statePath(canon, clean))
	}
	return out
}

// capWorldStatusJSON marshals res and guarantees len(raw) < WorldStatusMaxBytes
// by trimming DirtyFiles first, then DeclaredOutputs, then DirtyError/Budgets.
func capWorldStatusJSON(res *WorldStatusResult) ([]byte, error) {
	raw, err := json.Marshal(res)
	if err != nil {
		return nil, err
	}
	if len(raw) < WorldStatusMaxBytes {
		return raw, nil
	}

	// Trim DirtyFiles using binary search for maximum fitting prefix.
	if len(res.DirtyFiles) > 0 {
		all := res.DirtyFiles
		res.DirtyTruncated = true
		lo, hi := 0, len(all)
		var best []byte
		bestN := 0
		for lo <= hi {
			mid := (lo + hi) / 2
			res.DirtyFiles = all[:mid]
			b, mErr := json.Marshal(res)
			if mErr != nil {
				return nil, mErr
			}
			if len(b) < WorldStatusMaxBytes {
				best, bestN = b, mid
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		res.DirtyFiles = all[:bestN]
		if best != nil {
			return best, nil
		}
		raw, err = json.Marshal(res)
		if err != nil {
			return nil, err
		}
		if len(raw) < WorldStatusMaxBytes {
			return raw, nil
		}
	}

	// Trim DeclaredOutputs if still over cap.
	if len(res.DeclaredOutputs) > 0 {
		all := res.DeclaredOutputs
		res.OutputsTruncated = true
		lo, hi := 0, len(all)
		var best []byte
		bestN := 0
		for lo <= hi {
			mid := (lo + hi) / 2
			res.DeclaredOutputs = all[:mid]
			b, mErr := json.Marshal(res)
			if mErr != nil {
				return nil, mErr
			}
			if len(b) < WorldStatusMaxBytes {
				best, bestN = b, mid
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		res.DeclaredOutputs = all[:bestN]
		if best != nil {
			return best, nil
		}
		raw, err = json.Marshal(res)
		if err != nil {
			return nil, err
		}
		if len(raw) < WorldStatusMaxBytes {
			return raw, nil
		}
	}

	// Fallback: trim long DirtyError if present.
	if len(res.DirtyError) > 128 {
		res.DirtyError = res.DirtyError[:125] + "..."
		raw, err = json.Marshal(res)
		if err != nil {
			return nil, err
		}
		if len(raw) < WorldStatusMaxBytes {
			return raw, nil
		}
	}

	// Final fallback: trim Budgets from the end until under cap.
	for len(raw) >= WorldStatusMaxBytes && len(res.Budgets) > 0 {
		res.Budgets = res.Budgets[:len(res.Budgets)-1]
		raw, err = json.Marshal(res)
		if err != nil {
			return nil, err
		}
	}
	return raw, nil
}
