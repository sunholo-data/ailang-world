package daemon

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestEpisodeContextLawDrift(t *testing.T) {
	const number = `(-?[0-9]+)`
	const key = `("([^"\\]|\\.)*")`
	for _, fixture := range []struct {
		module, function, row string
		count                 int
		check                 func([]string) bool
	}{
		{"episode_status", "budgetLeft", `\(\(` + number + `, ` + number + `\), ` + number + `\)`, 4, func(a []string) bool {
			return episodeBudgetLeft(driftNumber(t, a[1]), driftNumber(t, a[2])) == driftNumber(t, a[3])
		}},
		{"episode_status", "secondsLeft", `\(\(` + number + `, ` + number + `\), ` + number + `\)`, 3, func(a []string) bool {
			return episodeSecondsLeft(driftNumber(t, a[1]), driftNumber(t, a[2])) == driftNumber(t, a[3])
		}},
		{"episode_status", "grantLive", `\(\(` + number + `, ` + number + `\), (true|false)\)`, 4, func(a []string) bool {
			return episodeGrantLive(driftNumber(t, a[1]), driftNumber(t, a[2])) == (a[3] == "true")
		}},
		{"episode_status", "argKeyAllowed", `\(` + key + `, (true|false)\)`, 2, func(a []string) bool {
			return episodeStatusArgumentOK(driftString(t, a[1])) == (a[3] == "true")
		}},
		{"workspace_diff", "argKeyAllowed", `\(` + key + `, (true|false)\)`, 4, func(a []string) bool {
			return workspaceDiffArgumentOK(driftString(t, a[1])) == (a[3] == "true")
		}},
		{"status", "argKeyAllowed", `\(` + key + `, (true|false)\)`, 5, func(a []string) bool {
			return broker.WorldStatusArgumentOK(driftString(t, a[1])) == (a[3] == "true")
		}},
		{"status", "recentLimitOk", `\(` + number + `, (true|false)\)`, 5, func(a []string) bool {
			return broker.WorldStatusRecentLimitOK(int(driftNumber(t, a[1]))) == (a[2] == "true")
		}},
		{"status", "declaredOutputsCountOk", `\(` + number + `, (true|false)\)`, 5, func(a []string) bool {
			return broker.WorldStatusDeclaredOutputsCountOK(int(driftNumber(t, a[1]))) == (a[2] == "true")
		}},
	} {
		src, err := os.ReadFile("../../packages/se-tools/se_tools/" + fixture.module + ".ail")
		if err != nil {
			t.Fatal(err)
		}
		law := regexp.MustCompile(`(?m)^export func ` + fixture.function + `\([^\n]*\n(?:requires[^\n]*\n)?ensures[^\n]*\ntests \[([^\]]+)\]`)
		testBlock := law.FindStringSubmatch(string(src))
		if len(testBlock) != 2 {
			t.Fatalf("drift parser cannot find the contract and inline suite for %s/%s", fixture.module, fixture.function)
		}
		rows := regexp.MustCompile(fixture.row).FindAllStringSubmatch(testBlock[1], -1)
		if len(rows) != fixture.count {
			t.Fatalf("drift parser found %d rows for %s/%s, want %d", len(rows), fixture.module, fixture.function, fixture.count)
		}
		for _, row := range rows {
			if !fixture.check(row) {
				t.Errorf("%s/%s Go twin disagrees with AILANG row %s", fixture.module, fixture.function, row[0])
			}
		}
	}
}

func driftNumber(t *testing.T, value string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
func driftString(t *testing.T, value string) string {
	t.Helper()
	s, err := strconv.Unquote(value)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
