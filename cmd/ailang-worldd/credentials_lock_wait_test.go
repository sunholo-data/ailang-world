package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/store"
)

func TestOpenCredentialsForSessionWaitsForTransientHolder(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "world.db")
	s, err := store.Open(db)
	if err != nil {
		t.Fatalf("open world db: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close world db: %v", err)
	}
	creds := filepath.Join(dir, store.CredentialsFileName)
	holder, err := store.OpenCredentials(creds)
	if err != nil {
		t.Fatalf("holder OpenCredentials: %v", err)
	}

	released := make(chan error, 1)
	go func() {
		time.Sleep(150 * time.Millisecond)
		released <- holder.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	st, err := openCredentialsForSession(ctx, db, creds)
	if err != nil {
		t.Fatalf("openCredentialsForSession failed despite transient holder: %v", err)
	}
	_ = st.Close()
	if rerr := <-released; rerr != nil {
		t.Fatalf("holder close: %v", rerr)
	}
}

func TestOpenCredentialsForSessionReturnsWriterAlreadyActiveUnderTightContext(t *testing.T) {
	orig := cliCredentialsLockWait
	cliCredentialsLockWait = 4 * time.Second
	t.Cleanup(func() { cliCredentialsLockWait = orig })

	dir := t.TempDir()
	db := filepath.Join(dir, "world.db")
	s, err := store.Open(db)
	if err != nil {
		t.Fatalf("open world db: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close world db: %v", err)
	}
	creds := filepath.Join(dir, store.CredentialsFileName)
	holder, err := store.OpenCredentials(creds)
	if err != nil {
		t.Fatalf("holder OpenCredentials: %v", err)
	}
	defer func() { _ = holder.Close() }()

	// A 700ms context has 200ms after the 500ms write headroom: must return
	// *store.WriterAlreadyActive (not context.DeadlineExceeded) with the
	// exact CLI contention message.
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()

	st, err := openCredentialsForSession(ctx, db, creds)
	if st != nil {
		_ = st.Close()
		t.Fatalf("expected error while lock is held")
	}
	if !store.IsWriterAlreadyActive(err) {
		t.Fatalf("err = %v, want *store.WriterAlreadyActive", err)
	}
	if !strings.Contains(err.Error(), "another session new/mint/revoke is writing this credentials store") {
		t.Fatalf("err = %q, missing CLI contention message", err.Error())
	}
}
