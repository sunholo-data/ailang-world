package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sunholo-data/ailang-world/host/daemon"
)

func TestOperatorFinishCardState(t *testing.T) {
	f := newCleanupFenceFixture(t)
	// An owned, non-awaiting action with historical push evidence must
	// show the local commit without advertising an admitted push.
	f.exec(t, "UPDATE operator_actions SET state='uncertain' WHERE id=?", f.row.ID)
	const origin = "http://localhost:7644"
	d, err := daemon.New(f.ctx, daemon.Config{DBPath: f.c.World, CredentialsPath: f.c.Credentials,
		BindHost: daemon.DefaultBindHost, ApprovalClock: f.src.clock, SurfaceOrigins: []string{origin}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	srv := httptest.NewServer(d.Handler())
	t.Cleanup(srv.Close)
	before := f.snapshot(t)
	req, err := http.NewRequestWithContext(f.ctx, "GET", srv.URL+"/surface/operator-actions/"+f.row.ID+"/status.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "localhost:7644"
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var status struct{ State, Reason, LocalCommit, ConfirmHref, PRHref string }
	want := "Local commit " + f.sha + " retained; PR confirmation has not been issued"
	if err := json.NewDecoder(res.Body).Decode(&status); err != nil || res.StatusCode != 200 ||
		status.State != "uncertain" || status.Reason != want || status.LocalCommit != f.sha ||
		status.ConfirmHref != "" || status.PRHref != "" || f.snapshot(t) != before {
		t.Fatalf("non-awaiting card projected push or changed evidence: status=%+v HTTP=%d err=%v", status, res.StatusCode, err)
	}
}
