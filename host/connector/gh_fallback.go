package connector

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

// GHRunner abstracts running `gh` so tests can exercise the gh-read fallback
// without touching GitHub or the network.
type GHRunner func(ctx context.Context, args []string) (string, error)

// ghFallbackPaths are standard Homebrew/local install paths checked when
// launchd's minimal PATH (/usr/bin:/bin:/usr/sbin:/sbin) omits `gh`.
var ghFallbackPaths = []string{
	"/opt/homebrew/bin/gh",
	"/usr/local/bin/gh",
}

func resolveGHBinary(lookPath func(string) (string, error), stat func(string) (os.FileInfo, error)) (string, error) {
	if ghPath, err := lookPath("gh"); err == nil {
		return ghPath, nil
	} else {
		for _, candidate := range ghFallbackPaths {
			info, statErr := stat(candidate)
			if statErr == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
				return candidate, nil
			}
		}
		return "", fmt.Errorf("gh binary not found on PATH: %w", err)
	}
}

func defaultGHRunner(ctx context.Context, args []string) (string, error) {
	ghPath, err := resolveGHBinary(exec.LookPath, os.Stat)
	if err != nil {
		return "", err
	}
	out, err := toolprobe.OutputEnv(ctx, ghPath, "", buildConnectorEnv(nil), args...)
	if err != nil {
		return "", fmt.Errorf("gh %s: %w", strings.Join(args[:min(2, len(args))], " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// callGHRead implements the built-in D-CONN-2 = A read-only GitHub fallback
// backed by host `gh` auth. Every call requires pinned owner & repo.
func callGHRead(ctx context.Context, cfg *Config, runner GHRunner, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	if runner == nil {
		runner = defaultGHRunner
	}
	owner := strings.TrimSpace(fmt.Sprint(args["owner"]))
	repo := strings.TrimSpace(fmt.Sprint(args["repo"]))
	if owner == "" || owner == "<nil>" || repo == "" || repo == "<nil>" {
		return "", fmt.Errorf("connector %s/%s: owner and repo are required", cfg.Name, toolName)
	}
	fullRepo := owner + "/" + repo

	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var ghArgs []string
	switch toolName {
	case "list_issues":
		limit := intArg(args, "limit", 100, 1, 200)
		state := enumArg(args, "state", "open", "open", "closed", "all")
		labels, err := labelListArg(args)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		ghArgs = []string{"issue", "list", "-R", fullRepo, "--state", state, "--limit", strconv.Itoa(limit)}
		for _, lbl := range labels {
			ghArgs = append(ghArgs, "--label", lbl)
		}
		ghArgs = append(ghArgs, "--json", "number,title,state,labels,url,updatedAt")
	case "get_issue":
		num, err := requiredPositiveInt(args, "number")
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		ghArgs = []string{"issue", "view", strconv.Itoa(num), "-R", fullRepo, "--json", "number,title,state,body,labels,comments,url,updatedAt"}
	case "list_pull_requests":
		limit := intArg(args, "limit", 100, 1, 200)
		state := enumArg(args, "state", "open", "open", "closed", "merged", "all")
		ghArgs = []string{"pr", "list", "-R", fullRepo, "--state", state, "--limit", strconv.Itoa(limit), "--json", "number,title,state,headRefName,baseRefName,url,updatedAt"}
	case "get_pull_request":
		num, err := requiredPositiveInt(args, "number")
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		ghArgs = []string{"pr", "view", strconv.Itoa(num), "-R", fullRepo, "--json", "number,title,state,body,headRefName,baseRefName,statusCheckRollup,url,updatedAt"}
	default:
		return "", fmt.Errorf("connector %s: unsupported gh-read tool %q", cfg.Name, toolName)
	}

	out, err := runner(callCtx, ghArgs)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	return Redact(out, secrets), nil
}

func intArg(args map[string]any, key string, def, minVal, maxVal int) int {
	raw, ok := args[key]
	if !ok || raw == nil {
		return def
	}
	var v int
	switch n := raw.(type) {
	case int:
		v = n
	case int64:
		v = int(n)
	case float64:
		v = int(n)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(n))
		if err != nil {
			return def
		}
		v = parsed
	default:
		return def
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func requiredPositiveInt(args map[string]any, key string) (int, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return 0, fmt.Errorf("missing required integer argument %q", key)
	}
	v := intArg(args, key, 0, 0, 1_000_000_000)
	if v <= 0 {
		return 0, fmt.Errorf("argument %q must be a positive integer", key)
	}
	return v, nil
}

func enumArg(args map[string]any, key, def string, allowed ...string) string {
	raw, ok := args[key]
	if !ok || raw == nil {
		return def
	}
	s := strings.TrimSpace(strings.ToLower(fmt.Sprint(raw)))
	for _, a := range allowed {
		if s == a {
			return s
		}
	}
	return def
}

// labelListArg extracts optional label filters from "label" (string or []any/[]string)
// or "labels" (string or []any/[]string). Rejects leading '-' flag-like tokens or
// control characters so callers cannot smuggle extra gh flags.
func labelListArg(args map[string]any) ([]string, error) {
	var rawItems []string
	collect := func(v any) error {
		if v == nil {
			return nil
		}
		switch x := v.(type) {
		case string:
			for _, part := range strings.Split(x, ",") {
				p := strings.TrimSpace(part)
				if p != "" {
					rawItems = append(rawItems, p)
				}
			}
		case []string:
			for _, s := range x {
				p := strings.TrimSpace(s)
				if p != "" {
					rawItems = append(rawItems, p)
				}
			}
		case []any:
			for _, item := range x {
				p := strings.TrimSpace(fmt.Sprint(item))
				if p != "" && p != "<nil>" {
					rawItems = append(rawItems, p)
				}
			}
		default:
			return fmt.Errorf("label filter must be a string or list of strings")
		}
		return nil
	}
	if err := collect(args["label"]); err != nil {
		return nil, err
	}
	if err := collect(args["labels"]); err != nil {
		return nil, err
	}
	if len(rawItems) > 8 {
		return nil, fmt.Errorf("at most 8 label filters allowed")
	}
	out := make([]string, 0, len(rawItems))
	seen := make(map[string]bool, len(rawItems))
	for _, lbl := range rawItems {
		if len(lbl) > 64 {
			return nil, fmt.Errorf("label %q exceeds 64 characters", lbl)
		}
		if strings.HasPrefix(lbl, "-") {
			return nil, fmt.Errorf("invalid label %q: must not start with '-'", lbl)
		}
		for _, r := range lbl {
			if r < 0x20 || r == 0x7f {
				return nil, fmt.Errorf("invalid label %q: control character not allowed", lbl)
			}
		}
		if !seen[lbl] {
			seen[lbl] = true
			out = append(out, lbl)
		}
	}
	return out, nil
}
