package daemon

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

func TestEpisodeFinishTerminalApprovalReuse(t *testing.T) {
	d := newHandlerDaemon(t)
	pinFinishClock(d, finishClockAt)
	scopeText := finishScopeAt(finishClockAt + 900)
	scope, err := broker.ParseFinishApprovalScope(scopeText)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	worldBytes := func(t *testing.T) string {
		t.Helper()
		raw, err := os.ReadFile(d.cfg.DBPath)
		if err != nil {
			t.Fatal(err)
		}
		return hashref.SumSHA256(raw).String()
	}
	post := func(in FinishRequest) (int, string) {
		t.Helper()
		proof := finishProofFile(t, d, in.Phase, finishClockAt+100, 0o600)
		w := finishRoute(t, d, in, proof, "")
		return w.Code, w.Body.String()
	}
	code, body := post(FinishRequest{Phase: "approve", Scope: scopeText})
	var approval FinishApproval
	if code != http.StatusOK || json.Unmarshal([]byte(body), &approval) != nil {
		t.Fatalf("approve: %d %s", code, body)
	}
	record := EpisodeFinish{Episode: "ep1", Branch: scope.Head, Commit: scope.SHA, Remote: scope.Remote,
		Approval: approval.Approval, Outcome: "done", PR: FinishPR{URL: "https://github.com/o/r/pull/1", Number: 1}}
	in := FinishRequest{Phase: "record", Record: &record}
	used := "world/episode-finish-used/" + strings.TrimPrefix(approval.Approval, "sha256:")
	heads := func(t *testing.T) [2]hashref.HashRef {
		t.Helper()
		var result [2]hashref.HashRef
		for i, name := range []string{finishHead("ep1"), used} {
			ref, _, err := d.store.GetRegistryHead(ctx, name)
			if err != nil {
				t.Fatal(err)
			}
			result[i] = ref
		}
		return result
	}
	for _, field := range []string{"action", "evidence"} {
		t.Run("unexpected-"+field, func(t *testing.T) {
			attempt := in
			if field == "action" {
				attempt.Action = "unrelated-action"
			} else {
				attempt.Evidence = "unrelated-evidence"
			}
			proof := finishProofFile(t, d, in.Phase, finishClockAt+100, 0o600)
			path := filepath.Join(filepath.Dir(d.credentialsPath), "operator-proofs", "ep1.json")
			before := worldBytes(t)
			w := finishRoute(t, d, attempt, proof, "")
			if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "unexpected dispatch evidence") ||
				heads(t) != [2]hashref.HashRef{} || worldBytes(t) != before {
				t.Fatalf("terminal %s evidence was not refused before writing: %d %s", field, w.Code, w.Body)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("refusal consumed the terminal proof: %v", err)
			}
		})
	}
	t.Run("done-without-pr-number", func(t *testing.T) {
		bad := record
		bad.PR.Number = 0
		attempt := in
		attempt.Record = &bad
		before, credentials := worldBytes(t), finishTerminalCredentials(t, d)
		code, body := post(attempt)
		if code != http.StatusForbidden || !strings.Contains(body, "done requires an open PR") ||
			heads(t) != [2]hashref.HashRef{} || worldBytes(t) != before || finishTerminalCredentials(t, d) != credentials {
			t.Fatalf("terminal done without a PR number changed state or was accepted: %d %s", code, body)
		}
	})
	if code, body := post(in); code != http.StatusOK {
		t.Fatalf("record done: %d %s", code, body)
	}
	done := heads(t)
	if done[0].IsZero() || done[0] != done[1] {
		t.Fatalf("done did not consume the approval: %v", done)
	}
	for _, outcome := range []string{"pr-failed", "ambiguous"} {
		t.Run(outcome, func(t *testing.T) {
			record.Outcome = outcome
			before := worldBytes(t)
			code, body := post(in)
			if code != http.StatusConflict || !strings.Contains(body, "done is single use") || heads(t) != done || worldBytes(t) != before {
				t.Fatalf("consumed approval changed a terminal record: %d %s", code, body)
			}
		})
	}
}

func finishTerminalCredentials(t *testing.T, d *Daemon) [3]hashref.HashRef {
	t.Helper()
	var result [3]hashref.HashRef
	for i, suffix := range []string{"", "-wal", "-journal"} {
		raw, err := os.ReadFile(d.credentialsPath + suffix)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err == nil {
			result[i] = hashref.SumSHA256(raw)
		}
	}
	return result
}
