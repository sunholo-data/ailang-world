package connector

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// AllowDomainPatterns returns the exact allowed_domains entries one approval
// adds for domain. The rule is `allowDomainPatterns` in readiness.ail; Go only
// supplies the public suffix, which comes from a data table, and validates the
// result with the same check that loads the config.
func AllowDomainPatterns(domain string, includeSubdomains bool) ([]string, error) {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if err := validateAllowedDomainPattern(domain); err != nil {
		return nil, err
	}
	host := strings.TrimPrefix(domain, "*.")
	_, ipErr := netip.ParseAddr(host)
	suffix, _ := publicsuffix.PublicSuffix(host)
	var res struct {
		Error    string   `json:"error"`
		Patterns []string `json:"patterns"`
	}
	if err := callPolicyJSON(getReadinessWorker(), "allowDomainPatterns", map[string]any{
		"domain": domain, "includeSubdomains": includeSubdomains, "publicSuffix": suffix, "isIp": ipErr == nil,
	}, &res); err != nil {
		return nil, err
	}
	if res.Error != "" {
		return nil, errors.New(res.Error)
	}
	if len(res.Patterns) == 0 {
		return nil, errors.New("no domain to allow")
	}
	for _, p := range res.Patterns {
		if err := validateAllowedDomainPattern(p); err != nil {
			return nil, err
		}
	}
	return res.Patterns, nil
}

var browserPageURLRe = regexp.MustCompile(`(?m)^[ \t]*-?[ \t]*Page URL:[ \t]*(\S+)`)

// validateBrowserPage checks where the browser ended up. The URL argument is
// checked before the call, but a page can redirect or navigate itself, so a
// result that reports a page outside allowed_domains is withheld. Every reported
// "Page URL" must be allowed: page text can imitate the line, and that may only
// ever block more.
func validateBrowserPage(cfg *Config, toolName, resp string) error {
	if cfg.Name != "browser" && !(strings.HasPrefix(toolName, "browser_") && len(cfg.AllowedDomains) > 0) {
		return nil
	}
	texts := []string{resp}
	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if json.Unmarshal([]byte(resp), &result) == nil {
		for _, c := range result.Content {
			texts = append(texts, c.Text)
		}
	}
	for _, text := range texts {
		for _, m := range browserPageURLRe.FindAllStringSubmatch(text, -1) {
			if m[1] == "about:blank" {
				continue
			}
			if err := ValidateBrowserURL(m[1], cfg.AllowedDomains); err != nil {
				return fmt.Errorf("connector %s/%s: result withheld, the page moved to a URL that is not allowed: %w", cfg.Name, toolName, err)
			}
		}
	}
	return nil
}
