package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenCredentialsWithWaitSucceedsAfterHolderReleases(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	holder, err := OpenCredentials(path)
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

	start := time.Now()
	waiter, err := OpenCredentialsWithWait(ctx, path, 2*time.Second)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("OpenCredentialsWithWait failed after %v: %v", elapsed, err)
	}
	defer func() { _ = waiter.Close() }()

	if rerr := <-released; rerr != nil {
		t.Fatalf("holder Close: %v", rerr)
	}
	if elapsed < 100*time.Millisecond {
		t.Fatalf("waiter returned too early (%v); holder held lock for 150ms", elapsed)
	}
	if waiter.Version() != CredentialsSchemaVersion {
		t.Fatalf("waiter schema version = %d, want %d", waiter.Version(), CredentialsSchemaVersion)
	}
}

func TestOpenCredentialsWithWaitExpiresWithWriterAlreadyActive(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	holder, err := OpenCredentials(path)
	if err != nil {
		t.Fatalf("holder OpenCredentials: %v", err)
	}
	defer func() { _ = holder.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const waitBudget = 200 * time.Millisecond
	start := time.Now()
	waiter, err := OpenCredentialsWithWait(ctx, path, waitBudget)
	elapsed := time.Since(start)
	if waiter != nil {
		_ = waiter.Close()
		t.Fatalf("expected error while lock is held, got open handle")
	}
	var active *WriterAlreadyActive
	if !errors.As(err, &active) {
		t.Fatalf("OpenCredentialsWithWait error = %T (%v), want *WriterAlreadyActive", err, err)
	}
	if !IsWriterAlreadyActive(err) {
		t.Fatalf("IsWriterAlreadyActive(%v) = false, want true", err)
	}
	if active.DBPath == "" || active.LockPath == "" {
		t.Fatalf("WriterAlreadyActive missing paths: %+v", active)
	}
	if elapsed < waitBudget-20*time.Millisecond {
		t.Fatalf("expired too early (%v < %v)", elapsed, waitBudget)
	}
	if elapsed > 1*time.Second {
		t.Fatalf("expired too late (%v > 1s)", elapsed)
	}
}

func TestOpenCredentialsWithWaitRespectsContextCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	holder, err := OpenCredentials(path)
	if err != nil {
		t.Fatalf("holder OpenCredentials: %v", err)
	}
	defer func() { _ = holder.Close() }()

	t.Run("cancelled-while-waiting", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(60 * time.Millisecond)
			cancel()
		}()

		start := time.Now()
		waiter, err := OpenCredentialsWithWait(ctx, path, 5*time.Second)
		elapsed := time.Since(start)
		if waiter != nil {
			_ = waiter.Close()
			t.Fatalf("expected cancellation error, got open handle")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if elapsed > 500*time.Millisecond {
			t.Fatalf("did not abort immediately on cancel: elapsed %v", elapsed)
		}
	})

	t.Run("already-cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		start := time.Now()
		waiter, err := OpenCredentialsWithWait(ctx, path, 5*time.Second)
		elapsed := time.Since(start)
		if waiter != nil {
			_ = waiter.Close()
			t.Fatalf("expected cancellation error, got open handle")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if elapsed > 100*time.Millisecond {
			t.Fatalf("already-cancelled context took %v", elapsed)
		}
	})
}

func TestWorldStoreWriterLockRemainsFailFast(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.db")
	holder, err := Open(path)
	if err != nil {
		t.Fatalf("holder Open: %v", err)
	}
	defer func() { _ = holder.Close() }()

	start := time.Now()
	second, err := Open(path)
	elapsed := time.Since(start)
	if second != nil {
		_ = second.Close()
		t.Fatalf("expected second world.db Open to fail immediately")
	}
	if !IsWriterAlreadyActive(err) {
		t.Fatalf("second Open error = %v, want *WriterAlreadyActive", err)
	}
	if elapsed > 250*time.Millisecond {
		t.Fatalf("world.db Open was not fail-fast: elapsed %v", elapsed)
	}
}
