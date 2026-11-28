package broker

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 S1: the broker's copies of worlddapi.ail and storejournal.ail laws are bound
// to the sketches by replaying the sketches' own rows (coding-standards S3,
// D-WORLD-127). Each sketch's other laws are mirrored in host/daemon and host/store.

func sketchPath(name string) string {
	return filepath.Join("..", "..", "design_docs", "sketches", name)
}

func TestLoopbackLawSketchRows(t *testing.T) {
	laws := sketchtest.Pick(t, sketchtest.Load(t, sketchPath("worlddapi.ail"), "sketches/worlddapi"), "isLoopbackHost")
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"isLoopbackHost": func(tb testing.TB, a []any) any { return isLoopbackHost(sketchtest.Str(tb, a, 0)) },
	}, 7)
}

func TestStoreJournalBrokerLaws(t *testing.T) {
	laws := sketchtest.Pick(t, sketchtest.Load(t, sketchPath("storejournal.ail"), "sketches/storejournal"),
		"mayReportNotStarted", "retryAllowed", "effectDispatchLawful")
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"mayReportNotStarted": func(tb testing.TB, a []any) any { return mayReportNotStarted(sketchtest.Bool(tb, a, 0)) },
		"retryAllowed": func(tb testing.TB, a []any) any {
			return retryAllowed(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1))
		},
		"effectDispatchLawful": func(tb testing.TB, a []any) any {
			return effectDispatchLawful(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1))
		},
	}, 10)
}

// TestPublishOriginLoopbackSplit pins the two loopback rules validatePublishOrigin uses:
// the loopback-only test constructor admits only the sketch law's three hosts, and the
// production constructor refuses every loopback IP literal and localhost.
func TestPublishOriginLoopbackSplit(t *testing.T) {
	for _, c := range []struct {
		raw           string
		allowLoopback bool
		refusal       string // "" = accepted
	}{
		{"http://127.0.0.1:8080", true, ""},
		{"http://[::1]:8080", true, ""},
		{"http://localhost:8080", true, ""},
		{"http://127.example.com", true, "refuses non-loopback"}, // accepted by the old "127." prefix
		{"http://127.0.0.2:8080", true, "refuses non-loopback"},
		{"https://registry.example.com", false, ""},
		{"https://127.example.com", false, ""}, // a DNS name, not an address
		{"https://127.0.0.1", false, "refuses a loopback"},
		{"https://127.0.0.2", false, "refuses a loopback"},
		{"https://127.255.255.254", false, "refuses a loopback"},
		{"https://[::1]", false, "refuses a loopback"},
		{"https://[0:0:0:0:0:0:0:1]", false, "refuses a loopback"},
		{"https://[::ffff:127.0.0.1]", false, "refuses a loopback"},
		{"https://localhost", false, "refuses a loopback"},
	} {
		err := validatePublishOrigin("registry origin", c.raw, c.allowLoopback)
		switch {
		case c.refusal == "" && err != nil:
			t.Errorf("%s (allowLoopback=%v): refused: %v", c.raw, c.allowLoopback, err)
		case c.refusal != "" && (err == nil || !strings.Contains(err.Error(), c.refusal)):
			t.Errorf("%s (allowLoopback=%v): err = %v, want a refusal containing %q", c.raw, c.allowLoopback, err, c.refusal)
		}
	}
}
