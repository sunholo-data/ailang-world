package daemon

import (
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

// If the AILANG status rule cannot run, an episode is still listed, as "unknown".
// An empty list would tell the Assistant that nothing is running.
func TestEpisodesStayListedWhenTheirStatusCannotBeDecided(t *testing.T) {
	a := newApprovalRig(t)
	seedFinishedEpisodeSession(t, a, strings.Repeat("a", 64), "ep-one", apT0-60, apT0+int64(time.Hour/time.Second))
	t.Setenv("HOME", t.TempDir())
	ailworker.SetDefaultBin("/nonexistent/ailang")
	t.Cleanup(func() { ailworker.SetDefaultBin("") })

	eps, running, _, err := a.d.collectAssistantEpisodesStrict(boundedTestContext(t))
	if err == nil || len(eps) != 1 || eps[0].ID != "ep-one" || eps[0].Status != "unknown" || len(running) != 0 {
		t.Fatalf("got %+v, running %v, err %v; want ep-one as unknown and an error", eps, running, err)
	}
}
