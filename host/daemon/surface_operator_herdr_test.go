package daemon

import (
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestOperatorHerdrSurface(t *testing.T) {
	f := newOperatorHTTP(t, time.Minute)
	entry, err := f.h.StartReview("sol")
	if err != nil {
		t.Fatal(err)
	}
	set := func(h store.OperatorHerdrReview) {
		f.h.Catalogue = opJSON(map[string]any{"sol": entry, store.OperatorHerdrCatalogueKey: h})
		f.publish()
	}
	raw, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	_, tail, ok := strings.Cut(string(raw), "<!-- operator-herdr-browser-fixture -->\n```text\n")
	line, _, closed := strings.Cut(tail, "\n```")
	if !ok || !closed || line == "" || strings.Contains(line, "\n") {
		t.Fatal("herdr walkthrough command missing or malformed")
	}
	b := opRequest(1)
	b.Argv = approval.OperatorArgv("start", "ep-1", approval.OperatorOptions{Preset: "sol"})
	bar := func() verbAnswer {
		t.Helper()
		w := f.do("GET", "/surface/verb.json?q="+url.QueryEscape(line), nil, nil)
		var a verbAnswer
		if err := json.Unmarshal(w.Body.Bytes(), &a); w.Code != 200 || err != nil {
			t.Fatalf("bar: %d %q %v", w.Code, w.Body, err)
		}
		return a
	}
	for _, row := range []struct{ name, block string }{
		{"executable", "executable"}, {"socket", "socket"}, {"version", "version"},
		{"workspace or pane metadata", "workspace or pane metadata"}, {"confinement", "confinement"},
		{"absent-key", "executable"},
	} {
		t.Run(row.name, func(t *testing.T) {
			if row.name == "absent-key" {
				f.h.Catalogue = opJSON(map[string]any{"sol": entry})
				f.publish()
			} else {
				set(store.OperatorHerdrReview{Block: row.block})
			}
			before := f.evidence()
			a := bar()
			want := "herdr blocked: " + row.block + "; use a terminal or add --headless"
			if a.Outcome != "terminal" || a.Reason != want || a.CLI == "" || f.evidence() != before {
				t.Fatalf("preflight refusal: %+v", a)
			}
			resp := f.do("POST", operatorPath, opJSON(b), nil)
			f.refuse(before, resp, 503, "RunnerUnavailable")
			if !strings.Contains(resp.Body.String(), want) {
				t.Fatalf("POST lost blocker: %s", resp.Body)
			}
		})
	}
	const destination = "w472e4/w1/w1:p1/term_661a55834f43d1"
	binding := hashref.SumSHA256([]byte("fixture reviewed configuration")).String()
	set(store.OperatorHerdrReview{Destination: destination, Binding: binding})
	a := bar()
	if a.Outcome != "review" || !strings.Contains(a.Text, "Confined herdr "+destination) {
		t.Fatalf("review omitted the exact destination: %+v", a)
	}
	b.CatalogueGeneration = a.CatalogueGeneration
	key := approvaltest.NewSigner(45)
	f.enrolSSH("fixture-ssh", key)
	s := f.request(b)
	row := f.row(s.ID)
	var signed approval.OperatorAction
	if signed, err = approval.DecodeOperatorAction(row.Action); err != nil || signed.Options.Headless ||
		!strings.Contains(signed.Review, destination) || !strings.Contains(string(row.Action), binding) {
		t.Fatalf("signed destination or mode: %+v %v", signed, err)
	}
	msg := opMessage(t, [32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
	post := f.do("POST", s.Href+"/confirm", sshBody(hex.EncodeToString(row.Digest), key.Sign(approval.OperatorActionNamespace, msg)), nil)
	card := f.do("GET", s.Href, nil, nil)
	if post.Code != 200 || f.row(s.ID).State != "confirmed" || !strings.Contains(card.Body.String(), "herdr pane "+destination) {
		t.Fatalf("interactive confirmation or card: %d %q", post.Code, card.Body)
	}
}
