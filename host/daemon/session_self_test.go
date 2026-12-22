package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

type selfCredentials struct {
	row store.SessionRow
	id  string
}

func (s selfCredentials) ResolveSession(_ context.Context, id string) (store.SessionRow, bool, error) {
	return s.row, id == s.id, nil
}

func TestSessionSelf(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	seed := newReportSeed(t)
	d := seed.d
	token := strings.Repeat("a", 64)
	sum := sha256.Sum256([]byte(token))
	id := hex.EncodeToString(sum[:])
	now := time.Now().Unix()
	row := store.SessionRow{EpisodeID: "mine", ExpiresAt: now + 3600,
		GrantsJSON: `[{"effect":"Workspace.Read","scope":"*","budget":10}]`}
	d.resolver = authority.New(selfCredentials{row: row, id: id})
	d.workspace = &workspaceTools{root: "/work"}
	entry := seed.call("mcp", "mine", "read", "ailang-read", nil, map[string]any{"ok": true})
	_, _, err := d.store.AppendNextEffectIntent(boundedTestContext(t), "mine", store.EffectIntent{
		EpisodeID: "mine", Effect: "Workspace.Read", Scope: "*", Cost: 3,
		RequestRef: hashref.SumSHA256([]byte("self-test")), LogicalTime: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:47330/v1/session/self", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	d.Handler().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("self status %d", w.Code)
	}
	var got SessionSelf
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Episode != "mine" || got.Worktree != "/work/mine" || got.SecondsLeft < 3598 || got.SecondsLeft > 3600 ||
		got.Entries == nil || got.Entries.First != entry || got.Grants[0].Budget != 10 ||
		got.Grants[0].Used != 3 || got.Grants[0].Left != 7 || got.Surface != got.Addr+"/surface" {
		t.Fatal("old self fields differ")
	}
	if strings.Contains(w.Body.String(), token) || strings.Contains(w.Body.String(), id) {
		t.Fatal("credential leaked")
	}
	if got.Addr != "http://127.0.0.1:47330" || got.Surface != "http://127.0.0.1:47330/surface" || got.Review != "http://localhost:47330/surface#review/mine" || !got.ReviewLocal {
		t.Fatal("mine address or review differs")
	}
	fresh := row
	fresh.EpisodeID = "zero"
	d.resolver = authority.New(selfCredentials{row: fresh, id: id})
	for _, public := range []bool{true, false} {
		d.cfg.SurfaceOrigins = nil
		req.Host = "example.com"
		if public {
			d.cfg.SurfaceOrigins = []string{"https://one.ts.net:8453"}
		}
		w = httptest.NewRecorder()
		d.Handler().ServeHTTP(w, req)
		var fields map[string]any
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &fields) != nil || strings.Contains(w.Body.String(), token) || strings.Contains(w.Body.String(), id) {
			t.Fatal("zero self status, JSON or credential")
		}
		if _, ok := fields["entries"]; ok {
			t.Fatal("zero has entries")
		}
		if _, ok := fields["review_local"]; ok {
			t.Fatal("zero has local flag")
		}
		if public {
			if fields["review"] != "https://one.ts.net:8453/surface#review/zero" {
				t.Fatal("zero public review differs")
			}
		} else if _, ok := fields["review"]; ok {
			t.Fatal("portless review present")
		}
	}
	for _, tc := range []struct {
		name, header     string
		expired, revoked bool
	}{
		{"absent", "", false, false},
		{"malformed", "Bearer oops", false, false},
		{"expired", "Bearer " + token, true, false},
		{"revoked", "Bearer " + token, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := row
			key := id
			if tc.expired {
				r.ExpiresAt = now - 1
			}
			if tc.revoked {
				key = ""
			}
			d.resolver = authority.New(selfCredentials{row: r, id: key})
			req := httptest.NewRequest("GET", "/v1/session/self", nil)
			req.Header.Set("Authorization", tc.header)
			w := httptest.NewRecorder()
			d.Handler().ServeHTTP(w, req)
			if w.Code != 401 || strings.Contains(w.Body.String(), token) || strings.Contains(w.Body.String(), id) || strings.Contains(w.Body.String(), `"review`) {
				t.Fatalf("denied self status or leaked fields: %d", w.Code)
			}
		})
	}
}

func TestEpisodeReviewURL(t *testing.T) {
	public := "https://one.ts.net:8453"
	for _, tc := range []struct {
		name    string
		origins []string
		host    string
		port    int
		want    string
		local   bool
	}{
		{"ordered", []string{"https://localhost:9000", public, "https://two.ts.net"}, "bad.example:9999", 7644, public, false},
		{"public alone", []string{public}, "example.com", -1, public, false},
		{"localhost only", []string{"https://localhost:9000"}, "bad.example:9999", 7644, "http://localhost:7644", true},
		{"listener", nil, "bad.example:9999", 7644, "http://localhost:7644", true},
		{"host only", nil, "[::1]:7123", -1, "http://localhost:7123", true},
		{"invalid listener", nil, "[::1]:7123", 0, "http://localhost:7123", true},
		{"no port", nil, "example.com", -1, "", false},
		{"nonnumeric", nil, "example.com:no", -1, "", false},
		{"negative", nil, "example.com:-1", -1, "", false},
		{"zero", nil, "example.com:0", -1, "", false},
		{"overflow", nil, "example.com:65536", -1, "", false},
		{"min", nil, "example.com:1", -1, "http://localhost:1", true},
		{"max", nil, "example.com:65535", -1, "http://localhost:65535", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Host = tc.host
			r.Header.Set("Forwarded", "host=evil.example")
			r.Header.Set("X-Forwarded-Host", "evil.example")
			if tc.port >= 0 {
				r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{Port: tc.port}))
			}
			want := tc.want
			if want != "" {
				want += "/surface#review/ep-1"
			}
			if got, local := episodeReviewURL(tc.origins, r, "ep-1"); got != want || local != tc.local {
				t.Fatalf("got %q, %t; want %q, %t", got, local, want, tc.local)
			}
		})
	}
	b, err := os.ReadFile("../surfacepage/testdata/review-hash-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ Episode, Fragment string }
	if err := json.Unmarshal(b, &rows); err != nil || len(rows) != 2 {
		t.Fatal("expected two review vectors", err)
	}
	for _, row := range rows {
		if got, local := episodeReviewURL([]string{public}, httptest.NewRequest("GET", "/", nil), row.Episode); got != public+"/surface"+row.Fragment || local {
			t.Fatalf("escaped row %q: %q, %t", row.Episode, got, local)
		}
	}
}

func TestEpisodeReviewURLMatchesApprovalLocalPort(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	a := newApprovalRig(t)
	r := httptest.NewRequest("GET", "http://bad.example:9999/", nil)
	r.Header.Set("Forwarded", "host=evil.example")
	r.Header.Set("X-Forwarded-Host", "evil.example")
	if origins := a.d.approvalOrigins(t.Context(), r); len(origins) != 0 {
		t.Fatal("approval took Host port")
	}
	r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{Port: 7644}))
	origins := a.d.approvalOrigins(t.Context(), r)
	if len(origins) == 0 || origins[0] != "http://localhost:7644" {
		t.Fatal("approval local origin differs", origins)
	}
	if got, local := episodeReviewURL(nil, r, "ep-1"); got != origins[0]+"/surface#review/ep-1" || !local {
		t.Fatal("review and approval port differ")
	}
}
