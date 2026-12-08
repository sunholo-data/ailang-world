package daemon

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

type narrowTestEnv struct {
	t           *testing.T
	d           *Daemon
	handler     http.Handler
	episode     string
	parentToken string
	parentID    string
	parentExp   int64
}

func newNarrowTestEnv(t *testing.T, episode string, grants []approval.FactGrant) *narrowTestEnv {
	t.Helper()
	seed := newReportSeed(t)
	d := seed.d
	credPath := filepath.Join(t.TempDir(), store.CredentialsFileName)
	d.credentialsPath = credPath
	d.resolver = authority.New(authority.ReadOnlyAt(credPath))

	now := time.Now().Unix()
	parentExp := now + 3600
	for i := range grants {
		if grants[i].ExpiresAt == 0 {
			grants[i].ExpiresAt = parentExp
		}
	}
	grantsJSON, err := json.Marshal(grants)
	if err != nil {
		t.Fatal(err)
	}
	parentToken := strings.Repeat("a", 64)
	sum := sha256.Sum256([]byte(parentToken))
	parentID := hex.EncodeToString(sum[:])

	c, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.MintSession(boundedTestContext(t), store.SessionRow{
		CredentialID:  parentID,
		EpisodeID:     episode,
		GrantsJSON:    string(grantsJSON),
		ExpiresAt:     parentExp,
		CreatedAt:     now - 10,
		Project:       "ple",
		ProfileDigest: "sha256:profile123",
	}); err != nil {
		_ = c.Close()
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	return &narrowTestEnv{
		t:           t,
		d:           d,
		handler:     d.Handler(),
		episode:     episode,
		parentToken: parentToken,
		parentID:    parentID,
		parentExp:   parentExp,
	}
}

func (e *narrowTestEnv) post(path, token string, body any) *httptest.ResponseRecorder {
	e.t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		e.t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:7644"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, req)
	return w
}

func (e *narrowTestEnv) getSelf(token string) SessionSelf {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/v1/session/self", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		e.t.Fatalf("GET /v1/session/self = %d: %s", w.Code, w.Body.String())
	}
	var out SessionSelf
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func (e *narrowTestEnv) recordSpend(effect, scope string, cost int64) {
	e.t.Helper()
	_, _, err := e.d.store.AppendNextEffectIntent(boundedTestContext(e.t), e.episode, store.EffectIntent{
		EpisodeID:   e.episode,
		Effect:      effect,
		Scope:       scope,
		Cost:        cost,
		RequestRef:  hashref.SumSHA256([]byte(fmt.Sprintf("%s:%s:%d", effect, scope, cost))),
		LogicalTime: time.Now().Unix(),
	})
	if err != nil {
		e.t.Fatal(err)
	}
}

func TestSessionNarrowLifecycleAndJournal(t *testing.T) {
	env := newNarrowTestEnv(t, "ep-ple-m3", []approval.FactGrant{
		{Effect: "Workspace.Write", Scope: "worktree", Budget: 100},
		{Effect: "Workspace.Delete", Scope: "worktree", Budget: 20},
		{Effect: "Workspace.Read", Scope: "worktree", Budget: 200},
	})

	// Unauthenticated request refused with 401.
	w := env.post("/v1/session/narrow", "", SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:work/packages/p1", Budget: 10}},
	})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated narrow = %d, want 401", w.Code)
	}

	// Narrow child 1 for package:work/packages/p1.
	w = env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{
			{Effect: "Workspace.Write", Scope: "package:work/packages/p1", Budget: 20},
			{Effect: "Workspace.Read", Scope: "worktree", Budget: 50},
		},
		TTLSeconds: 600,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("narrow child 1 = %d: %s", w.Code, w.Body.String())
	}
	var resp SessionNarrowResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Token) != 64 {
		t.Fatalf("token len = %d, want 64 hex chars", len(resp.Token))
	}
	wantSum := sha256.Sum256([]byte(resp.Token))
	if resp.ChildCredentialID != hex.EncodeToString(wantSum[:]) {
		t.Fatalf("child_credential_id mismatch")
	}
	if resp.PackageDir != "work/packages/p1" || resp.ParentCredentialID != env.parentID || resp.EventRef == "" {
		t.Fatalf("unexpected narrow response: %+v", resp)
	}

	// Verify SQLite stores ONLY the hash, never the raw token.
	ro, err := store.OpenCredentialsReadOnly(env.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	childRow, ok, err := ro.ResolveSession(boundedTestContext(t), resp.ChildCredentialID)
	_ = ro.Close()
	if err != nil || !ok {
		t.Fatalf("resolve child row: ok=%t err=%v", ok, err)
	}
	if strings.Contains(childRow.GrantsJSON, resp.Token) || childRow.CredentialID == resp.Token {
		t.Fatal("raw child token leaked into SQLite")
	}
	if childRow.Project != "ple" || childRow.ProfileDigest != "sha256:profile123" {
		t.Fatalf("child profile binding not preserved: %+v", childRow)
	}

	// Verify child exhausting its carved budget (20) does NOT affect parent's reserve (80).
	env.recordSpend("Workspace.Write", "package:work/packages/p1", 20)
	self := env.getSelf(env.parentToken)
	if self.Grants[0].Effect != "Workspace.Write" || self.Grants[0].Left != 80 {
		t.Fatalf("parent write grant after child exhaustion = %+v, want Left=80", self.Grants[0])
	}

	// Narrow child 2 for disjoint package:work/packages/p2 with 30 writes.
	w2 := env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{
			{Effect: "Workspace.Write", Scope: "package:work/packages/p2", Budget: 30},
		},
	})
	if w2.Code != http.StatusOK {
		t.Fatalf("narrow child 2 = %d: %s", w2.Code, w2.Body.String())
	}
	var resp2 SessionNarrowResponse
	if err := json.Unmarshal(w2.Body.Bytes(), &resp2); err != nil {
		t.Fatal(err)
	}
	// Parent write left is now 50.
	self = env.getSelf(env.parentToken)
	if self.Grants[0].Left != 50 {
		t.Fatalf("parent write left after child 2 = %d, want 50", self.Grants[0].Left)
	}

	// Child 2 spends 12 of its 30 writes, then parent revokes child 2 with reclaim=true (default).
	env.recordSpend("Workspace.Write", "package:work/packages/p2", 12)
	wRev := env.post("/v1/session/revoke-child", env.parentToken, SessionRevokeChildRequest{
		ChildCredentialID: resp2.ChildCredentialID,
	})
	if wRev.Code != http.StatusOK {
		t.Fatalf("revoke-child = %d: %s", wRev.Code, wRev.Body.String())
	}
	var revResp SessionRevokeChildResponse
	if err := json.Unmarshal(wRev.Body.Bytes(), &revResp); err != nil {
		t.Fatal(err)
	}
	if len(revResp.Reclaimed) != 1 || revResp.Reclaimed[0].Reclaimed != 18 || revResp.EventRef == "" {
		t.Fatalf("revoke-child response = %+v, want reclaimed=18", revResp)
	}
	// Conservation: 20 (child1 spent) + 12 (child2 spent) + 68 (parent left) == 100!
	self = env.getSelf(env.parentToken)
	if self.Grants[0].Left != 68 {
		t.Fatalf("parent write left after reclaim = %d, want 68", self.Grants[0].Left)
	}

	// Double-revoke must return 409 Conflict and not double-reclaim.
	wRev2 := env.post("/v1/session/revoke-child", env.parentToken, SessionRevokeChildRequest{
		ChildCredentialID: resp2.ChildCredentialID,
	})
	if wRev2.Code != http.StatusConflict {
		t.Fatalf("double revoke-child = %d, want 409", wRev2.Code)
	}
	self = env.getSelf(env.parentToken)
	if self.Grants[0].Left != 68 {
		t.Fatalf("parent write left changed after double-revoke = %d, want 68", self.Grants[0].Left)
	}

	// Verify authority events were recorded in the episode journal with cost 0.
	receipts, err := env.d.store.EpisodeEffectReceipts(boundedTestContext(t), env.episode, 50)
	if err != nil {
		t.Fatal(err)
	}
	var narrowEvents, revokeEvents int
	for _, r := range receipts {
		if r.EffectIntent == nil {
			continue
		}
		if r.EffectIntent.Effect == "Session.Narrow" {
			narrowEvents++
			if r.EffectIntent.Cost != 0 {
				t.Fatalf("Session.Narrow intent cost = %d, want 0", r.EffectIntent.Cost)
			}
			if r.EffectOutcome == nil || r.EffectOutcome.Status != "succeeded" {
				t.Fatalf("Session.Narrow missing succeeded outcome")
			}
		}
		if r.EffectIntent.Effect == "Session.RevokeChild" {
			revokeEvents++
			if r.EffectIntent.Cost != 0 {
				t.Fatalf("Session.RevokeChild intent cost = %d, want 0", r.EffectIntent.Cost)
			}
		}
	}
	if narrowEvents != 2 || revokeEvents != 1 {
		t.Fatalf("journal authority events = (narrow=%d, revoke=%d), want (2, 1)", narrowEvents, revokeEvents)
	}
}

func TestSessionNarrowRefusesAmplificationAndOverlap(t *testing.T) {
	env := newNarrowTestEnv(t, "ep-refuse", []approval.FactGrant{
		{Effect: "Workspace.Write", Scope: "worktree", Budget: 50},
		{Effect: "Workspace.Read", Scope: "worktree", Budget: 50},
	})

	// 1. Privilege amplification: keeping worktree write scope refused (403).
	w := env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "worktree", Budget: 10}},
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("worktree write narrow = %d, want 403: %s", w.Code, w.Body.String())
	}

	// 2. Privilege amplification: effect parent doesn't hold refused (403).
	w = env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Exec", Scope: "worktree", Budget: 1}},
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("unheld effect narrow = %d, want 403: %s", w.Code, w.Body.String())
	}

	// 3. Expiry exceeding parent expiry refused (400).
	w = env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants:    []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:a", Budget: 10}},
		ExpiresAt: env.parentExp + 100,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expiry > parent = %d, want 400: %s", w.Code, w.Body.String())
	}

	// 4. Reserve package:a, then refuse descendant package:a/b and exact duplicate package:a.
	w = env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:a", Budget: 10}},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("narrow package:a = %d: %s", w.Code, w.Body.String())
	}
	for _, overlap := range []string{"package:a", "package:a/b", "package:a/b/c"} {
		wo := env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
			Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: overlap, Budget: 5}},
		})
		if wo.Code != http.StatusConflict {
			t.Fatalf("overlap %q = %d, want 409: %s", overlap, wo.Code, wo.Body.String())
		}
	}

	// 5. Reserve package:x/y, then refuse ancestor package:x.
	w = env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:x/y", Budget: 10}},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("narrow package:x/y = %d: %s", w.Code, w.Body.String())
	}
	wo := env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
		Grants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:x", Budget: 5}},
	})
	if wo.Code != http.StatusConflict {
		t.Fatalf("ancestor overlap package:x = %d, want 409: %s", wo.Code, wo.Body.String())
	}
}

func TestSessionNarrowConcurrentBudgetAndOverlap(t *testing.T) {
	t.Run("concurrent budget conservation", func(t *testing.T) {
		env := newNarrowTestEnv(t, "ep-conc-budget", []approval.FactGrant{
			{Effect: "Workspace.Write", Scope: "worktree", Budget: 100},
		})
		const workers = 10
		const perWorker = 15 // 10 * 15 = 150 > 100 => strictly 6 succeed, 4 fail.

		var wg sync.WaitGroup
		codes := make([]int, workers)
		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				w := env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
					Grants: []approval.NarrowGrantSpec{
						{Effect: "Workspace.Write", Scope: fmt.Sprintf("package:work/packages/p%d", idx), Budget: perWorker},
					},
				})
				codes[idx] = w.Code
			}(i)
		}
		wg.Wait()

		var okCount, conflictCount int
		for _, c := range codes {
			switch c {
			case http.StatusOK:
				okCount++
			case http.StatusConflict:
				conflictCount++
			default:
				t.Errorf("unexpected HTTP status %d", c)
			}
		}
		if okCount != 6 || conflictCount != 4 {
			t.Fatalf("concurrent budget outcomes = (ok=%d, conflict=%d), want (6, 4); codes=%v", okCount, conflictCount, codes)
		}
		self := env.getSelf(env.parentToken)
		if self.Grants[0].Left != 10 {
			t.Fatalf("parent remaining after 6x15 carved = %d, want 10", self.Grants[0].Left)
		}
	})

	t.Run("concurrent overlapping package dir race", func(t *testing.T) {
		env := newNarrowTestEnv(t, "ep-conc-overlap", []approval.FactGrant{
			{Effect: "Workspace.Write", Scope: "worktree", Budget: 100},
		})
		scopes := []string{"package:race", "package:race/a", "package:race/b", "package:race", "package:race/a/deep"}
		var wg sync.WaitGroup
		codes := make([]int, len(scopes))
		for i, sc := range scopes {
			wg.Add(1)
			go func(idx int, scope string) {
				defer wg.Done()
				w := env.post("/v1/session/narrow", env.parentToken, SessionNarrowRequest{
					Grants: []approval.NarrowGrantSpec{
						{Effect: "Workspace.Write", Scope: scope, Budget: 10},
					},
				})
				codes[idx] = w.Code
			}(i, sc)
		}
		wg.Wait()

		var okCount int
		for _, c := range codes {
			if c == http.StatusOK {
				okCount++
			} else if c != http.StatusConflict {
				t.Errorf("unexpected HTTP status %d", c)
			}
		}
		// Either "package:race" won (1 winner), or disjoint "package:race/a" + "package:race/b" won (at most 2, never ancestor+descendant).
		if okCount < 1 || okCount > 2 {
			t.Fatalf("concurrent overlap winners = %d, codes=%v", okCount, codes)
		}
		// Verify active children in SQLite are strictly pairwise disjoint.
		ro, err := store.OpenCredentialsReadOnly(env.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		active, err := ro.ListActiveNarrowChildren(boundedTestContext(t), env.episode, time.Now().Unix())
		_ = ro.Close()
		if err != nil {
			t.Fatal(err)
		}
		for i := range active {
			for j := i + 1; j < len(active); j++ {
				if !approval.NarrowPackageDirsDisjoint(active[i].PackageDir, active[j].PackageDir) {
					t.Fatalf("active siblings overlap: %q vs %q", active[i].PackageDir, active[j].PackageDir)
				}
			}
		}
	})
}
