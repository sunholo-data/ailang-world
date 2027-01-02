package store

import (
	"bytes"
	"context"
	"database/sql"
	"net/url"
	"testing/synctest"

	"errors"
	"modernc.org/sqlite"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// canonicalCredentialsV1DDL is review-visible policy, hardcoded like
// canonicalTableDDL: the version-1 credentials table, byte-identical in
// columns to the world store's v3/v4 table so the move copies it unchanged.
var canonicalCredentialsV1DDL = `CREATE TABLE session_credentials (
    credential_id TEXT PRIMARY KEY,
    episode_id   TEXT NOT NULL CHECK (episode_id <> ''),
    grants_json  TEXT NOT NULL,
    expires_at   INTEGER NOT NULL,
    created_at   INTEGER NOT NULL
)`

// canonicalCredentialsDDL is the current (version 2, row 189 M2) table: the
// version-1 columns plus the nullable profile binding.
var canonicalCredentialsDDL = `CREATE TABLE session_credentials (
    credential_id TEXT PRIMARY KEY,
    episode_id   TEXT NOT NULL CHECK (episode_id <> ''),
    grants_json  TEXT NOT NULL,
    expires_at   INTEGER NOT NULL,
    created_at   INTEGER NOT NULL,
    project TEXT CHECK (project IS NULL OR project <> ''),
    profile_digest TEXT CHECK ((profile_digest IS NULL) = (project IS NULL) AND (profile_digest IS NULL OR profile_digest <> ''))
)`

// canonicalMintRequestsDDL is the current (version 4, row 201) mint_requests table, review-visible
// like canonicalCredentialsDDL: TestCredentialsSchemaMatchesCanonicalDDL and TestCredentialsUpgradeToV4
// compare the schema file and the upgrade constant against it.
var canonicalMintRequestsDDL = `CREATE TABLE mint_requests (
    request_id    TEXT PRIMARY KEY CHECK (length(request_id) = 19 AND request_id GLOB 'mr-[0-9a-f]*'),
    request       BLOB NOT NULL,
    digest        TEXT NOT NULL CHECK (length(digest) = 64),
    challenge     TEXT NOT NULL CHECK (length(challenge) = 64),
    episode_id    TEXT NOT NULL CHECK (episode_id <> ''),
    created_at    INTEGER NOT NULL,
    expires_at    INTEGER NOT NULL CHECK (expires_at > created_at),
    consumed_at   INTEGER,
    approved_by   TEXT CHECK (approved_by IS NULL OR approved_by <> ''),
    credential_id TEXT,
    CHECK ((consumed_at IS NULL) = (approved_by IS NULL) AND (consumed_at IS NULL) = (credential_id IS NULL))
)`

// canonicalApproversDDL is the current (version 5, row 201 A1b) approvers table, review-visible
// like canonicalMintRequestsDDL.
var canonicalApproversDDL = `CREATE TABLE approvers (
    name         TEXT PRIMARY KEY CHECK (length(name) BETWEEN 1 AND 48),
    format       TEXT NOT NULL CHECK (format <> ''),
    public_key   BLOB NOT NULL UNIQUE CHECK (length(public_key) > 0),
    enrolled_at  INTEGER NOT NULL CHECK (enrolled_at > 0),
    last_used_at INTEGER CHECK (last_used_at IS NULL OR last_used_at >= enrolled_at),
    revoked_at   INTEGER CHECK (revoked_at IS NULL OR revoked_at >= enrolled_at)
)`

// canonicalPasskeysDDL is the current (version 6, row 201 A2) webauthn_credentials table.
var canonicalPasskeysDDL = `CREATE TABLE webauthn_credentials (
    name            TEXT PRIMARY KEY CHECK (length(name) BETWEEN 1 AND 48),
    credential_id   BLOB NOT NULL UNIQUE CHECK (length(credential_id) BETWEEN 1 AND 1023),
    rp_id           TEXT NOT NULL CHECK (rp_id <> ''),
    origin          TEXT NOT NULL CHECK (origin <> ''),
    alg             INTEGER NOT NULL CHECK (alg IN (-7, -8)),
    aaguid          BLOB NOT NULL CHECK (length(aaguid) = 16),
    backup_eligible INTEGER NOT NULL CHECK (backup_eligible IN (0, 1)),
    sign_count      INTEGER NOT NULL CHECK (sign_count BETWEEN 0 AND 4294967295)
)`

func TestCredentialsSchemaMatchesCanonicalDDL(t *testing.T) {
	c := openTestCredentials(t)
	ddl := tableDDL(t, c.db)
	requireExactTableNames(t, "fresh credentials store", ddl, credentialsTables(credentialsSchemaVersion))
	for name, got := range map[string]string{"schema file": ddl["webauthn_credentials"], "passkeysSQL": passkeysSQL} {
		if normalizeDDL(got) != normalizeDDL(canonicalPasskeysDDL) {
			t.Fatalf("webauthn_credentials DDL (%s):\n got: %s\nwant: %s", name, got, canonicalPasskeysDDL)
		}
	}
	if got, want := normalizeDDL(ddl["approvers"]), normalizeDDL(canonicalApproversDDL); got != want {
		t.Fatalf("approvers DDL:\n got: %s\nwant: %s", got, want)
	}
	if got, want := normalizeDDL(approversSQL), normalizeDDL(canonicalApproversDDL); got != want {
		t.Fatalf("approversSQL differs from the canonical approvers DDL:\n got: %s\nwant: %s", got, want)
	}
	if got, want := normalizeDDL(ddl["session_credentials"]), normalizeDDL(canonicalCredentialsDDL); got != want {
		t.Fatalf("credentials DDL:\n got: %s\nwant: %s", got, want)
	}
	if got, want := normalizeDDL(ddl["mint_requests"]), normalizeDDL(canonicalMintRequestsDDL); got != want {
		t.Fatalf("mint_requests DDL:\n got: %s\nwant: %s", got, want)
	}
	if got, want := normalizeDDL(mintRequestsSQL), normalizeDDL(canonicalMintRequestsDDL); got != want {
		t.Fatalf("mintRequestsSQL differs from the canonical mint_requests DDL:\n got: %s\nwant: %s", got, want)
	}
	if got := normalizeDDL(ddl["episode_starts"]); got != normalizeDDL(`CREATE TABLE episode_starts (
    episode TEXT PRIMARY KEY CHECK (episode <> ''),
    start_json TEXT NOT NULL
)`) {
		t.Fatalf("episode start DDL: %s", got)
	}
	// The pre-split world table is the version-1 table, column for column.
	v4 := rawDB(t, filepath.Join(t.TempDir(), "v4.db"))
	if _, err := v4.Exec(schemaV4SQL); err != nil {
		t.Fatal(err)
	}
	if got := normalizeDDL(tableDDL(t, v4)["session_credentials"]); got != normalizeDDL(canonicalCredentialsV1DDL) {
		t.Fatalf("v4 world table differs from the version-1 credentials table: %s", got)
	}
	var version int
	if err := c.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 14 {
		t.Fatalf("credentials user_version = %d %v, want 14 (onboarding actions and effects)", version, err)
	}
}

// openTestCredentials opens a file-backed credentials store in a temp dir.
func openTestCredentials(t testing.TB) *Credentials {
	t.Helper()
	c, err := OpenCredentials(filepath.Join(t.TempDir(), CredentialsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// TestCredentialsMintAndRevokeBesideALiveWorldWriter is row 189's store-level
// lock proof (D-WORLD-85 C): while a SECOND OS PROCESS holds the WORLD store's
// writer lock (what `serve` does), the credentials store's own writer lock is
// free, so a mint and a revoke both land — and the world lock still refuses a
// second world writer. Mutant: give the credentials store the world store's
// lock file and OpenCredentials below returns *WriterAlreadyActive.
func TestCredentialsMintAndRevokeBesideALiveWorldWriter(t *testing.T) {
	world := filepath.Join(t.TempDir(), "world.db")
	h := startWriterHelper(t, world)

	// The world writer lock still protects everything else.
	if s, err := Open(world); err == nil {
		_ = s.Close()
		t.Fatal("a second world writer opened beside the live one")
	} else if !IsWriterAlreadyActive(err) {
		t.Fatalf("second world writer: %v, want WriterAlreadyActive", err)
	}

	credPath, err := DefaultCredentialsPath(world)
	if err != nil {
		t.Fatal(err)
	}
	c, err := OpenCredentials(credPath)
	if err != nil {
		t.Fatalf("credentials writer beside a live world writer: %v", err)
	}
	row := SessionRow{CredentialID: "beside-live", EpisodeID: "ep", GrantsJSON: "[]", ExpiresAt: 100, CreatedAt: 1}
	if err := c.MintSession(boundedTestContext(t), row); err != nil {
		t.Fatalf("mint beside a live world writer: %v", err)
	}
	// The credentials lock is real: a second credentials writer is refused.
	if c2, err := OpenCredentials(credPath); err == nil {
		_ = c2.Close()
		t.Fatal("a second credentials writer opened beside the first")
	} else if !IsWriterAlreadyActive(err) {
		t.Fatalf("second credentials writer: %v, want WriterAlreadyActive", err)
	}
	ro, err := OpenCredentialsReadOnly(credPath)
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := ro.ResolveSession(boundedTestContext(t), row.CredentialID)
	if err != nil || !ok || got != row {
		t.Fatalf("read-only resolve = %+v %v %v, want the minted row", got, ok, err)
	}
	if err := c.RevokeSession(boundedTestContext(t), row.CredentialID); err != nil {
		t.Fatalf("revoke beside a live world writer: %v", err)
	}
	if _, ok, err := ro.ResolveSession(boundedTestContext(t), row.CredentialID); err != nil || ok {
		t.Fatalf("resolve after revoke = %v %v, want unknown", ok, err)
	}
	_ = ro.Close()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	h.stop(t)
}

func TestDefaultCredentialsPathIsBesideTheWorldStore(t *testing.T) {
	dir := t.TempDir()
	got, err := DefaultCredentialsPath(filepath.Join(dir, "world.db"))
	if err != nil {
		t.Fatal(err)
	}
	canonicalDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(canonicalDir, "credentials.db"); got != want {
		t.Fatalf("DefaultCredentialsPath = %q, want %q", got, want)
	}
	dsn, err := DefaultCredentialsPath("file:" + filepath.Join(dir, "world.db") + "?_pragma=busy_timeout(100)")
	if err != nil || dsn != got {
		t.Fatalf("DSN form = %q %v, want %q", dsn, err, got)
	}
	if _, err := DefaultCredentialsPath(":memory:"); err == nil {
		t.Fatal("an in-memory world store got a default credentials path")
	}
}

// A world store passed as the credentials store is refused unmodified.
func TestOpenCredentialsRefusesAWorldStore(t *testing.T) {
	world := filepath.Join(t.TempDir(), "world.db")
	s, err := Open(world)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	db := rawDB(t, world)
	before, beforeVersion := schemaState(t, db)
	_ = db.Close()
	for _, open := range []func(string) (*Credentials, error){OpenCredentials, OpenCredentialsReadOnly} {
		c, err := open(world)
		if c != nil {
			_ = c.Close()
		}
		var schema *CredentialsSchemaError
		if !errors.As(err, &schema) {
			t.Fatalf("open world store as credentials: %v, want CredentialsSchemaError", err)
		}
	}
	after, afterVersion := schemaState(t, rawDB(t, world))
	if !reflect.DeepEqual(after, before) || afterVersion != beforeVersion {
		t.Fatalf("refused open changed the world store: %v/%d -> %v/%d", before, beforeVersion, after, afterVersion)
	}
}

func TestOpenCredentialsReadOnlyNeverCreates(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	if c, err := OpenCredentialsReadOnly(path); err == nil {
		_ = c.Close()
		t.Fatal("read-only open of a missing credentials store succeeded")
	}
	for _, p := range []string{path, path + writerLockSuffix} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("read-only open created %s: %v", p, err)
		}
	}
}

// A credentials store whose table was dropped is refused, never recreated
// empty (that would silently revoke everything).
func TestDroppedCredentialsTableIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	db := rawDB(t, path)
	if _, err := db.Exec(`DROP TABLE session_credentials`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	before, _ := schemaState(t, rawDB(t, path))
	if c, err := OpenCredentials(path); err == nil {
		_ = c.Close()
		t.Fatal("a credentials store missing its table was reopened")
	}
	// Version 3's episode_starts survives the drop; the refused open must
	// leave the tables exactly as it found them, recreating nothing.
	if after, _ := schemaState(t, rawDB(t, path)); !reflect.DeepEqual(after, before) {
		t.Fatalf("refused open changed the tables: %v -> %v", before, after)
	}
}

func TestCredentialsMethodsRequireADeadline(t *testing.T) {
	c := openTestCredentials(t)
	ctx := context.Background()
	row := SessionRow{CredentialID: "x", EpisodeID: "ep", GrantsJSON: "[]"}
	errs := map[string]error{
		"MintSession":   c.MintSession(ctx, row),
		"RevokeSession": c.RevokeSession(ctx, "x"),
	}
	_, _, errs["ResolveSession"] = c.ResolveSession(ctx, "x")
	_, errs["ListSessions"] = c.ListSessions(ctx, "", 1)
	errs["MintSessionWithPackageReservation"] = c.MintSessionWithPackageReservation(ctx, row, PackageReservation{})
	_, errs["ListPackageReservations"] = c.ListPackageReservations(ctx, row.EpisodeID)
	errs["PutMintRequest"] = c.PutMintRequest(ctx, testMintRequestRow(1, 1000), 1000)
	_, _, errs["MintRequest"] = c.MintRequest(ctx, "mr-0000000000000001")
	_, errs["PendingMintRequests"] = c.PendingMintRequests(ctx, 1000, 0)
	errs["MintSessionForRequest"] = c.MintSessionForRequest(ctx, row, okConsume(testMintRequestRow(1, 1000), 1010, new(int), new(int)))
	errs["EnrolApprover"] = c.EnrolApprover(ctx, ApproverRow{Name: "x", Format: "ssh", PublicKey: []byte("k"), EnrolledAt: 1000})
	_, _, errs["Approver"] = c.Approver(ctx, "x")
	_, _, errs["ApproverByKey"] = c.ApproverByKey(ctx, []byte("k"))
	_, errs["ListApprovers"] = c.ListApprovers(ctx)
	errs["RevokeApprover"] = c.RevokeApprover(ctx, "x", 1000)
	a, p := testPasskey("x", 1)
	errs["EnrolPasskey"] = c.EnrolPasskey(ctx, a, p)
	_, _, _, errs["PasskeyByCredentialID"] = c.PasskeyByCredentialID(ctx, p.CredentialID)
	_, _, errs["Passkey"] = c.Passkey(ctx, "x")
	_, errs["ActivePasskeys"] = c.ActivePasskeys(ctx)
	errs["RecordSurfaceApproval"] = c.RecordSurfaceApproval(ctx, SurfaceApprovalRow{}, 1000)
	_, _, errs["SurfaceApproval"] = c.SurfaceApproval(ctx, "mr-0000000000000001")
	errs["RecordKeyDecision"] = c.RecordKeyDecision(ctx, KeyDecisionRow{}, ApproverUse{}, 1000)
	errs["LandKeyDecision"] = c.LandKeyDecision(ctx, "x", "y")
	_, _, errs["KeyDecision"] = c.KeyDecision(ctx, "x")
	errs["PutVerbRequest"] = c.PutVerbRequest(ctx, VerbRequestRow{}, 1000)
	_, _, errs["VerbRequest"] = c.VerbRequest(ctx, "x")
	_, errs["PendingVerbRequests"] = c.PendingVerbRequests(ctx, 1000, 0)
	errs["ConsumeVerbRequest"] = c.ConsumeVerbRequest(ctx, "x", "y", ApproverUse{}, "", nil, "", 1000)
	_, errs["OperatorAction"] = c.OperatorAction(ctx, "x", 1000)
	_, errs["NextOperatorStart"] = c.NextOperatorStart(ctx, 1000)
	errs["ReserveOperatorStep"] = c.ReserveOperatorStep(ctx, OperatorStepKey{}, 1000)
	errs["ObserveOperatorStep"] = c.ObserveOperatorStep(ctx, OperatorStepKey{}, nil)
	errs["ReserveOperatorLaunch"] = c.ReserveOperatorLaunch(ctx, OperatorStartRecovery{}, [32]byte{}, nil, nil)
	errs["AuthorizeOperatorSpawn"] = c.AuthorizeOperatorSpawn(ctx, "x", [32]byte{}, nil, nil)
	_, _, errs["ReadOperatorSpawnInput"] = c.ReadOperatorSpawnInput(ctx, "x")
	_, errs["ReadOperatorLaunch"] = c.ReadOperatorLaunch(ctx, "x")
	errs["RecordOperatorLaunch"] = c.RecordOperatorLaunch(ctx, OperatorLaunchSnapshot{}, OperatorLaunchReceipt{}, nil, 1000)
	_, errs["OperatorStep"] = c.OperatorStep(ctx, OperatorStepKey{})
	_, errs["ReserveOperatorWorktree"] = c.ReserveOperatorWorktree(ctx, OperatorMintAttempt{}, "", nil, func() int64 { return 1000 })
	_, _, errs["ReadOperatorWorktree"] = c.ReadOperatorWorktree(ctx, "x")
	errs["DisposeOperatorWorktree"] = c.DisposeOperatorWorktree(ctx, OperatorStepKey{}, OperatorWorktreeAbsent, 1000)
	errs["ReadOperatorFiles"] = func() error { _, _, err := c.ReadOperatorFiles(ctx, "action"); return err }()
	errs["RecordOperatorFiles"] = c.RecordOperatorFiles(ctx, OperatorFileState{}, "", nil, nil)
	errs["CommitOperatorMint"] = c.CommitOperatorMint(ctx, OperatorMintInput{}, nil, nil)
	_, errs["ReadOperatorMint"] = c.ReadOperatorMint(ctx, "x")
	errs["AbortOperatorMint"] = c.AbortOperatorMint(ctx, OperatorMintReceipt{}, 1000)
	_, errs["OperatorHeartbeat"] = c.OperatorHeartbeat(ctx)
	_, errs["ReadOperatorHeartbeat"] = ReadOperatorHeartbeat(ctx, "")
	_, errs["ReadOperatorEpisodeOwner"] = ReadOperatorEpisodeOwner(ctx, c.display, "ep")
	_, errs["EpisodeHasUnresolvedOperatorSteps"] = EpisodeHasUnresolvedOperatorSteps(ctx, c.display, "ep")
	errs["StageOnboarding"] = c.StageOnboarding(ctx, OperatorCAS{}, OperatorOwner{}, 0, 1000)
	errs["UncertainOnboarding"] = c.UncertainOnboarding(ctx, OperatorCAS{}, OperatorOwner{})
	errs["ObserveOnboarding"] = c.ObserveOnboarding(ctx, OperatorCAS{}, OperatorOwner{}, approval.OnboardingFileID{}, nil, 1000)
	errs["ReserveOnboarding"] = c.ReserveOnboarding(ctx, OperatorCAS{}, OperatorOwner{}, nil, 1000)
	_, _, errs["NextOnboardingProfileWork"] = c.NextOnboardingProfileWork(ctx, "", "", 1000)
	errs["FailOnboarding"] = c.FailOnboarding(ctx, "oa-00000000000000000000000000000001", 1, OperatorOwner{}, 1000)
	errs["ExpireClaimedOnboarding"] = c.ExpireClaimedOnboarding(ctx, "oa-00000000000000000000000000000001", 1, 1600)
	errs["CancelClaimedOnboarding"] = c.CancelClaimedOnboarding(ctx, "oa-00000000000000000000000000000001", 1, 1000)
	_, _, errs["ReadOnboardingEffect"] = c.ReadOnboardingEffect(ctx, "oa-00000000000000000000000000000001")
	for name, err := range errs {
		if !errors.Is(err, ErrNoDeadline) {
			t.Errorf("%s(Background) = %v, want ErrNoDeadline", name, err)
		}
	}
	bounded, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := c.MintSession(bounded, row); err != nil {
		t.Fatalf("control: bounded mint: %v", err)
	}
	if _, err := c.ListApprovers(bounded); err != nil {
		t.Fatalf("control: bounded ListApprovers: %v", err)
	}
}

// TestCredentialsV4WithoutMintRequestsIsRefused (ST2b): a version 4 store whose mint_requests table
// was dropped is refused by both opens, and the refusal changes no table.
func TestCredentialsV4WithoutMintRequestsIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	db := rawDB(t, path)
	if _, err := db.Exec(`DROP TABLE mint_requests`); err != nil {
		t.Fatal(err)
	}
	before, _ := schemaState(t, db)
	for name, open := range map[string]func(string) (*Credentials, error){
		"writable":  OpenCredentials,
		"read-only": OpenCredentialsReadOnly,
	} {
		c, err := open(path)
		if c != nil {
			_ = c.Close()
		}
		var se *CredentialsSchemaError
		if !errors.As(err, &se) {
			t.Fatalf("%s open of a version 4 store without mint_requests: err %v, want *CredentialsSchemaError", name, err)
		}
	}
	if after, _ := schemaState(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("refused opens changed the tables: %v -> %v", before, after)
	}
}

// AS7: a version 5 store without its approvers table is refused by both opens, and the refusal
// changes nothing (the twin of TestCredentialsV4WithoutMintRequestsIsRefused).
func TestCredentialsV5WithoutApproversIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	db := rawDB(t, path)
	if _, err := db.Exec(`DROP TABLE approvers`); err != nil {
		t.Fatal(err)
	}
	before, _ := schemaState(t, db)
	for name, open := range map[string]func(string) (*Credentials, error){
		"writable":  OpenCredentials,
		"read-only": OpenCredentialsReadOnly,
	} {
		c, err := open(path)
		if c != nil {
			_ = c.Close()
		}
		var se *CredentialsSchemaError
		if !errors.As(err, &se) {
			t.Fatalf("%s open of a version 5 store without approvers: err %v, want *CredentialsSchemaError", name, err)
		}
	}
	if after, _ := schemaState(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("refused opens changed the tables: %v -> %v", before, after)
	}
}

func TestCredentialsReadOnlyContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	c := openTestCredentials(t)
	file := c.display
	dsn := fileURI(file, url.Values{"_pragma": {"busy_timeout(8000)", "BUSY_TIMEOUT=7500"}})
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		after, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("read-only credential fixture changed: %v", err)
		}
	}()
	t.Run("live", func(t *testing.T) {
		ro, err := OpenCredentialsReadOnlyContext(ctx, dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		var busy int
		if err := ro.db.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busy); err != nil || busy != 0 {
			t.Fatalf("history busy timeout: %d (%v)", busy, err)
		}
		if ro.Version() != credentialsSchemaVersion {
			t.Fatalf("schema version: %d", ro.Version())
		}
		if row, err := ro.EpisodeStart(ctx, "absent"); err != nil || row != nil {
			t.Fatalf("start lookup: %+v %v", row, err)
		}
		var journal string
		if err := ro.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil || journal != "delete" {
			t.Fatalf("credentials journal: %s %v", journal, err)
		}
	})
	t.Run("schema-cancellation", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			// A DB owned by this bubble makes the blocked connection
			// acquisition observable without a timer or SQLite busy wait.
			db, err := sql.Open("sqlite", readOnlyDSN(file, url.Values{"_pragma": {"busy_timeout(0)"}}))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			conn, err := db.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			child, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- (&Credentials{db: db, display: file}).enforceSchema(child, credOpenRead) }()
			synctest.Wait()
			cancel()
			synctest.Wait()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Errorf("schema cancellation: %v", err)
				}
			default:
				t.Error("schema query ignored its child context")
			}
		})
	})
	t.Run("rollback-lock", func(t *testing.T) {
		conn, err := c.db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.ExecContext(ctx, "BEGIN EXCLUSIVE"); err != nil {
			t.Fatal(err)
		}
		defer conn.ExecContext(ctx, "ROLLBACK")
		ro, err := OpenCredentialsReadOnlyContext(ctx, dsn)
		if ro != nil {
			ro.Close()
		}
		var sqlErr *sqlite.Error
		if ro != nil || !errors.As(err, &sqlErr) || sqlErr.Code() != 5 || ctx.Err() != nil {
			t.Fatalf("live-context schema lock must return SQLITE_BUSY without opening: %v", err)
		}
	})
}

func TestReadOnboardingEffect(t *testing.T) {
	k, o, p := claimedOnboarding(t, approval.OnboardingProfilePropose)
	t.Cleanup(func() { _ = k.w.Close(); _ = k.c.Close() })
	if _, _, err := k.c.ReadOnboardingEffect(k.ctx, "bad-id"); !errors.Is(err, ErrOperatorInput) {
		t.Fatalf("bad id: %v", err)
	}
	if eff, n, err := k.c.ReadOnboardingEffect(k.ctx, k.row.ID); err != nil || n != 0 || eff.ActionID != "" {
		t.Fatalf("pre-reserve effect: n=%d eff=%+v err=%v", n, eff, err)
	}
	if err := k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011); err != nil {
		t.Fatal(err)
	}
	k.row, _, _ = k.stored(t, 1011)
	if eff, n, err := k.c.ReadOnboardingEffect(k.ctx, k.row.ID); err != nil || n != 1 || eff.Phase != "reserved" || eff.HasStagingIno || eff.HasInstalledIno {
		t.Fatalf("reserved effect: n=%d eff=%+v err=%v", n, eff, err)
	}
	if err := k.c.StageOnboarding(k.ctx, k.cas(), o, 42, 1011); err != nil {
		t.Fatal(err)
	}
	if eff, n, err := k.c.ReadOnboardingEffect(k.ctx, k.row.ID); err != nil || n != 1 || !eff.HasStagingIno || eff.StagingIno != 42 || eff.HasInstalledIno {
		t.Fatalf("staged effect: n=%d eff=%+v err=%v", n, eff, err)
	}
	if err := k.c.ObserveOnboarding(k.ctx, k.cas(), o, approval.OnboardingFileID{Dev: 1 << 63, Ino: 42}, k.row.Artifact.V, 1012); err != nil {
		t.Fatal(err)
	}
	if eff, n, err := k.c.ReadOnboardingEffect(k.ctx, k.row.ID); err != nil || n != 1 || eff.Phase != "observed" || !eff.HasInstalledIno || eff.InstalledIno != 42 || !eff.ObservedAt.Valid || eff.ObservedAt.Int64 != 1012 {
		t.Fatalf("observed effect: n=%d eff=%+v err=%v", n, eff, err)
	}
	k.exec(t, "UPDATE onboarding_effects SET installed_ino='042'")
	if _, _, err := k.c.ReadOnboardingEffect(k.ctx, k.row.ID); !errors.Is(err, ErrOperatorConflict) {
		t.Fatalf("non-canonical inode accepted: %v", err)
	}
}
