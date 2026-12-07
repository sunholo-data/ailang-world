package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestLogCursorQuery(t *testing.T) {
	d := newHandlerDaemon(t)
	current := seedGenesisEmbedded(t, d, "cursor")

	// Seed entry 0 so genesis log entry exists.
	commit0 := testCommit(current, 0, "cursor-0")
	if err := d.store.Commit(boundedTestContext(t), commit0); err != nil {
		t.Fatalf("Commit(0): %v", err)
	}
	current = commit0.NextWorld

	t.Run("after_entry=0 with only entry 0 returns empty list and next_cursor=0", func(t *testing.T) {
		rec := requestRecorder(t, d, http.MethodGet, "/v1/log?after_entry=0", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		if !strings.Contains(rec.Body.String(), `"next_cursor":0`) {
			t.Fatalf("expected explicit next_cursor:0 in JSON, got %s", rec.Body)
		}
		var body logRangeResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Items) != 0 {
			t.Fatalf("got %d items, want 0", len(body.Items))
		}
		if body.NextCursor == nil || *body.NextCursor != 0 {
			t.Fatalf("next_cursor = %v, want 0", body.NextCursor)
		}
	})

	// Seed entries 1..5 (so entries 0..5 exist).
	const extraEntries = 5
	for i := int64(1); i <= extraEntries; i++ {
		commit := testCommit(current, i, fmt.Sprintf("cursor-%d", i))
		if err := d.store.Commit(boundedTestContext(t), commit); err != nil {
			t.Fatalf("Commit(%d): %v", i, err)
		}
		current = commit.NextWorld
	}

	t.Run("omitted cursor preserves existing behavior without next_cursor", func(t *testing.T) {
		rec := requestRecorder(t, d, http.MethodGet, "/v1/log", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), `"next_cursor"`) {
			t.Fatalf("omitted after_entry must not emit next_cursor, got %s", rec.Body)
		}
		var body logRangeResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Items) != extraEntries+1 || body.Items[0].Header.EntryIndex != 0 || body.Items[len(body.Items)-1].Header.EntryIndex != extraEntries {
			t.Fatalf("items count=%d, want %d (indices 0..%d)", len(body.Items), extraEntries+1, extraEntries)
		}
		if body.NextCursor != nil {
			t.Fatalf("next_cursor = %v, want nil", *body.NextCursor)
		}
	})

	t.Run("after_entry=0 returns entries strictly greater than 0", func(t *testing.T) {
		rec := requestRecorder(t, d, http.MethodGet, "/v1/log?after_entry=0", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		var body logRangeResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Items) != extraEntries {
			t.Fatalf("got %d items, want %d", len(body.Items), extraEntries)
		}
		for i, item := range body.Items {
			wantIdx := int64(i + 1)
			if item.Header.EntryIndex != wantIdx {
				t.Fatalf("items[%d].entryIndex = %d, want %d", i, item.Header.EntryIndex, wantIdx)
			}
		}
		if body.NextCursor == nil || *body.NextCursor != extraEntries {
			t.Fatalf("next_cursor = %v, want %d", body.NextCursor, extraEntries)
		}
	})

	t.Run("after_entry=N returns only entries > N and supports limit pagination", func(t *testing.T) {
		rec := requestRecorder(t, d, http.MethodGet, "/v1/log?after_entry=2&limit=2", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		var page1 logRangeResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &page1); err != nil {
			t.Fatal(err)
		}
		if len(page1.Items) != 2 || page1.Items[0].Header.EntryIndex != 3 || page1.Items[1].Header.EntryIndex != 4 {
			t.Fatalf("page1 items = %+v, want entries 3 and 4", page1.Items)
		}
		if page1.NextCursor == nil || *page1.NextCursor != 4 {
			t.Fatalf("page1 next_cursor = %v, want 4", page1.NextCursor)
		}

		rec2 := requestRecorder(t, d, http.MethodGet, fmt.Sprintf("/v1/log?after_entry=%d&limit=2", *page1.NextCursor), nil)
		if rec2.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec2.Code, rec2.Body)
		}
		var page2 logRangeResponse
		if err := json.Unmarshal(rec2.Body.Bytes(), &page2); err != nil {
			t.Fatal(err)
		}
		if len(page2.Items) != 1 || page2.Items[0].Header.EntryIndex != 5 {
			t.Fatalf("page2 items = %+v, want entry 5", page2.Items)
		}
		if page2.NextCursor == nil || *page2.NextCursor != 5 {
			t.Fatalf("page2 next_cursor = %v, want 5", page2.NextCursor)
		}
	})

	t.Run("after_entry >= latest returns empty list with next_cursor == after_entry", func(t *testing.T) {
		for _, cursor := range []int64{extraEntries, extraEntries + 100} {
			rec := requestRecorder(t, d, http.MethodGet, fmt.Sprintf("/v1/log?after_entry=%d", cursor), nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("cursor=%d status=%d body=%s", cursor, rec.Code, rec.Body)
			}
			var body logRangeResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if len(body.Items) != 0 {
				t.Fatalf("cursor=%d got %d items, want 0", cursor, len(body.Items))
			}
			if body.NextCursor == nil || *body.NextCursor != cursor {
				t.Fatalf("cursor=%d next_cursor = %v, want %d", cursor, body.NextCursor, cursor)
			}
		}
	})

	t.Run("invalid after_entry returns 400 Bad Request", func(t *testing.T) {
		cases := []struct {
			name  string
			query string
		}{
			{"negative -1", "?after_entry=-1"},
			{"negative -42", "?after_entry=-42"},
			{"non-integer", "?after_entry=abc"},
			{"float", "?after_entry=1.5"},
			{"empty", "?after_entry="},
			{"combined with from", "?from=0&after_entry=0"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				rec := requestRecorder(t, d, http.MethodGet, "/v1/log"+tc.query, nil)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("query=%s status=%d body=%s, want 400", tc.query, rec.Code, rec.Body)
				}
			})
		}
	})
}
