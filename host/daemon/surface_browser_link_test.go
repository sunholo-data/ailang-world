package daemon

import "testing"

// World.app opens these links in the system browser for a Passkey step. The page
// refuses any other unknown query, so each must be accepted, and nothing near it.
func TestSurfaceAcceptsOnlyTheBrowserLinks(t *testing.T) {
	a := newApprovalRig(t)
	plain := a.serve("GET", "/surface", apLoopback, nil).Code
	for query, accepted := range map[string]bool{
		"upgrade=1":                               true,
		"allow_domain=sunholo.com":                true,
		"allow_domain=sunholo.com&subdomains=1":   true,
		"upgrade=2":                               false,
		"upgrade=1&x=1":                           false,
		"allow_domain=":                           false,
		"allow_domain=a.com&allow_domain=b.com":   false,
		"allow_domain=a.com&subdomains=yes":       false,
		"allow_domain=a.com&x=1":                  false,
		"subdomains=1":                            false,
		"allow_domain=a.com&subdomains=1&brane=x": false,
	} {
		want := 400
		if accepted {
			want = plain
		}
		if got := a.serve("GET", "/surface?"+query, apLoopback, nil).Code; got != want {
			t.Errorf("/surface?%s = %d, want %d", query, got, want)
		}
	}
}
