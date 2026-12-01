package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

func (p finishRechecks) recordObserved(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard, scopeExpiresAt int64,
	turn func() error, refs, pushes func() string, log func(string) string, snapshot func() [7]string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	saved := f.now
	f.now = max(card.ExpiresAt, scopeExpiresAt) + 1
	defer func() { f.now = saved; *p.recordGate = nil }()
	cas := operatorPreparationCAS(row)
	j, err := f.db.ReadOperatorFinishJournal(ctx, cas)
	if err != nil || j.PRVersion != 3 || j.PRStartedAt >= min(card.ExpiresAt, scopeExpiresAt) {
		t.Fatalf("pre-expiry outbound reservation: %+v %v", j, err)
	}
	noPost := func(t *testing.T, want error) {
		t.Helper()
		before, posts := snapshot(), *p.recordPosts
		if err := turn(); !errors.Is(err, want) || snapshot() != before || *p.recordPosts != posts {
			t.Fatalf("record refusal changed evidence or posted: %v, want %v", err, want)
		}
	}
	t.Run("never-dispatched-after-expiry", func(t *testing.T) {
		p.exec(t, "UPDATE operator_action_steps SET version=2 WHERE kind='pull-request'")
		defer p.exec(t, "UPDATE operator_action_steps SET version=3 WHERE kind='pull-request'")
		noPost(t, store.ErrOperatorMissing)
	})
	t.Run("dispatch-started-after-expiry", func(t *testing.T) {
		p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request'", card.ExpiresAt+1)
		defer p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request'", j.PRStartedAt)
		noPost(t, store.ErrOperatorConflict)
	})
	var input daemon.FinishRequest
	*p.recordGate = func(r *http.Request) (bool, bool) {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		return false, false
	}
	if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
		t.Fatalf("the proof must be durable before POST: %v", err)
	}

	t.Run("cleanup-before-record", func(t *testing.T) {
		dbBefore := finishRecordFixtureFiles(t, f.c.World, f.creds)
		before, posts, reads := snapshot(), *p.recordPosts, log("reads")
		err := f.env.cleanupFinish(ctx, f.c, f.h, f.src)
		if !errors.Is(err, store.ErrOperatorMissing) || finishRecordFixtureFiles(t, f.c.World, f.creds) != dbBefore ||
			snapshot() != before || *p.recordPosts != posts || log("reads") != reads {
			t.Fatalf("cleanup preceded the observed record: %v", err)
		}
	})
	for _, tc := range []struct {
		name, reason string
		edit         func(*http.Request, *daemon.FinishRequest)
	}{
		{"session-refused", "session credentials are refused", func(r *http.Request, _ *daemon.FinishRequest) {
			r.Header.Set("Authorization", "Bearer synthetic-fixture")
		}},
		{"missing-proof", "proof is invalid", func(r *http.Request, _ *daemon.FinishRequest) {
			r.Header.Del("X-World-Operator-Proof")
		}},
		{"foreign-proof-binding", "proof phase or expiry is invalid", func(_ *http.Request, in *daemon.FinishRequest) { in.Evidence = "other-receipt" }},
		{"foreign-action", "dispatch receipt does not prove", func(_ *http.Request, in *daemon.FinishRequest) { in.Action = "oa-" + strings.Repeat("0", 32) }},
		{"foreign-pr", "dispatch receipt does not prove", func(_ *http.Request, in *daemon.FinishRequest) { in.Record.PR.Number++ }},
		{"foreign-scope", "dispatch receipt does not prove", func(_ *http.Request, in *daemon.FinishRequest) { in.Record.Scope += "#wrong" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*p.recordGate = func(r *http.Request) (bool, bool) {
				var in daemon.FinishRequest
				if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
					t.Fatal(err)
				}
				tc.edit(r, &in)
				raw, err := json.Marshal(in)
				if err != nil {
					t.Fatal(err)
				}
				r.Body = io.NopCloser(bytes.NewReader(raw))
				return true, false
			}
			before, posts := snapshot(), *p.recordPosts
			if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 403") || !strings.Contains(err.Error(), tc.reason) ||
				snapshot() != before || *p.recordPosts != posts+1 {
				t.Fatalf("forged record changed evidence or was accepted: %v", err)
			}
		})
	}
	p.recordGuards(t, row, card, j, scopeExpiresAt, input, snapshot, log)
	finishFixtureRow(t, "lost-reply-once", func(t *testing.T) {
		*p.recordGate = func(*http.Request) (bool, bool) { return true, true }
		priorPosts := *p.recordPosts
		remote, writes, push := refs(), log("writes"), pushes()
		if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
			t.Fatalf("record POST did not commit before the lost reply: %v", err)
		}
		t.Run("stale-receipt-writer", func(t *testing.T) {
			p.staleRecordRunner(t, func() error {
				return f.env.recordFinish(ctx, f.c, f.h, f.src)
			}, snapshot, log)
		})
		recorded := serviceFileHash(f.c.World)
		if err := turn(); err != nil || *p.recordPosts != priorPosts+1 || recorded != serviceFileHash(f.c.World) ||
			refs() != remote || log("writes") != writes || pushes() != push {
			t.Fatalf("read-back repeated the record or remote write: %v", err)
		}
		got, err := f.db.ReadOperatorFinishJournal(ctx, cas)
		if err != nil || got.RecordRef == "" || got.PR != j.PR || got.Pushed != j.Pushed {
			t.Fatalf("record receipt was not observed: %+v %v", got, err)
		}
		before, posts := snapshot(), *p.recordPosts
		if err := f.env.recordFinish(ctx, f.c, f.h, f.src); !errors.Is(err, store.ErrOperatorMissing) ||
			snapshot() != before || *p.recordPosts != posts {
			t.Fatalf("record replay changed evidence or posted: %v", err)
		}
	})
}
