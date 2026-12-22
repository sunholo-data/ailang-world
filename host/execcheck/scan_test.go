package execcheck

import (
	"context"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestScanUnknownBase(t *testing.T) {
	p := &broker.ExecProfile{Project: "proj", Root: ".", Commands: map[string]broker.ExecProfileCommand{"test": {ExecCommand: broker.ExecCommand{Argv: []string{"sh", "-c", "exec .venv/bin/python"}}}}}
	profiles := map[string]*broker.ExecProfile{"proj": p}
	for _, tc := range []struct{ name, reason string }{{"no-preset", "no preset"}, {"cancelled", "budget spent"}} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			in := Inputs{Home: home, PresetsDir: t.TempDir()}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.name == "cancelled" {
				cancel()
			}
			got := Scan(ctx, profiles, in)
			if len(got.Findings) != 0 || len(got.Unchecked) != 1 || got.Unchecked["proj"] != tc.reason {
				t.Errorf("got %+v, want unchecked %q", got, tc.reason)
			}
		})
	}
}
