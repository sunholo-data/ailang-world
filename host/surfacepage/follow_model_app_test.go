package surfacepage

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/surface"
)

func TestFollowModelCarriesAppRun(t *testing.T) {
	env := followEnv(t)
	env.Open.Episodes[0].AppName = "docparse-convert"
	env.Open.Episodes[0].AppVersion = 2

	if err := surface.ValidateFollowOpen(*env.Open, env.Repos); err != nil {
		t.Fatalf("ValidateFollowOpen rejected valid app run: %v", err)
	}
	m := BuildFollowModel(env, followSources(), Now{At: fixedNow})
	var appState, nonAppState *ModelState
	for li := range m.Lanes {
		for si := range m.Lanes[li].States {
			st := &m.Lanes[li].States[si]
			switch st.Episode {
			case "w189z":
				appState = st
			case "t1":
				nonAppState = st
			}
		}
	}
	if appState == nil || appState.Open == nil {
		t.Fatal("missing app episode state w189z")
	}
	if appState.Open.AppName != "docparse-convert" || appState.Open.AppVersion != 2 {
		t.Fatalf("got open app (%q, %d), want (docparse-convert, 2)", appState.Open.AppName, appState.Open.AppVersion)
	}
	raw, err := json.Marshal(appState.Open)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"appName":"docparse-convert"`) || !strings.Contains(string(raw), `"appVersion":2`) {
		t.Fatalf("open JSON missing appName/appVersion: %s", raw)
	}
	if nonAppState == nil || nonAppState.Open == nil {
		t.Fatal("missing non-app episode state t1")
	}
	rawNonApp, _ := json.Marshal(nonAppState.Open)
	if strings.Contains(string(rawNonApp), "appName") || strings.Contains(string(rawNonApp), "appVersion") {
		t.Fatalf("non-app episode should omit appName/appVersion: %s", rawNonApp)
	}
}
