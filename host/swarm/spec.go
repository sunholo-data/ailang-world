// Package swarm implements Generalized Multi-Harness World Swarms: declarative
// swarm specs with strictly disjoint package write scopes, a World-brokered
// append-only JSONL message board, M3 session narrowing/revocation, and a
// concurrent multi-harness ACP worker runner.
package swarm

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// SchemaV1 is the canonical schema identifier for SwarmSpec.
const SchemaV1 = "world/swarm/v1"

// DefaultWorlddBin is the default binary invoked for World's stdio MCP bridge.
const DefaultWorlddBin = "ailang-worldd"

var workerNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,23}$`)

// SwarmSpec declaratively describes a multi-harness World swarm episode.
type SwarmSpec struct {
	Schema      string       `json:"schema"`
	EpisodeID   string       `json:"episode_id"`
	WorktreeDir string       `json:"worktree_dir"`
	WorldURL    string       `json:"world_url"`
	ParentToken string       `json:"parent_token,omitempty"`
	BoardPath   string       `json:"board_path"`
	SessionsDir string       `json:"sessions_dir,omitempty"`
	WorlddBin   string       `json:"worldd_bin,omitempty"`
	TTLSeconds  int64        `json:"ttl_seconds,omitempty"`
	Workers     []WorkerSpec `json:"workers"`
}

// WorkerSpec describes a single worker in a swarm, bound to a disjoint
// package:<dir> write scope and an ACP-compatible harness command.
type WorkerSpec struct {
	Name            string           `json:"name"`
	Agent           string           `json:"agent"`
	Command         []string         `json:"command,omitempty"`
	PackageDir      string           `json:"package_dir"`
	Task            string           `json:"task"`
	BudgetOverrides map[string]int64 `json:"budget_overrides,omitempty"`
}

// DefaultAgentCommand returns the default ACP stdio command for a known agent
// harness name.
func DefaultAgentCommand(agent string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(agent)) {
	case "agy":
		return []string{"agy", "acp"}, nil
	case "claude":
		return []string{"claude", "acp"}, nil
	case "codex":
		return []string{"codex", "acp"}, nil
	case "oma":
		return []string{"oma", "--acp", "--mcp-only"}, nil
	case "motoko":
		return nil, fmt.Errorf("swarm: agent %q does not yet support ACP; pass explicit worker command or use headless launch", agent)
	default:
		return nil, fmt.Errorf("swarm: unknown agent %q requires explicit command", agent)
	}
}

// ResolvedCommand returns the worker's explicit ACP command if set, or the
// default command for its Agent.
func (w WorkerSpec) ResolvedCommand() ([]string, error) {
	if len(w.Command) > 0 {
		if strings.TrimSpace(w.Command[0]) == "" {
			return nil, fmt.Errorf("swarm: worker %q has empty command executable", w.Name)
		}
		out := make([]string, len(w.Command))
		copy(out, w.Command)
		return out, nil
	}
	return DefaultAgentCommand(w.Agent)
}

// NormalizePackageDir validates and canonicalizes a relative package directory
// path (no leading slash, no backslashes, no "." or ".." segments).
func NormalizePackageDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("package_dir is required")
	}
	if strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\`) || filepath.IsAbs(trimmed) {
		return "", fmt.Errorf("package_dir %q must be a relative path", raw)
	}
	if strings.Contains(trimmed, `\`) {
		return "", fmt.Errorf("package_dir %q must use forward slashes", raw)
	}
	trimmed = strings.TrimRight(trimmed, "/")
	if trimmed == "" {
		return "", fmt.Errorf("package_dir %q must be a relative path", raw)
	}
	parts := strings.Split(trimmed, "/")
	for _, seg := range parts {
		if seg == "" || seg == "." || seg == ".." {
			return "", fmt.Errorf("package_dir %q contains invalid path segment %q", raw, seg)
		}
	}
	return strings.Join(parts, "/"), nil
}

// Validate performs pure validation of s before any network calls or worker
// launches: valid schema, required episode/world fields, valid unique worker
// names, valid relative package_dirs, and strictly disjoint package_dirs
// (neither equal nor prefix-overlapping).
func (s SwarmSpec) Validate() error {
	if s.Schema != "" && s.Schema != SchemaV1 {
		return fmt.Errorf("swarm: unsupported schema %q (want %q)", s.Schema, SchemaV1)
	}
	if strings.TrimSpace(s.EpisodeID) == "" {
		return errors.New("swarm: episode_id is required")
	}
	if strings.TrimSpace(s.WorktreeDir) == "" {
		return errors.New("swarm: worktree_dir is required")
	}
	if strings.TrimSpace(s.WorldURL) == "" {
		return errors.New("swarm: world_url is required")
	}
	if s.TTLSeconds < 0 {
		return errors.New("swarm: ttl_seconds must be non-negative")
	}
	if len(s.Workers) == 0 {
		return errors.New("swarm: at least one worker is required")
	}

	seenNames := make(map[string]struct{}, len(s.Workers))
	type pkgOwner struct {
		dir    string
		worker string
	}
	pkgs := make([]pkgOwner, 0, len(s.Workers))

	for i, w := range s.Workers {
		if !workerNameRe.MatchString(w.Name) {
			return fmt.Errorf("swarm: worker[%d] name %q must match %s", i, w.Name, workerNameRe.String())
		}
		if _, dup := seenNames[w.Name]; dup {
			return fmt.Errorf("swarm: duplicate worker name %q", w.Name)
		}
		seenNames[w.Name] = struct{}{}

		if strings.TrimSpace(w.Task) == "" {
			return fmt.Errorf("swarm: worker %q task is required", w.Name)
		}
		if _, err := w.ResolvedCommand(); err != nil {
			return fmt.Errorf("swarm: worker %q: %w", w.Name, err)
		}
		for eff, budget := range w.BudgetOverrides {
			if strings.TrimSpace(eff) == "" {
				return fmt.Errorf("swarm: worker %q has empty budget override effect", w.Name)
			}
			if budget <= 0 {
				return fmt.Errorf("swarm: worker %q budget override %q must be > 0", w.Name, eff)
			}
		}

		normDir, err := NormalizePackageDir(w.PackageDir)
		if err != nil {
			return fmt.Errorf("swarm: worker %q: %w", w.Name, err)
		}
		pkgs = append(pkgs, pkgOwner{dir: normDir, worker: w.Name})
	}

	// Sort package dirs lexicographically so any equal or ancestor/descendant
	// pair is guaranteed to be adjacent.
	sort.Slice(pkgs, func(i, j int) bool {
		if pkgs[i].dir == pkgs[j].dir {
			return pkgs[i].worker < pkgs[j].worker
		}
		return pkgs[i].dir < pkgs[j].dir
	})
	for i := 1; i < len(pkgs); i++ {
		prev := pkgs[i-1]
		curr := pkgs[i]
		if prev.dir == curr.dir || strings.HasPrefix(curr.dir, prev.dir+"/") {
			return fmt.Errorf("swarm: overlapping package_dir %q (%s) and %q (%s)", prev.dir, prev.worker, curr.dir, curr.worker)
		}
	}

	return nil
}

// sessionsDir returns the directory for per-worker transcripts.
func (s SwarmSpec) sessionsDir() string {
	if strings.TrimSpace(s.SessionsDir) != "" {
		return s.SessionsDir
	}
	if strings.TrimSpace(s.BoardPath) != "" {
		return filepath.Dir(s.BoardPath)
	}
	return ""
}

// worlddBin returns the binary path for World's mcp-stdio bridge.
func (s SwarmSpec) worlddBin() string {
	if strings.TrimSpace(s.WorlddBin) != "" {
		return s.WorlddBin
	}
	return DefaultWorlddBin
}
