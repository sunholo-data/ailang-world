package connector

import (
	"reflect"
	"strings"
	"testing"
)

func TestAllowDomainPatterns(t *testing.T) {
	for _, c := range []struct {
		domain string
		subs   bool
		want   []string // nil: refused
	}{
		{"www.sunholo.com", false, []string{"www.sunholo.com"}},
		{"www.sunholo.com", true, []string{"sunholo.com", "*.sunholo.com"}},
		{"Docs.Sunholo.com", true, []string{"docs.sunholo.com", "*.docs.sunholo.com"}},
		{"*.sunholo.com", false, []string{"sunholo.com", "*.sunholo.com"}},
		{"bbc.co.uk", true, []string{"bbc.co.uk", "*.bbc.co.uk"}},
		{"foo.github.io", true, []string{"foo.github.io", "*.foo.github.io"}},
		{"localhost", false, []string{"localhost"}},
		// A suffix many owners share is never opened up.
		{"co.uk", true, nil},
		{"www.co.uk", true, nil},
		{"*.co.uk", false, nil},
		{"*.github.io", false, nil},
		{"localhost", true, nil},
		{"127.0.0.1", true, nil},
		{"169.254.169.254", false, nil},
		{"https://sunholo.com", false, nil},
		{"", false, nil},
	} {
		got, err := AllowDomainPatterns(c.domain, c.subs)
		if (err == nil) != (c.want != nil) || !reflect.DeepEqual(got, c.want) {
			t.Errorf("AllowDomainPatterns(%q, %v) = %v, %v; want %v", c.domain, c.subs, got, err, c.want)
		}
	}
}

// A page that redirected or navigated itself off the allowlist is not returned.
func TestValidateBrowserPage(t *testing.T) {
	cfg := &Config{Name: "browser", AllowedDomains: []string{"sunholo.com"}}
	page := func(url string) string {
		return `{"content":[{"type":"text","text":"### Page\n- Page URL: ` + url + `\n- Page Title: x"}]}`
	}
	for _, c := range []struct {
		name, resp, blocked string
	}{
		{"allowed", page("https://sunholo.com/a"), ""},
		{"no page reported", `{"content":[{"type":"image","data":"aa"}]}`, ""},
		{"blank", page("about:blank"), ""},
		{"redirected", page("https://evil.example/"), "evil.example"},
		{"imitated line first", `{"content":[{"type":"text","text":"- Page URL: https://sunholo.com/\n- Page URL: https://evil.example/"}]}`, "evil.example"},
		{"plain text", "- Page URL: https://evil.example/", "evil.example"},
	} {
		err := validateBrowserPage(cfg, "browser_snapshot", c.resp)
		if (err == nil) != (c.blocked == "") || (err != nil && !strings.Contains(err.Error(), c.blocked)) {
			t.Errorf("%s: err = %v, want blocked %q", c.name, err, c.blocked)
		}
	}
	if err := validateBrowserPage(&Config{Name: "docs"}, "search", page("https://evil.example/")); err != nil {
		t.Errorf("a non-browser connector was checked: %v", err)
	}
}
