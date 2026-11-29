package main

// Row 243 V4 S10d (design §5.6, S10c plan §8 item 1): the action card links to its own linked V3
// card only while that card is fresh, issued and still pending: never before the card is stored,
// for a standalone or another action's request, for a malformed id, a changed row, a superseded,
// consumed or reserved card, a non-awaiting action or after the card's expiry; and only ever the
// same-origin path /surface/confirm/vr-<16 hex>. The status JSON and the card's anchor agree.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
)

// confirmLink asserts the action status's confirmHref and the card's anchor: want is the exact
// path, or "" for no link (no href, hidden).
func (p finishRechecks) confirmLink(t *testing.T, row store.OperatorActionRow, want string) {
	t.Helper()
	href := "/surface/operator-actions/" + row.ID
	var s map[string]any
	if err := json.Unmarshal([]byte(p.request("GET", href+"/status.json", nil, nil)), &s); err != nil {
		t.Fatal(err)
	}
	got, present := s["confirmHref"]
	anchor := `<a id="operator-confirm" hidden>`
	if want != "" {
		anchor = `<a id="operator-confirm" href="` + want + `">`
	}
	// QUICKSTART names the link exactly as the card prints it (rule 3k).
	docs := strings.Join(strings.Fields(string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))), " ")
	if !strings.Contains(docs, "shows a **Confirm the pull request with your key** link to that path") {
		t.Fatal("QUICKSTART lost the confirm link's name")
	}
	if card := p.request("GET", href, nil, nil); present != (want != "") || want != "" && got != want ||
		!strings.Contains(card, `>Confirm the pull request with your key</a>`) ||
		strings.Count(card, `id="operator-confirm"`) != 1 || !strings.Contains(card, anchor) {
		t.Fatalf("confirm link %v (%v), want %q", got, present, want)
	}
}

// linkRow runs one confirm-link row: setup edits the rig, the link must be want, and undo restores it.
func (p finishRechecks) linkRow(t *testing.T, name string, row store.OperatorActionRow, want func() string, setup func() func()) {
	t.Helper()
	t.Run("link/"+name, func(t *testing.T) {
		undo := setup()
		defer undo()
		before := p.cardRows(t)
		p.confirmLink(t, row, want())
		if p.cardRows(t) != before {
			t.Fatal("reading the confirm link wrote")
		}
	})
}

// forgeCardID moves the linked card, its step, receipt and V3 row to id in step, and back.
func (p finishRechecks) forgeCardID(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard, id string) func() {
	t.Helper()
	move := func(from, to string) {
		moved := card
		moved.Request = to
		receipt, _ := json.Marshal(moved)
		p.exec(t, "UPDATE operator_action_steps SET identity=?, receipt=? WHERE kind='v3-card' AND identity=?", to, receipt, from)
		p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", to, row.ID)
		p.exec(t, "UPDATE verb_requests SET request_id=? WHERE request_id=?", to, from)
	}
	move(card.Request, id)
	return func() { move(id, card.Request) }
}
