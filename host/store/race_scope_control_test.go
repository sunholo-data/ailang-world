//go:build race && world_race_control

package store

import (
	"database/sql"
	"sync"
	"testing"
)

func raceControlDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	var n int
	if err := db.QueryRow("SELECT length(?)", []byte("ok")).Scan(&n); err != nil || n != 2 {
		t.Fatalf("preflight: n=%d err=%v", n, err)
	}
	return db
}

func TestWorldRaceControlLocal(t *testing.T) {
	db := raceControlDB(t)
	shared := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				shared++
			}
			_, _ = db.Exec("SELECT 1")
		}()
	}
	wg.Wait()
	t.Log(shared)
}

func TestWorldRaceControlBlob(t *testing.T) {
	db := raceControlDB(t)
	blob := make([]byte, 4096)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 100000 {
			blob[0]++
		}
	}()
	for range 50 {
		var n int
		if err := db.QueryRow("SELECT length(?)", blob).Scan(&n); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
}
