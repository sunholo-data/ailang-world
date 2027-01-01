package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

// sessionEnv is the injectable human-act seam a session verb performs. It lets
// the mint flow, which is otherwise gated on a real controlling terminal, be
// driven from a test without a pty (AC-M1-1). The production path builds it from
// /dev/tty (D1, mirroring cmd/world-publish/tty.go).
type sessionEnv struct {
	// openTerminal opens the controlling-terminal device. A non-nil error means
	// there is no controlling terminal, and the mint verb refuses (the tty
	// fence). The returned object's reader feeds the y/N confirmation; its
	// writer carries the prompt.
	openTerminal func() (io.ReadWriteCloser, error)
	// now returns the current Unix time (seconds). Injectable for determinism.
	now func() int64
	// random fills b with cryptographically random bytes (crypto/rand in production). A request
	// path that finds it nil refuses rather than fall back (row 201 §2.2).
	random func(b []byte) error
	// after is time.After in production: the timer that bounds approve's y/N (row 201 §2.6a).
	after func(time.Duration) <-chan time.Time
	// sign is approve --sign-with's signer, signWithSSHKeygen in production (row 201 A1b §2.9):
	// the armored SSHSIG of msg by key. World never reads the private key; ssh-keygen does.
	sign func(ctx context.Context, key string, msg []byte, stderr io.Writer) ([]byte, error)
	// signDecision is approve <request-ref> --sign-with's signer, signDecisionWithSSHKeygen in
	// production (row 201 A4): the same, under the decision namespace world-decision@sunholo.
	signDecision func(ctx context.Context, key string, msg []byte, stderr io.Writer) ([]byte, error)
}

// sessionTTYFix ends every terminal refusal of the attended session verbs. It
// is cmd/world-publish's ttyFix, word for word: one fix for one fence.
const sessionTTYFix = "fix: run it yourself from a terminal window (an IDE terminal pane works); an agent cannot run this step"

// realSessionEnv is the production seam: /dev/tty and the wall clock. It is
// the ONLY place the mint path touches the terminal.
func realSessionEnv() sessionEnv {
	return sessionEnv{
		openTerminal: func() (io.ReadWriteCloser, error) {
			return os.OpenFile("/dev/tty", os.O_RDWR, 0)
		},
		now:    func() int64 { return time.Now().Unix() },
		random: func(b []byte) error { _, err := rand.Read(b); return err },
		after:  time.After,
		sign:   signWithSSHKeygen,

		signDecision: signDecisionWithSSHKeygen,
	}
}

// runSession dispatches the `session` verb family (D1 mint / D4 revoke). It is
// invoked from main.go's `case "session"` with the remaining args. Mint speaks
// directly to the store DB path (`--db`), never to a daemon HTTP endpoint
// (residual R13); revoke deletes the mapping row by credential_id hash.
func runSession(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, sessionHelp)
		return exitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "mint":
		return runSessionMint(rest, stdout, stderr, realSessionEnv())
	case "new":
		return runSessionNew(rest, stdout, stderr, realSessionEnv())
	case "list":
		return runSessionList(rest, stdout, stderr, realSessionEnv())
	case "revoke":
		return runSessionRevoke(rest, stdout, stderr)
	case "--help", "-help", "-h", "help":
		fmt.Fprint(stdout, sessionHelp)
		return exitOK
	default:
		fmt.Fprintf(stderr, "ailang-worldd session: unknown subcommand %q\n\n", sub)
		fmt.Fprint(stderr, sessionHelp)
		return exitUsage
	}
}

const sessionHelp = `usage: ailang-worldd session new <episode> [--db <path>] [--credentials-db <path>] [--workspace-root <dir>]
                 [--repo <dir>] [--preset se-tools] [--grant EFFECT=SCOPE:BUDGET]... [--budget 50]
                 [--ttl 3600] [--out <file>] [--branch <name>] [--allow-non-git]
                 [--profile <project>] [--exec-profiles-dir <dir>]
       ailang-worldd session list [--db <path>] [--credentials-db <path>] [--workspace-root <dir>] [--episode <ep>] [--json]
       ailang-worldd session revoke [--db <path>] [--credentials-db <path>] <credential_id> | --episode <ep>
       ailang-worldd session mint --db <path> [--credentials-db <path>] --episode <ep> --grant EFFECT=SCOPE:BUDGET...
                 [--ttl 3600] [--out <file>]

Session credentials live in their own credentials store (--credentials-db,
default credentials.db beside --db), never behind a daemon endpoint. new and
mint are ATTENDED (they open /dev/tty and ask y/N there). new, mint and revoke
take the credentials store's own writer lock, not the world store's, so they
work while the daemon serves; the daemon reads the credentials store per
request, so a mint or a revoke counts from the next request. list reads it
read-only. A --db that does not exist is refused, never created.
'<verb> --help' prints each one's help.
`

// credentialsDBUsage is the --credentials-db flag text every session verb shares.
const credentialsDBUsage = "session credentials store (default: credentials.db beside --db)"

// credentialsFor is the credentials store a session verb acts on: the
// --credentials-db value, or credentials.db beside the world store (row 189).
// It only resolves a path; nothing is opened or created.
func credentialsFor(db, flagValue string) (string, error) {
	path := flagValue
	if path == "" {
		var err error
		if path, err = store.DefaultCredentialsPath(db); err != nil {
			return "", err
		}
	}
	path, err := store.CanonicalPath(path)
	if err != nil {
		return "", fmt.Errorf("--credentials-db: %w", err)
	}
	same, err := store.SameDatabase(db, path)
	if err != nil {
		return "", err
	}
	if same {
		return "", fmt.Errorf("--credentials-db %s is the world store itself; session credentials need their own file", path)
	}
	return path, nil
}

// requireExistingStore refuses a --db that is not an existing regular file:
// the session verbs never create a store (row 137 item 6, row 138 §3.7,
// MUT-STORE-CREATE).
func requireExistingStore(db string) error {
	info, err := os.Stat(db)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("world store %s does not exist; refusing to create one (world-publish transitions or serve creates the store)", db)
		}
		return fmt.Errorf("world store %s: %w", db, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("world store %s is not a regular file", db)
	}
	return nil
}

// cliCredentialsLockWait is the default bounded wait for transient
// credentials.db writer-lock contention across concurrent CLI invocations
// (e.g., parallel `episode start --from-allowance`, `session revoke`,
// `allowance grant/revoke`). Sized to wait cleanly through a sibling
// `episode start`'s git worktree checkout while remaining well inside
// sessionNewBudget. Overridable in tests.
var cliCredentialsLockWait = 25 * time.Second

// credentialsLockWait returns the bounded wait budget for acquiring
// credentials.db's writer lock under ctx. When ctx carries a tight deadline,
// it reserves a small headroom for the write itself so an uncontended timeout
// still returns *store.WriterAlreadyActive instead of context.DeadlineExceeded.
func credentialsLockWait(ctx context.Context) time.Duration {
	wait := cliCredentialsLockWait
	if wait <= 0 {
		return 0
	}
	if deadline, ok := ctx.Deadline(); ok {
		const writeHeadroom = 500 * time.Millisecond
		if rem := time.Until(deadline) - writeHeadroom; rem < wait {
			if rem <= 0 {
				return 0
			}
			wait = rem
		}
	}
	return wait
}

// openCredentialsForSession opens the credentials store for writing. It takes
// the CREDENTIALS store's writer lock, which no daemon ever holds, so it works
// while one serves. The single exception is a schema-4 world store whose
// credentials have not moved yet: they move first (store.MigrateCredentials),
// once, which needs the world store's lock and says so if a daemon of an
// older build holds it.
func openCredentialsForSession(ctx context.Context, db, creds string) (*store.Credentials, error) {
	if _, err := store.MigrateCredentials(ctx, db, creds); err != nil {
		return nil, err
	}
	st, err := store.OpenCredentialsWithWait(ctx, creds, credentialsLockWait(ctx))
	if err != nil {
		if store.IsWriterAlreadyActive(err) {
			return nil, fmt.Errorf("%w — another session new/mint/revoke is writing this credentials store; let it finish and run this again", err)
		}
		return nil, err
	}
	return st, nil
}

// multiFlag is a repeatable string flag value (used by the repeatable --grant).
type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

// runSessionMint implements `session mint --episode <id> [--grant
// EFFECT=SCOPE:BUDGET]... [--ttl 3600] [--out <path>]`. It is tty-fenced (D1):
// it refuses when there is no controlling terminal, and asks a one-line y/N
// confirmation read from that terminal before minting. The raw 64-hex token
// prints/writes EXACTLY ONCE (stdout or `--out` at mode 0600) and is never
// logged; the credential_id hash is emitted separately as a diagnostic so the
// operator can revoke later.
//
// env is injected so the fence and confirmation can be driven in a test; run()
// always passes realSessionEnv().
func runSessionMint(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	fs := flag.NewFlagSet("ailang-worldd session mint", flag.ContinueOnError)
	fs.SetOutput(stderr)
	episode := fs.String("episode", "", "episode the session binds to (required)")
	var grantSpecs multiFlag
	fs.Var(&grantSpecs, "grant", "EFFECT=SCOPE:BUDGET, repeatable, at least one")
	ttl := fs.Int64("ttl", 3600, "lifetime in whole seconds")
	outPath := fs.String("out", "", "write the credential ONCE to <path> at mode 0600 (default: print to stdout exactly once)")
	// `--db` default is "" — matching serve --db exactly (serve's --db is
	// required, so an empty value is refused below). A literal path default
	// would invent a store serve does not define; a credential mint must never
	// silently target a surprise store.
	dbPath := fs.String("db", "", "world store database (required)")
	credsDB := fs.String("credentials-db", "", credentialsDBUsage)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, sessionHelp)
			return exitOK
		}
		return exitUsage
	}
	if extra := fs.Args(); len(extra) > 0 {
		fmt.Fprintf(stderr, "ailang-worldd session mint: unexpected argument %q\n", extra[0])
		return exitUsage
	}
	if *episode == "" {
		fmt.Fprintln(stderr, "ailang-worldd session mint: --episode is required")
		return exitUsage
	}
	if *dbPath == "" {
		fmt.Fprintln(stderr, "ailang-worldd session mint: --db is required (matching serve --db)")
		return exitUsage
	}
	if len(grantSpecs) == 0 {
		fmt.Fprintln(stderr, "ailang-worldd session mint: at least one --grant EFFECT=SCOPE:BUDGET is required")
		return exitUsage
	}
	grants, err := parseGrants(grantSpecs)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session mint: %v\n", err)
		return exitUsage
	}
	if *ttl < 0 {
		fmt.Fprintf(stderr, "ailang-worldd session mint: --ttl must be non-negative, got %d\n", *ttl)
		return exitUsage
	}
	if err := requireExistingStore(*dbPath); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session mint: %v\n", err)
		return exitUsage
	}
	credPath, err := credentialsFor(*dbPath, *credsDB)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session mint: %v\n", err)
		return exitUsage
	}

	// TTY FENCE (D1): mint is one human act. A process with no controlling
	// terminal (a pasted/redirected drive) collapses "one human act" into
	// "whoever runs the script gets a minted session credential", so it refuses.
	term, err := env.openTerminal()
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session mint: refusing: no controlling terminal (%v); "+
			"minting a session credential requires one human act at a terminal. %s\n", err, sessionTTYFix)
		return exitUsage
	}
	defer func() { _ = term.Close() }()

	// Legacy session mint accepts opaque episode IDs. Operator admission
	// rejects them, and only admitted IDs are safe as sidecar components.
	if workspaceEpisodePattern.MatchString(*episode) {
		lock, err := terminalEpisodeLock(credPath, *episode, nil)
		if err != nil {
			fmt.Fprintf(stderr, "ailang-worldd session mint: %v\n", err)
			return exitUsage
		}
		defer lock.Close()
	}

	now := env.now()
	// Each CLI-minted grant expires WITH the session (row 134 break 1): the
	// broker's liveness rule is now < ExpiresAt in Unix seconds, so a grant left
	// at ExpiresAt 0 is denied:expired from the moment it is minted. The session
	// row's own expiry is now + ttl (authority.Mint), and the grant takes the
	// same instant — never 0, never later than the session.
	for i := range grants {
		grants[i].ExpiresAt = now + *ttl
	}
	fmt.Fprintf(term, "Confirm mint for episode %s (%d grant(s), expiry +%ds) with a session credential? [y/N] ",
		*episode, len(grants), *ttl)
	if !isYes(readTermLine(term)) {
		fmt.Fprintln(stderr, "ailang-worldd session mint: aborted (not confirmed). fix: run it again and type y at the prompt")
		return exitUsage
	}

	// The 3 s budget starts after the y/N: it bounds the one-time move (if
	// any), the credentials writer lock and the mint, never the human.
	mintCtx, cancelMint := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelMint()
	st, err := openCredentialsForSession(mintCtx, *dbPath, credPath)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session mint: cannot open the credentials store %q: %v\n", credPath, err)
		return exitFatal
	}
	defer func() { _ = st.Close() }()

	// stdout mode: Mint writes the raw token to stdout exactly once.
	// --out mode: out=nil, we write the token to the file ourselves at 0600.
	var out io.Writer
	if *outPath == "" {
		out = stdout
	}
	rawToken, credentialID, row, err := authority.Mint(mintCtx, st, *episode, grants, *ttl, now, out)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session mint: %v\n", err)
		return exitFatal
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(rawToken), 0o600); err != nil {
			fmt.Fprintf(stderr, "ailang-worldd session mint: write credential to %s: %v\n", *outPath, err)
			return exitFatal
		}
		// One-line confirmation, never the credential (D1/F8).
		fmt.Fprintf(stdout, "minted session credential for episode %s: %d grant(s), expires epoch %d, written to %s\n",
			*episode, len(grants), row.ExpiresAt, *outPath)
	} else {
		// The raw token was printed to stdout exactly once by Mint; end the line.
		io.WriteString(stdout, "\n")
	}

	// The stored credential_id (the hash), never the raw token, is the
	// operator-facing diagnostic the revoke verb consumes. D3/F9: only the hash
	// leaves the mint path.
	fmt.Fprintf(stderr, "ailang-worldd session mint: credential_id=%s (episode %s, %d grant(s), expires %d)\n",
		credentialID, *episode, len(grants), row.ExpiresAt)
	return exitOK
}

const sessionRevokeHelp = `usage: ailang-worldd session revoke [--db <path>] <credential_id>
       ailang-worldd session revoke [--db <path>] --episode <ep>

Deletes a session credential's row, so the next request with its token is an
unknown credential. <credential_id> is the 64-hex hash session mint/new print
to stderr (and session list shows) — never the token itself. --episode
revokes every credential of that episode. Flags and the id may come in either
order. An id (or episode) with no credential in the store is refused (exit 1),
and so is a --db that does not exist (it is never created). It writes the
credentials store (--credentials-db, default credentials.db beside --db)
under that store's own lock, so it works while the daemon serves, and the
daemon refuses the revoked token from its next request.
`

// runSessionRevoke implements `session revoke <credential_id-hash>` (D4): it
// DELETEs the mapping row so the next resolve of that credential is an UNKNOWN
// credential. No terminal fence is required — revocation is an ordinary
// operator command, not a one-human-act mint.
//
// Row 137 item 5 / row 138 §3.7: flags and the id parse in either order; an
// id with no row is REFUSED with exit 1 (authority.Revoke is deliberately a
// no-op on an absent row, so the CLI checks first, under the same writer lock
// — MUT-REVOKE-UNKNOWN-OK); a missing --db is refused, never created
// (MUT-STORE-CREATE); --episode revokes every credential of one episode.
func runSessionRevoke(args []string, stdout, stderr io.Writer) int {
	revokeCtx, cancelRevoke := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelRevoke()
	return sessionRevokeWithLock(revokeCtx, args, stdout, stderr, terminalEpisodeLock)
}

func sessionRevokeWithLock(revokeCtx context.Context, args []string, stdout, stderr io.Writer, acquire func(string, string, *os.File) (*os.File, error)) int {
	fs := flag.NewFlagSet("ailang-worldd session revoke", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	dbPath := fs.String("db", "", "world store database (required)")
	credsDB := fs.String("credentials-db", "", credentialsDBUsage)
	episode := fs.String("episode", "", "revoke every credential of this episode")
	rest, err := verbs.ParseInterleaved(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, sessionRevokeHelp)
			return exitOK
		}
		fmt.Fprint(stderr, sessionRevokeHelp)
		return exitUsage
	}
	if len(rest) > 1 || (len(rest) == 1) == (*episode != "") {
		fmt.Fprintln(stderr, "ailang-worldd session revoke: usage: session revoke [--db <path>] <credential_id-hash> | --episode <ep>")
		return exitUsage
	}
	if *dbPath == "" {
		fmt.Fprintln(stderr, "ailang-worldd session revoke: --db is required (matching serve --db)")
		return exitUsage
	}
	credID := ""
	if len(rest) == 1 {
		credID = rest[0]
		if !isHex64(credID) {
			fmt.Fprintf(stderr, "ailang-worldd session revoke: %q is not a 64-hex credential_id hash\n", credID)
			return exitUsage
		}
	}
	if err := requireExistingStore(*dbPath); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
		return exitUsage
	}
	credPath, err := credentialsFor(*dbPath, *credsDB)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
		return exitUsage
	}

	target := *episode
	var reviewed store.SessionRow
	missing := func() int {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: refusing: no session credential %s in %s "+
			"(already revoked, or minted in another store); nothing was revoked\n", credID, credPath)
		return exitUsage
	}
	if target == "" {
		var ok bool
		reviewed, ok, err = readSessionRevokeTarget(revokeCtx, *dbPath, credPath, credID)
		if err != nil {
			fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
			return exitFatal
		}
		if !ok {
			return missing()
		}
		target = reviewed.EpisodeID
	}
	if !verbs.EpisodeIDPattern.MatchString(target) {
		// Unmanaged legacy IDs may include path separators. Encode the exact
		// value in a disjoint lock namespace without changing the lookup ID.
		target = fmt.Sprintf("-%x", sha256.Sum256([]byte(target)))
	}
	lock, err := acquire(credPath, target, nil)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
		return exitUsage
	}
	defer lock.Close()
	st, err := openCredentialsForSession(revokeCtx, *dbPath, credPath)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: cannot open the credentials store %q: %v\n", credPath, err)
		return exitFatal
	}
	defer st.Close()

	if *episode != "" {
		if err := revokeEpisodeCredentials(revokeCtx, st, *episode, stdout); err != nil {
			fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
			if errors.Is(err, errNoEpisodeCredential) {
				return exitUsage
			}
			return exitFatal
		}
		return exitOK
	}
	current, ok, err := st.ResolveSession(revokeCtx, credID)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
		return exitFatal
	}
	if !ok {
		return missing()
	}
	if current != reviewed {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: %v: session changed during revoke\n", store.ErrOperatorConflict)
		return exitUsage
	}
	if err := authority.Revoke(revokeCtx, st, credID); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd session revoke: %v\n", err)
		return exitFatal
	}
	fmt.Fprintf(stdout, "revoked session credential %s\n", credID)
	return exitOK
}

func readSessionRevokeTarget(ctx context.Context, world, credentials, id string) (store.SessionRow, bool, error) {
	version, err := store.WorldSchemaVersion(world)
	if err != nil {
		return store.SessionRow{}, false, err
	}
	if version == store.PreSplitSchemaVersion {
		return store.ResolveLegacySession(ctx, world, id)
	}
	if _, err := os.Stat(credentials); errors.Is(err, os.ErrNotExist) {
		return store.SessionRow{}, false, nil
	}
	db, err := store.OpenCredentialsReadOnly(runnerDB(credentials))
	if err != nil {
		return store.SessionRow{}, false, err
	}
	defer db.Close()
	return db.ResolveSession(ctx, id)
}

// parseGrants converts the repeatable --grant EFFECT=SCOPE:BUDGET specs into
// []broker.Capability, preserving order.
func parseGrants(specs []string) ([]broker.Capability, error) {
	grants := make([]broker.Capability, 0, len(specs))
	for _, spec := range specs {
		c, err := parseGrant(spec)
		if err != nil {
			return nil, err
		}
		// S1 recognizes the syntax while issuance remains staged for S2.
		if broker.IsReservedGrantScope(c.Scope) {
			return nil, fmt.Errorf("invalid --grant %q: reserved scope cannot be issued", spec)
		}
		grants = append(grants, c)
	}
	return grants, nil
}

// parseGrant parses one "EFFECT=SCOPE:BUDGET" grant (D1 unified form), e.g.
// "fs.read=/tmp/b:1". The budget is the last ':'-separated segment so a scope
// containing ':' is tolerated; the first '=' separates EFFECT.
func parseGrant(spec string) (broker.Capability, error) {
	eq := strings.Index(spec, "=")
	if eq < 0 || eq == len(spec)-1 {
		return broker.Capability{}, fmt.Errorf("invalid --grant %q: want EFFECT=SCOPE:BUDGET", spec)
	}
	effect, rest := spec[:eq], spec[eq+1:]
	colon := strings.LastIndex(rest, ":")
	if colon < 0 || colon == len(rest)-1 {
		return broker.Capability{}, fmt.Errorf("invalid --grant %q: want EFFECT=SCOPE:BUDGET", spec)
	}
	scope, budgetText := rest[:colon], rest[colon+1:]
	if effect == "" || scope == "" {
		return broker.Capability{}, fmt.Errorf("invalid --grant %q: EFFECT and SCOPE must be non-empty", spec)
	}
	budget, err := strconv.ParseInt(budgetText, 10, 64)
	if err != nil {
		return broker.Capability{}, fmt.Errorf("invalid --grant %q: budget %q is not an integer", spec, budgetText)
	}
	if budget < 0 {
		return broker.Capability{}, fmt.Errorf("invalid --grant %q: budget must be non-negative", spec)
	}
	if err := broker.ValidateGrantScope(effect, scope); err != nil {
		return broker.Capability{}, fmt.Errorf("invalid --grant %q: %w", spec, err)
	}
	return broker.Capability{Effect: effect, Scope: scope, Budget: budget}, nil
}

// readTermLine reads one line from the controlling terminal (the y/N answer).
func readTermLine(r io.Reader) string {
	line, _ := bufio.NewReader(r).ReadString('\n')
	return strings.TrimSpace(line)
}

// readTermLineWithin is readTermLine bounded by d: the read runs in a goroutine that sends to a
// buffered channel of size 1, and the first of the line and after(d) wins; ok is false on timeout.
// It is only safe for one-shot CLI entrypoints that exit the process on return: a timed-out read
// leaves its goroutine blocked on the terminal until the process exits (row 201 §2.6a [r3]).
func readTermLineWithin(r io.Reader, d time.Duration, after func(time.Duration) <-chan time.Time) (string, bool) {
	ch := make(chan string, 1)
	go func() { ch <- readTermLine(r) }()
	select {
	case line := <-ch:
		return line, true
	case <-after(d):
		return "", false
	}
}

// isYes reports whether a confirmation answer is affirmative (y/yes).
func isYes(answer string) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	default:
		return false
	}
}

// isHex64 reports whether s is exactly 64 hex characters.
func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

var errNoEpisodeCredential = errors.New("episode has no session credential")

// revokeEpisodeCredentials shares episode-wide revoke without creating a new
// context root. Finish calls it only after the finish record lands.
func revokeEpisodeCredentials(ctx context.Context, st *store.Credentials, episode string, stdout io.Writer) error {
	rows, err := st.ListSessions(ctx, episode, store.MaxListSessions)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("refusing: episode %s has no session credential: %w", episode, errNoEpisodeCredential)
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.CredentialID)
	}
	return revokeSessionIDs(ctx, st, episode, ids, stdout, false)
}

func revokeSessionIDs(ctx context.Context, st *store.Credentials, episode string, ids []string, stdout io.Writer, verify bool) error {
	if verify {
		var present []string
		for _, id := range ids {
			row, found, err := st.ResolveSession(ctx, id)
			if err != nil {
				return err
			}
			if found {
				if row.EpisodeID != episode {
					return store.ErrOperatorConflict
				}
				present = append(present, id)
			}
		}
		ids = present
	}
	for _, id := range ids {
		if err := authority.Revoke(ctx, st, id); err != nil {
			return err
		}
		if verify {
			if _, found, err := st.ResolveSession(ctx, id); err != nil || found {
				return fmt.Errorf("%w: credential revocation unproven: %v", store.ErrOperatorConflict, err)
			}
		}
		fmt.Fprintf(stdout, "revoked session credential %s\n", id)
	}
	return nil
}
