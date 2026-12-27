package connector

import (
	"os"
	"testing"
)

func TestStdioCommandAvailableSkipsEnvAssignments(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const missing = "ailang-world-no-such-executable"
	for _, tc := range []struct {
		name    string
		command []string
		want    bool
	}{
		{"plain program", []string{exe}, true},
		{"env program", []string{"/usr/bin/env", "sh"}, true},
		{"env assignment then program", []string{"/usr/bin/env", "A=1", exe}, true},
		{"env two assignments then program", []string{"/usr/bin/env", "A=1", "B=", "sh"}, true},
		{"env missing program", []string{"/usr/bin/env", missing}, false},
		{"env assignment then missing program", []string{"/usr/bin/env", "A=1", missing}, false},
		{"env assignments only", []string{"/usr/bin/env", "A=1"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isStdioCommandAvailable(tc.command); got != tc.want {
				t.Fatalf("isStdioCommandAvailable(%q) = %v, want %v", tc.command, got, tc.want)
			}
		})
	}
}
