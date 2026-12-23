package connector

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	ghTriageToolLabelIssue = "label_issue"
	maxTriageLabelsPerOp   = 4
)

var (
	// validTriageLabelRe enforces the fail-closed label allowlist for gh-triage:
	//   - priority:P0 .. priority:P3
	//   - triage:<slug> where <slug> matches ^[a-z0-9][a-z0-9-]{0,30}$
	validTriageLabelRe   = regexp.MustCompile(`\A(?:priority:P[0-3]|triage:[a-z0-9][a-z0-9-]{0,30})\z`)
	validGHRepoSegmentRe = regexp.MustCompile(`\A[A-Za-z0-9._-]+\z`)
)

func isValidTriageLabel(label string) bool {
	return validTriageLabelRe.MatchString(label)
}

func isValidGHRepo(repo string) bool {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || strings.Contains(name, "/") {
		return false
	}
	return isValidGHRepoSegment(owner) && isValidGHRepoSegment(name)
}

func isValidGHRepoSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, "-") || len(seg) > 100 {
		return false
	}
	return validGHRepoSegmentRe.MatchString(seg)
}

type ghTriageLabelResult struct {
	OK      bool     `json:"ok"`
	Repo    string   `json:"repo"`
	Number  int      `json:"number"`
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

// callGHTriage implements the built-in narrowly-scoped GitHub issue labeling
// connector backed by host `gh` auth (reusing defaultGHRunner / resolveGHBinary).
// It only ever executes `gh issue edit <number> --repo <owner/repo> --add-label ... --remove-label ...`
// with labels validated against validTriageLabelRe.
func callGHTriage(ctx context.Context, cfg *Config, runner GHRunner, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	if toolName != ghTriageToolLabelIssue {
		return "", fmt.Errorf("connector %s: unsupported gh-triage tool %q", cfg.Name, toolName)
	}

	for key := range args {
		switch key {
		case "number", "add_labels", "remove_labels", "repo", "owner":
		default:
			return "", fmt.Errorf("connector %s/%s: unsupported argument %q", cfg.Name, toolName, key)
		}
	}

	num, err := strictPositiveIntArg(args, "number")
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	addLabels, err := parseTriageLabelsArg(args, "add_labels")
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}
	removeLabels, err := parseTriageLabelsArg(args, "remove_labels")
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}
	if len(addLabels) == 0 && len(removeLabels) == 0 {
		return "", fmt.Errorf("connector %s/%s: at least one of add_labels or remove_labels must be non-empty", cfg.Name, toolName)
	}

	fullRepo, err := resolveGHTriageRepo(cfg, args)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	if runner == nil {
		runner = defaultGHRunner
	}

	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ghArgs := make([]string, 0, 5+2*(len(addLabels)+len(removeLabels)))
	ghArgs = append(ghArgs, "issue", "edit", strconv.Itoa(num), "--repo", fullRepo)
	for _, label := range addLabels {
		ghArgs = append(ghArgs, "--add-label", label)
	}
	for _, label := range removeLabels {
		ghArgs = append(ghArgs, "--remove-label", label)
	}

	if _, err := runner(callCtx, ghArgs); err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}

	res := ghTriageLabelResult{
		OK:      true,
		Repo:    fullRepo,
		Number:  num,
		Added:   addLabels,
		Removed: removeLabels,
	}
	out, err := json.Marshal(res)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: marshal result: %w", cfg.Name, toolName, err)
	}
	return Redact(string(out), secrets), nil
}

func resolveGHTriageRepo(cfg *Config, args map[string]any) (string, error) {
	ownerStr, err := optionalStringArg(args, "owner")
	if err != nil {
		return "", err
	}
	repoStr, err := optionalStringArg(args, "repo")
	if err != nil {
		return "", err
	}

	var fullRepo string
	switch {
	case ownerStr != "" && repoStr != "":
		if strings.Contains(repoStr, "/") {
			return "", fmt.Errorf("repo %q must not contain '/' when owner is also set", repoStr)
		}
		fullRepo = ownerStr + "/" + repoStr
	case ownerStr != "":
		return "", fmt.Errorf("repo is required when owner is set")
	case repoStr != "":
		fullRepo = repoStr
	case cfg.Repo != "":
		fullRepo = cfg.Repo
	default:
		return "", fmt.Errorf("repo is required")
	}

	if !isValidGHRepo(fullRepo) {
		return "", fmt.Errorf("invalid repo %q (want owner/name)", fullRepo)
	}

	if len(cfg.AllowedRepos) > 0 {
		if !slices.Contains(cfg.AllowedRepos, fullRepo) {
			return "", fmt.Errorf("repo %q is not in allowed_repos", fullRepo)
		}
	} else if cfg.Repo != "" && fullRepo != cfg.Repo {
		return "", fmt.Errorf("repo %q does not match pinned repo %q", fullRepo, cfg.Repo)
	}

	return fullRepo, nil
}

func optionalStringArg(args map[string]any, key string) (string, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return "", nil
	}
	s, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("argument %q must be a string", key)
	}
	return strings.TrimSpace(s), nil
}

func strictPositiveIntArg(args map[string]any, key string) (int, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return 0, fmt.Errorf("missing required integer argument %q", key)
	}
	var v int64
	switch n := raw.(type) {
	case int:
		v = int64(n)
	case int64:
		v = n
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, fmt.Errorf("argument %q must be a positive integer", key)
		}
		v = int64(n)
	case json.Number:
		parsed, err := n.Int64()
		if err != nil {
			return 0, fmt.Errorf("argument %q must be a positive integer", key)
		}
		v = parsed
	default:
		return 0, fmt.Errorf("argument %q must be a positive integer", key)
	}
	if v <= 0 || v > 1_000_000_000 {
		return 0, fmt.Errorf("argument %q must be a positive integer", key)
	}
	return int(v), nil
}

func parseTriageLabelsArg(args map[string]any, key string) ([]string, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return []string{}, nil
	}
	var labels []string
	switch v := raw.(type) {
	case []string:
		labels = make([]string, len(v))
		copy(labels, v)
	case []any:
		labels = make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("argument %q elements must be strings", key)
			}
			labels = append(labels, s)
		}
	default:
		return nil, fmt.Errorf("argument %q must be an array of strings", key)
	}
	if len(labels) > maxTriageLabelsPerOp {
		return nil, fmt.Errorf("argument %q exceeds max %d labels (got %d)", key, maxTriageLabelsPerOp, len(labels))
	}
	for _, label := range labels {
		if !isValidTriageLabel(label) {
			return nil, fmt.Errorf("label %q is not permitted by gh-triage allowlist (want priority:P0..P3 or triage:<slug>)", label)
		}
	}
	return labels, nil
}
