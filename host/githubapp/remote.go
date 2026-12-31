package githubapp

import (
	"net/url"
	"strings"
)

// ParseGitHubRemote extracts (owner, repo) from a github.com git remote URL.
// Supported forms:
//   - https://github.com/owner/repo[.git]
//   - git@github.com:owner/repo[.git]
//   - ssh://git@github.com/owner/repo[.git]
//
// Plain http://, non-github.com hosts, and unsafe path segments are rejected.
func ParseGitHubRemote(rawURL string) (owner, repo string, ok bool) {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return "", "", false
	}

	var pathPart string
	switch {
	case strings.HasPrefix(s, "https://"):
		u, err := url.Parse(s)
		if err != nil || !strings.EqualFold(u.Hostname(), "github.com") {
			return "", "", false
		}
		if u.Port() != "" && u.Port() != "443" {
			return "", "", false
		}
		pathPart = strings.TrimPrefix(u.Path, "/")

	case strings.HasPrefix(s, "ssh://"):
		u, err := url.Parse(s)
		if err != nil || !strings.EqualFold(u.Hostname(), "github.com") {
			return "", "", false
		}
		pathPart = strings.TrimPrefix(u.Path, "/")

	case strings.HasPrefix(s, "git@github.com:"):
		pathPart = strings.TrimPrefix(s, "git@github.com:")

	default:
		return "", "", false
	}

	pathPart = strings.Trim(pathPart, "/")
	parts := strings.Split(pathPart, "/")
	if len(parts) != 2 {
		return "", "", false
	}
	owner = parts[0]
	repo = strings.TrimSuffix(parts[1], ".git")
	if !isSafeGitHubSegment(owner) || !isSafeGitHubSegment(repo) {
		return "", "", false
	}
	return owner, repo, true
}

func isSafeGitHubSegment(s string) bool {
	if s == "" || len(s) > 100 || s == "." || s == ".." || strings.Contains(s, "..") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		isPunct := c == '-' || c == '_' || c == '.'
		if !isAlphaNum && !isPunct {
			return false
		}
		if i == 0 && !isAlphaNum {
			return false
		}
	}
	return true
}
