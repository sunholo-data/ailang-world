// Writer-lock support for the RATIFIED single-writer process model
// (w-worldd-m2 Decision 2, revision r3 — arm A, ratified attended by Mark,
// 2026-07-27).
//
// This file holds the platform-independent half: the structured contention
// error, DSN classification (the in-memory carve-out), and the canonical
// database identity used by BOTH the SQLite handle and the lock file. The
// OS primitive itself lives in writer_lock_unix.go / writer_lock_other.go.
//
// Shape of the invariant:
//
//   - Open(path) on a FILE-BACKED database takes a NON-WAITING OS-backed
//     exclusive lock on "<canonical-db>.writer.lock" BEFORE any SQLite write
//     handle exists. Contention returns *WriterAlreadyActive immediately; it
//     never waits, never retries, never blocks.
//   - An in-memory database is per-connection and physically unreachable from
//     another process, so there is nothing to exclude: no lock is taken and no
//     lock file is created. This is decided on the resolved DSN BEFORE any
//     canonicalization.
//   - Lock-file EXISTENCE is never ownership. The OS drops ownership when the
//     holding process dies, so a leftover pathname from a killed writer cannot
//     wedge the database — a fresh process reopens the same file and reacquires.
package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// writerLockSuffix is appended to the canonical database path to name the lock
// file. The lock is process/OS state, never database state: schema.sql is
// unchanged by the single-writer model.
const writerLockSuffix = ".writer.lock"

// WriterAlreadyActive reports that another process (or another open file
// description in this process) already holds the exclusive writer lock for a
// database. It is returned immediately on contention — Open never waits for the
// incumbent writer to go away.
type WriterAlreadyActive struct {
	// DBPath is the canonical database path whose writer authority is held.
	DBPath string
	// LockPath is the lock file guarding DBPath.
	LockPath string
}

func (e *WriterAlreadyActive) Error() string {
	return fmt.Sprintf(
		"store: another process already holds the writer lock for %q (lock file %q); "+
			"only one writer may be active per database", e.DBPath, e.LockPath)
}

// IsWriterAlreadyActive reports whether err is (or wraps) a
// *WriterAlreadyActive. It mirrors the landed IsConflict idiom.
func IsWriterAlreadyActive(err error) bool {
	var w *WriterAlreadyActive
	return errors.As(err, &w)
}

// UnsupportedPlatformError is returned when the writer lock cannot be taken
// because this build has no OS lock primitive wired up. Refusing to open is
// deliberate: silently skipping the lock would turn the fail-closed guarantee
// into an unenforced comment.
type UnsupportedPlatformError struct {
	GOOS string
}

func (e *UnsupportedPlatformError) Error() string {
	return fmt.Sprintf("store: single-writer lock is not implemented for GOOS=%q; "+
		"refusing to open a write handle without it", e.GOOS)
}

// writerLock is a held OS-level exclusive lock. The lock is a property of the
// OPEN FILE DESCRIPTION, so the *os.File must stay open for the Store's whole
// lifetime — closing it releases the lock.
type writerLock struct {
	dbPath   string
	lockPath string
	file     *os.File
}

// isInMemoryDSN reports whether dsn names a SQLite in-memory database, using the
// same DSN reading as the pinned modernc.org/sqlite driver:
//
//   - ":memory:" (bare, or as the path part of a file: URI: "file::memory:");
//   - any file: URI carrying mode=memory.
//
// Query parameters on a NON-file: DSN are dropped by the driver before it ever
// sees them, so they are dropped here too — otherwise "x.db?mode=memory" would
// be classified in-memory while the driver opened a real, unlocked file.
func isInMemoryDSN(dsn string) bool {
	pathPart, rawQuery, hasQuery := strings.Cut(dsn, "?")
	if strings.HasPrefix(pathPart, "file:") {
		pathPart = strings.TrimPrefix(pathPart, "file:")
	} else {
		hasQuery = false
	}
	if pathPart == ":memory:" {
		return true
	}
	if !hasQuery {
		return false
	}
	q, err := url.ParseQuery(rawQuery)
	return err == nil && q.Get("mode") == "memory"
}

// resolveDSN splits a file-backed DSN into its canonical absolute database path
// and the driver query parameters carried by a file: URI DSN (nil for a plain
// path DSN).
//
// The canonical path is what makes the invariant hold across path spellings:
// two processes reaching one database by different names (relative, symlinked,
// dot-segmented) resolve to the same identity and therefore to the same lock
// file, so they collide as they must.
func resolveDSN(dsn string) (canonical string, params url.Values, err error) {
	pathPart, rawQuery, hasQuery := strings.Cut(dsn, "?")
	if strings.HasPrefix(pathPart, "file:") {
		pathPart = strings.TrimPrefix(pathPart, "file:")
		// "file:///abs" and "file://localhost/abs" both denote /abs.
		pathPart = strings.TrimPrefix(pathPart, "//localhost")
		if strings.HasPrefix(pathPart, "//") {
			pathPart = strings.TrimPrefix(pathPart, "//")
		}
		if unescaped, uerr := url.PathUnescape(pathPart); uerr == nil {
			pathPart = unescaped
		}
		if hasQuery {
			params, err = url.ParseQuery(rawQuery)
			if err != nil {
				return "", nil, fmt.Errorf("store: parse DSN query %q: %w", rawQuery, err)
			}
		}
	}
	if pathPart == "" {
		return "", nil, fmt.Errorf("store: empty database path in DSN %q", dsn)
	}
	canonical, err = canonicalDBPath(pathPart)
	if err != nil {
		return "", nil, err
	}
	return canonical, params, nil
}

// canonicalDBPath resolves path to an absolute, symlink-free database identity.
// The target usually does not exist yet on first open, so symlinks are resolved
// on the PARENT directory and the base name is rejoined afterwards.
func canonicalDBPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("store: resolve %q: %w", path, err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("store: resolve %q: %w", path, err)
	}
	// Not created yet: canonicalize the directory that will hold it.
	dir, base := filepath.Split(abs)
	resolvedDir, derr := filepath.EvalSymlinks(filepath.Clean(dir))
	if derr != nil {
		return "", fmt.Errorf("store: resolve parent of %q: %w", path, derr)
	}
	return filepath.Join(resolvedDir, base), nil
}

// busyTimeoutMillis is the lock-layer retry window applied to every production
// connection (w-daemon-read-cancellation §2.2). It is the LOCK policy, and it
// — not the request context — bounds a read blocked on a lock: the driver's
// interrupt does not break SQLite's busy-retry sleep. daemon.New validates
// configuration only: it refuses to start unless this CONFIGURED window is
// numerically below its CONFIGURED read deadline (ErrUnorderedTimeouts). That
// does not guarantee a lock-blocked read completes before the deadline, because
// SQLite's retry granularity can exceed the gap. At 2000 ms against 10 s, a
// lock-blocked daemon read was measured ending at ~2.05 s with SQLITE_BUSY,
// which the daemon reports as a sanitized 500 — a measured margin, not a bound
// (w-daemon-lock-wait-not-deadline-bound P3). It is large enough to ride out a
// writer's commit burst instead of failing instantly with SQLITE_BUSY.
const busyTimeoutMillis = 2000

// withBusyTimeout returns params with a busy_timeout pragma added, UNLESS the
// caller's own DSN already set one — an explicit caller value is never
// overridden. The driver applies _pragma per physical connection at open time,
// so the setting survives pool connection recycling, which an
// `Exec("PRAGMA ...")` issued after Open would not.
func withBusyTimeout(params url.Values) url.Values {
	out := url.Values{}
	for k, v := range params {
		out[k] = append([]string(nil), v...)
	}
	for _, pragma := range out["_pragma"] {
		if strings.HasPrefix(strings.TrimSpace(pragma), "busy_timeout") {
			return out
		}
	}
	out.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeoutMillis))
	return out
}

// busyTimeoutFromParams resolves the busy_timeout pragma exactly once at Open.
//
// It returns the FIRST valid busy_timeout in DSN order, because that is what the
// pinned driver actually applies — MEASURED, not assumed: a DSN carrying
// busy_timeout(100) then busy_timeout(7000) reads back `PRAGMA busy_timeout` =
// 100, and the reversed order reads back 7000
// (TestBusyTimeoutMatchesTheDriverUnderDuplicatePragmas). An earlier revision of
// this function documented the opposite and returned the LAST value, so a
// caller DSN with two pragmas made the accessor UNDER-report the real lock-retry
// window — the unsafe direction for AC18's ObjectReadTimeout > BusyTimeout()
// ordering, which is the whole point of exporting this.
//
// First-wins also matches withBusyTimeout, which returns early on ANY existing
// busy_timeout precisely so an explicit caller value is never overridden.
func busyTimeoutFromParams(params url.Values) time.Duration {
	var timeout time.Duration
	for _, pragma := range params["_pragma"] {
		text := strings.TrimSpace(pragma)
		if !strings.HasPrefix(text, "busy_timeout") {
			continue
		}
		arg := strings.TrimSpace(strings.TrimPrefix(text, "busy_timeout"))
		if strings.HasPrefix(arg, "(") && strings.HasSuffix(arg, ")") {
			arg = strings.TrimSpace(arg[1 : len(arg)-1])
		} else if strings.HasPrefix(arg, "=") {
			arg = strings.TrimSpace(strings.TrimPrefix(arg, "="))
		} else {
			continue
		}
		millis, err := strconv.ParseInt(arg, 10, 64)
		if err == nil {
			return time.Duration(millis) * time.Millisecond
		}
	}
	return timeout
}

func busyTimeoutFromDSN(dsn string) time.Duration {
	_, rawQuery, ok := strings.Cut(dsn, "?")
	if !ok {
		return 0
	}
	params, err := url.ParseQuery(rawQuery)
	if err != nil {
		return -1
	}
	return busyTimeoutFromParams(params)
}

// writeDSN renders the DSN handed to the driver for a WRITE handle. Parameters
// carried by a URI DSN are kept, and the busy_timeout pragma is injected when
// the caller did not set one — which means a production write handle is always
// rendered as a file: URI, since it always carries at least that parameter.
func writeDSN(canonical string, params url.Values) string {
	return fileURI(canonical, withBusyTimeout(params))
}

// readOnlyDSN renders the DSN handed to the driver for a READ-ONLY handle. The
// driver always passes SQLITE_OPEN_READWRITE|CREATE|URI, and SQLite's mode=
// parameter may only RESTRICT those flags, never elevate them — so mode=ro
// yields a genuinely read-only connection.
func readOnlyDSN(canonical string, params url.Values) string {
	q := withBusyTimeout(params)
	q.Set("mode", "ro")
	return fileURI(canonical, q)
}

// fileURI builds a "file://<path>?<params>" DSN with proper escaping.
func fileURI(canonical string, params url.Values) string {
	u := url.URL{Scheme: "file", Path: canonical}
	if len(params) > 0 {
		u.RawQuery = params.Encode()
	}
	return u.String()
}

// acquireWriterLockWithWait acquires the exclusive writer lock for dbPath,
// retrying *WriterAlreadyActive contention in jittered 50–100 ms steps up to
// maxWait. Non-contention errors (e.g., UnsupportedPlatformError, permission
// errors) fail immediately. Respects ctx cancellation cleanly. Once maxWait
// expires, returns the exact *WriterAlreadyActive error.
func acquireWriterLockWithWait(ctx context.Context, dbPath string, maxWait time.Duration) (*writerLock, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lock, err := acquireWriterLock(dbPath)
	if err == nil || !IsWriterAlreadyActive(err) || maxWait <= 0 {
		return lock, err
	}
	lastErr := err
	deadline := time.Now().Add(maxWait)
	base := 50 * time.Millisecond
	const (
		stepIncrement = 15 * time.Millisecond
		maxBase       = 80 * time.Millisecond
		jitterMax     = 20 * time.Millisecond
	)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, lastErr
		}
		sleep := base + rand.N(jitterMax)
		if sleep > remaining {
			sleep = remaining
		}
		if base < maxBase {
			base += stepIncrement
			if base > maxBase {
				base = maxBase
			}
		}
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
		lock, err = acquireWriterLock(dbPath)
		if err == nil {
			return lock, nil
		}
		if !IsWriterAlreadyActive(err) {
			return nil, err
		}
		lastErr = err
	}
}

// WriterLockHeld reports whether a writer currently holds the single-writer
// lock for the database at path (row 138 M4, `ailang-worldd doctor`). It is
// NON-MUTATING: it creates no database, no lock file and no directory, takes
// no writer authority and opens no SQLite handle, so it is safe beside a live
// daemon and on a path that does not exist yet. An in-memory DSN has no lock
// and reports false.
func WriterLockHeld(path string) (bool, error) {
	if isInMemoryDSN(path) {
		return false, nil
	}
	canonical, _, err := resolveDSN(path)
	if err != nil {
		return false, err
	}
	return writerLockHeld(canonical + writerLockSuffix)
}
