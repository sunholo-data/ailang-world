// Package daemon implements the `ailang-worldd` local daemon's HTTP transport
// shell (w-worldd-m2, Decisions 1, 4, 5 and 7).
//
// The daemon contains NO semantics. Every request terminates in an existing M1
// host call (host/store, host/archive, host/registry, host/hashref) or in a
// pure predicate already frozen and Z3-proven in AILANG
// (design_docs/sketches/worlddapi.ail). Decision 1's S3 answer: this is the
// OS-process boundary that future AILANG packages are served *through*, which
// is precisely the thing that cannot itself be a package.
//
// Three structural properties are load-bearing and are each proved by a test in
// daemon_test.go rather than asserted in prose:
//
//   - LOCAL-FIRST IS STRUCTURAL (Decision 4). Startup validates the bind host
//     with isLoopbackHost, a byte-for-byte mirror of the Z3-proven predicate in
//     the sketch, and REFUSES to start otherwise. M2 ships no override flag.
//
//   - EVERY WAIT AND ALLOCATION IS BOUNDED (Decision 7). The named constant
//     block below is the single source of the daemon's bounds: all four
//     http.Server timeouts are set at construction (a zero value is a test
//     failure, not a default), the commit body cap mirrors the Z3-proven
//     withinCommitBytes bound, the client deadline bounds every CLI call, and
//     the shutdown drain is deadline-bounded then hard-closed — never
//     unbounded.
//
//   - WRITER AUTHORITY IS FAIL-CLOSED (Decision 2, ratified arm A). The daemon
//     takes its write handle through store.Open, which acquires the non-waiting
//     cross-process writer lock. A second serve on the same database fails
//     immediately with *store.WriterAlreadyActive, surfaced here as a fatal
//     structured StartupError.
//
// Scope boundary: M2.B serves exactly the frozen worldd-native /v1/* route
// table (see the sketch's routes()). CLI client verbs beyond health/head belong
// to M2.C. There is no effect broker, no capability/budget authority and no
// MCP/A2A projection here — those are clause-3 and clause-6 respectively.
package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang/serveapi/protocol"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/capsule"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/container"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/githubapp"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/procbound"
	"github.com/sunholo-data/ailang-world/host/projection"
	"github.com/sunholo-data/ailang-world/host/registry"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/taskbridge"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

// Version is the daemon's own release string, reported by GET /v1/health. It
// versions the transport shell, not the world semantics (those are versioned by
// the epoch registry and by the archived interpreter's HashRef).
const Version = "0.1.0"

// ---------------------------------------------------------------------------
// Decision 7 — Bounded Waits & Allocations (Standing Rule 6)
// ---------------------------------------------------------------------------
//
// design_docs/planned/w-worldd-m2.md, "Decision 7 — Bounded Waits &
// Allocations": loopback exposure is a trust statement, not a resource-safety
// statement. A trusted operator can still wedge an unbounded server with one
// hung connection or one giant payload, and the daemon is designed to run
// unattended for days. Therefore EVERY wait and EVERY request-driven allocation
// in the daemon is bounded by one of the named constants below — no unbounded
// http.Server, no unbounded client call, no unbounded drain, no uncapped body
// read.
//
// TestBoundedWaitsAndBodyLimit is the non-vacuity gate on this block: it asserts
// the constructed server's four timeout fields EQUAL these constants and are
// non-zero, and that maxCommitBytes equals the Z3-proven sketch bound.
const (
	// readHeaderTimeout bounds http.Server.ReadHeaderTimeout (D7 table: 5 s) —
	// slow-header connections cannot hold a server goroutine indefinitely.
	readHeaderTimeout = 5 * time.Second

	// readTimeout bounds http.Server.ReadTimeout (D7 table: 30 s) — the full
	// request read, including POST /v1/commit bodies (M2.B).
	readTimeout = 30 * time.Second

	// writeTimeout bounds http.Server.WriteTimeout (D7 table: 30 s) — the
	// response write, including the ?payload=true object reads (M2.B).
	writeTimeout   = 30 * time.Second
	invokeDeadline = 20 * time.Second

	// idleTimeout bounds http.Server.IdleTimeout (D7 table: 120 s) — the
	// keep-alive connection lifetime.
	idleTimeout = 120 * time.Second

	// maxCommitBytes bounds http.MaxBytesReader on every body-reading route
	// (D7 table: 8 MiB; in v1 that is POST /v1/commit alone, added in M2.B;
	// oversized -> 413 PayloadTooLarge).
	//
	// This bound is NOT a tunable Go constant: it is frozen semantically by the
	// Z3-proven withinCommitBytes in design_docs/sketches/worlddapi.ail —
	//
	//	ensures { result == (n >= 0 && n <= 8388608) }
	//
	// verified on the pinned AILANG v0.30.0. TestBoundedWaitsAndBodyLimit part
	// (c) asserts the equality so the Go constant and the proven bound cannot
	// drift silently. Raising it is a doc + sketch change, not a tweak.
	maxCommitBytes = 8388608

	// defaultClientTimeout bounds context.WithTimeout on EVERY CLI REST client
	// call (D7 table: 30 s), so no client call can hang past the deadline.
	// Exported to cmd/ailang-worldd as DefaultClientTimeout.
	defaultClientTimeout = 30 * time.Second

	// shutdownTimeout bounds http.Server.Shutdown (D7 table: 10 s). On expiry
	// the daemon hard-Closes and reports a non-nil error: an incomplete drain is
	// REPORTED, never waited out forever.
	shutdownTimeout = 10 * time.Second

	// readDeadline bounds the ELAPSED TIME of every store read a GET handler
	// performs (D7 addendum, w-daemon-read-cancellation). The four http.Server
	// timeouts above bound the transport; none of them bounds the wait that
	// happens BELOW the transport, inside database/sql. This constant does,
	// EXCEPT for a read blocked on a SQLite lock: SQLite's busy-retry sleep does
	// not stop on the driver's interrupt, so busy_timeout bounds that wait
	// instead. New only validates that the store's CONFIGURED busy_timeout is
	// below this value (checkReadOrdering) — configuration validation, not
	// deadline enforcement (w-daemon-lock-wait-not-deadline-bound).
	//
	// It must stay well below writeTimeout: the 503 must be writable inside the
	// connection's remaining write window. At 10 s against a 30 s writeTimeout,
	// a read that consumes the whole deadline still leaves 20 s to write the
	// error. TestBoundedWaitsAndBodyLimit pins the literal.
	readDeadline = 10 * time.Second

	// commitBudget bounds POST /v1/commit's store work: connection acquisition
	// and every statement up to the cancellation cutoff (row 23 bound table B6,
	// ratified D-WORLD-40: busy_timeout + 1 s). Expiry before the cutoff is 503
	// Timeout (not committed); after it, 503 CommitUncertain (reconcile).
	commitBudget = 3 * time.Second

	// credentialBudget bounds the session middleware's credential lookup
	// (row 23 bound table B4, ratified D-WORLD-40). Expiry is 503 Timeout,
	// never 401: a timeout is not an authentication failure.
	credentialBudget = 3 * time.Second
)

// Operational defaults (Decision 4 / Decision 5). Exported because
// cmd/ailang-worldd's flag defaults must be the same values the daemon
// validates against.
const (
	// DefaultBindHost is the default listen host: loopback, per Decision 4.
	DefaultBindHost = "127.0.0.1"
	// DefaultBindPort is the daemon's operational default port.
	DefaultBindPort = 7644
	// DefaultBind is the default `serve --bind` value.
	DefaultBind = "127.0.0.1:7644"
	// DefaultAddr is the default `--addr` client base URL (Decision 5).
	DefaultAddr = "http://127.0.0.1:7644"
	// DefaultClientTimeout is the exported view of the D7 client deadline for
	// the CLI client in cmd/ailang-worldd. Kept as one constant so the CLI
	// cannot invent a second, unbounded deadline.
	DefaultClientTimeout = defaultClientTimeout
)

// ListenAnnouncePrefix is the STABLE stdout prefix of the listen announcement
// written by Run once the socket is bound. It is a committed interface: M2.C's
// end-to-end test starts the daemon with `--bind 127.0.0.1:0` and recovers the
// kernel-assigned port by trimming this prefix. Changing it breaks that test.
const ListenAnnouncePrefix = "ailang-worldd listening on "

const (
	integrityScanPageSize   = 64
	integrityScanRowBudget  = 20000
	integrityScanTimeBudget = 2 * time.Second
)

// unpinnedRelease is the epoch-registry candidate recorded when serve is started
// WITHOUT --ailang-bin, i.e. when there is no archived interpreter to nominate.
//
// Honest consequence, stated rather than hidden: epoch-1 revisions are
// content-addressed, so a database bootstrapped with an archived interpreter and
// one bootstrapped unpinned are genuinely DIFFERENT revisions. Starting the same
// database both ways is a real registry divergence and is reported as a fatal
// structured StartupError by registry.Bootstrap — never silently rewritten.
const unpinnedRelease = "unpinned"

// isLoopbackHost reports whether host is a loopback bind target.
//
// This mirrors EXACTLY the frozen, Z3-proven predicate of the same name in
// design_docs/sketches/worlddapi.ail:
//
//	ensures { result == (host == "127.0.0.1" || host == "::1" || host == "localhost") }
//
// The sketch's own test vectors ("127.0.0.1" -> true, "::1" -> true,
// "0.0.0.0" -> false, "example.com" -> false) are replayed in
// TestIsLoopbackHostMirrorsSketchPredicate, so the Go mirror and the proven
// predicate cannot drift. Decision 4: a host failing this predicate REFUSES
// startup and M2 ships no override flag, which makes local-first structural
// rather than advisory.
func isLoopbackHost(host string) bool {
	return host == "127.0.0.1" || host == "::1" || host == "localhost"
}

// Config is the resolved `ailang-worldd serve` configuration. It mirrors the
// sketch's DaemonConfig plus the optional interpreter to archive at startup.
type Config struct {
	SurfaceDraftCatalog json.RawMessage // opt-in preset snapshot for the read-only composer
	// DBPath is the world store database. The daemon takes SOLE writer
	// authority over it for the lifetime of the process (Decision 2).
	DBPath string
	// CredentialsPath (`--credentials-db`, row 189) is the session credentials
	// store; "" means store.DefaultCredentialsPath(DBPath), credentials.db
	// beside the world store. The daemon NEVER holds its writer lock: it
	// resolves each request through a fresh read-only handle, so `session
	// new/mint/revoke` work at the terminal while it serves.
	CredentialsPath string
	// BindHost must satisfy isLoopbackHost (Decision 4).
	BindHost string
	// BindPort is the TCP port; 0 asks the kernel for an ephemeral port, whose
	// resolved value is announced on stdout (see ListenAnnouncePrefix).
	BindPort int
	// AilangBin, when non-empty, is the interpreter archived at startup
	// (Decision 6 pinning) and reported by GET /v1/health.
	AilangBin string
	// WorkbenchStill suppresses only the workbench live.js script for static
	// captures of recorded history. False preserves the default live page.
	WorkbenchStill bool
	// WorkspaceRoot (`--workspace-root`, row 134 D-SE-4 A) is the directory
	// whose child <root>/<episode> is that episode's worktree. It must be a
	// directory that contains none of the daemon's state (store, archive,
	// rendered policies, tool cache) — startup refuses otherwise (AC4.5).
	WorkspaceRoot string
	// ToolAilangBin (`--tool-ailang-bin`, D-SE-1 A) is the AILANG binary the
	// workspace tools run. It is archived and hash-verified like AilangBin
	// (independent of the compiler pin) and must be ToolBinaryRelease. The
	// workspace tools are served only when WorkspaceRoot is also set.
	ToolAilangBin string
	// ExamplesDir (`--examples-dir`, row 134 break-3 fix) is the AILANG examples
	// corpus examples-search reads, passed to the tool as AILANG_EXAMPLES. The
	// corpus was not built into the v0.51.0 tool binary (V65); v0.52.1 embeds
	// one, but World serves only the operator's corpus. It must be a directory
	// outside WorkspaceRoot — startup refuses otherwise. Empty means no corpus:
	// examples-search answers NoExamplesCorpusRefusal. (The CLI defaults it to
	// the operator's ~/.ailang/examples when that exists.)
	ExamplesDir string
	// SkillsDir opts into the operator knowledge corpus, outside WorkspaceRoot.
	SkillsDir string
	// SurfaceIndex is the optional generated index, outside WorkspaceRoot.
	// It may appear after startup and is read anew on each request.
	SurfaceIndex string
	// SurfaceFollow enrolls read-only sources; mutually exclusive with SurfaceIndex.
	SurfaceFollow string
	// SurfaceOrigins (`--surface-origin`, repeatable; row 201 A3) are the origins, beside
	// loopback and the enrolled passkeys' origins, at which the approval routes answer and accept
	// a POST (design §2.3 [r1]). Each is A2's ceremony origin; startup refuses any other.
	SurfaceOrigins []string
	// RunAllowCaps, RunNetAllow and RunNetAllowHTTP (`--run-allow-caps`,
	// `--run-net-allow`, `--run-net-allow-http`; row 135 §4.3/§4.6) are the
	// operator's ailang-run allowlist: the extra capabilities (Declassify,
	// Env, Net) a run may request, and the port-qualified loopback literals a
	// Net run may reach. Empty admits only row 134's IO/FS runs. Startup
	// refuses an invalid allowlist, one set without the workspace tools, and
	// one whose rendered variant AILANG's own policy summary refuses.
	RunAllowCaps    []string
	RunNetAllow     []string
	RunNetAllowHTTP bool
	// ExecProfiles, ExecEpisodeProjects, ExecSandbox, ExecNode and
	// ExecMaxOutputBytes are the `--exec-*` flags (row 140 §4.6): operator
	// exec profiles, the episode->project map, the pinned srt install, the
	// node that runs it ("" = node on PATH) and the per-stream output kill
	// (0 = 64 MiB). Startup refuses an exec flag without the workspace tools
	// and any §4.3/§4.6 violation, and runs the startup probe for every
	// profile; with no profile, workspace-exec refuses every call.
	ExecProfiles []string
	// ExecProfilesDir (`--exec-profiles-dir`, row 189 M2) is a directory of
	// <project>.json profiles, loaded at startup beside any --exec-profile;
	// *.proposed.json is skipped. A directory profile that fails to load or
	// probe is left out — named on the error log and in /v1/health — while
	// every other profile serves; the --exec-profile flags keep their
	// all-or-nothing rule.
	ExecProfilesDir string
	// PresetsDir (row 269) is a read-only directory of <name>.json launch
	// presets surfaced on GET /surface/presets.json; World never writes here.
	PresetsDir string
	// AppsDir (row 274 M1) is the read-only local app catalog of <name>.json manifests
	// surfaced on GET /surface/apps.json; World never writes here.
	AppsDir string
	// ConnectorsDir (row 277 M1c) is the optional operator directory of
	// world/connector/v1 JSON configs projected onto /mcp/ for sessions holding
	// Mcp.Call grants.
	ConnectorsDir         string
	ExecEpisodeProjects   []string
	ExecSandbox           string
	ExecNode              string
	ExecMaxOutputBytes    int64
	ExecLongMaxMS         int
	ExecLongMaxConcurrent int
	// EphemeralContainer (`--ephemeral-container`, w-ple M1) enables single-episode
	// container mode and gates `--exec-sandbox=outer-container`. Refused before
	// opening any DB unless host/container.CheckRuntimeGate passes.
	EphemeralContainer bool
	// TaskBridgeWS (`--taskbridge-ws`, w-ple M2) binds a PLE taskbridge endpoint
	// (ws://127.0.0.1:PORT[/path] or unix:///tmp/...) for split-container runs.
	// Strictly refused before opening any DB unless EphemeralContainer is true.
	TaskBridgeWS string
	// TaskBridgeMCPPorts (`--taskbridge-mcp-ports`, w-ple M2) is the explicit
	// allowlist of localhost ports in the remote task container that Task.HTTP
	// may reach over TaskBridgeWS. Refused unless EphemeralContainer && TaskBridgeWS.
	TaskBridgeMCPPorts []int
	// WorkspaceModuleRoot and WorkspaceEpisodeModuleRoots
	// (`--workspace-module-root REL`, `--workspace-episode-module-root EP=REL`;
	// row 141 M1) make <workspace-root>/<episode>/REL the AILANG sandbox and
	// module root instead of the worktree itself. REL is clean and relative
	// (the exec profile's path grammar); the episode override beats the
	// default. Both need WorkspaceRoot; a REL that is not an existing real
	// directory refuses that episode's tools (R8), never creates it.
	WorkspaceModuleRoot         string
	WorkspaceEpisodeModuleRoots []string
	// WorkspacePackageCache (`--workspace-package-cache DIR`; row 141 M2) is
	// a read-only operator snapshot of registry packages, linked as every
	// episode's package cache. It must lie outside WorkspaceRoot and the state
	// directory and hold no symlink and nothing writable; startup refuses
	// otherwise, and as uid 0. Needs WorkspaceRoot.
	WorkspacePackageCache string
	// ProofKeyFile (`--proof-key-file`, row 105 D6) is an operator file holding
	// exactly 32 bytes: the MAC key the workbench grade validator authenticates
	// stored proof envelopes under. Empty leaves the daemon unconfigured: every
	// object page renders objectGradeUnavailableReason and reads no evidence.
	// Setting it needs AilangBin and at least one ProofRequiredIdentities entry;
	// startup refuses every half-configuration. The key is never logged.
	ProofKeyFile string
	// ProofRequiredIdentities (`--proof-required-identity`, repeatable) are the
	// identities every validated proof must verify. Refused without ProofKeyFile.
	ProofRequiredIdentities []string
	// GitHubAppConfigPath (`--github-app-config`) points at an optional
	// world/github-app/v1 JSON config used to mint short-lived, single-repo
	// GitHub App installation tokens for scheduler delivery. Empty defaults to
	// github-app.json beside DBPath (lazily loaded when present).
	GitHubAppConfigPath string

	// ErrorLog receives the operator-facing detail of every sanitized 500: one
	// line per error, carrying the route and the VERBATIM store error that the
	// response body no longer echoes (Decision: sanitize-vs-expose).
	//
	// nil means os.Stderr — resolved ONCE in New, never at each write, so the
	// wiring is a constructed field a test can both assert on and replace. The
	// party entitled to the daemon's internals is the process owner, who owns
	// stderr; a loopback HTTP client is not that party.
	//
	// It is deliberately NOT the announce writer. ListenAnnouncePrefix is a
	// one-line protocol whose consumers read exactly one line, and extra lines
	// on that stream were measured deadlocking Run against an io.Pipe.
	ErrorLog io.Writer

	// ApprovalClock supplies Unix seconds to the approval routes. Nil uses the system clock.
	ApprovalClock func() int64

	// templateRebuildGate is a test seam (row 153 AC3.7): when non-nil, the
	// background template rebuild awaits a receive on it before each rebuild.
	// Production leaves it nil.
	templateRebuildGate <-chan struct{}
}

// Startup stages, used as the Stage field of StartupError so an operator (and a
// test) can tell WHICH lifecycle step refused rather than reading prose.
const (
	StageBindPolicy = "bind-policy"
	StageConfig     = "config"
	StageStoreOpen  = "store-open"
	StageArchive    = "archive"
	StageRegistry   = "registry-bootstrap"
	StageListen     = "listen"
)

// ErrNonLoopbackBind is the named sentinel for a refused non-loopback bind. It
// is what makes Decision 4's refusal assertable (errors.Is) instead of a string
// match on a message.
var ErrNonLoopbackBind = errors.New("daemon: bind host is not loopback")

// ErrUnorderedTimeouts is the named sentinel for a store whose CONFIGURED SQLite
// lock-retry window (busy_timeout) is not numerically below the CONFIGURED read
// deadline. This is configuration validation only: the deadline does not govern
// a read blocked on a lock, and a window below the deadline does not guarantee
// such a read completes before it (SQLite's retry granularity can exceed the
// gap). Real deadline enforcement is deferred.
var ErrUnorderedTimeouts = errors.New("daemon: store busy_timeout is not below the read deadline")

// checkReadOrdering refuses a configured lock-retry window at or above the
// configured read deadline. A window <= 0 disables SQLite's busy handler (a
// lock conflict fails immediately) and is accepted.
func checkReadOrdering(window, deadline time.Duration) error {
	if window >= deadline {
		return fmt.Errorf("%w: busy_timeout %s must be below read deadline %s", ErrUnorderedTimeouts, window, deadline)
	}
	return nil
}

// StartupError is the structured fatal error of the serve lifecycle. Every
// startup refusal is one of these: nothing in the lifecycle degrades silently,
// which is the explicit requirement for a divergent registry head.
type StartupError struct {
	// Stage is one of the Stage* constants.
	Stage string
	// Detail is the operator-facing explanation.
	Detail string
	// Err is the wrapped cause, if any.
	Err error
	// Settled closes after retained cleanup releases writer authority.
	Settled <-chan struct{}
}

func (e *StartupError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("daemon startup failed at %s: %s: %v", e.Stage, e.Detail, e.Err)
	}
	return fmt.Sprintf("daemon startup failed at %s: %s", e.Stage, e.Detail)
}

func (e *StartupError) Unwrap() error { return e.Err }

// Daemon is a constructed, not-yet-listening daemon: the store write handle is
// held, the interpreter (if any) is archived, the epoch registry is bootstrapped
// and the HTTP server is built with its D7 timeouts. Listen/Serve/Shutdown/Close
// drive the rest of the lifecycle.
type Daemon struct {
	follow       *surfaceFollow
	historyPaths historyResolver
	startedAt    int64
	activity     activityTracker
	cfg          Config
	store        *store.Store
	bootstrap    func(context.Context, *store.Store, string) (registry.Registry, hashref.HashRef, error)
	srv          *http.Server
	ln           net.Listener

	// surfaceUsage bounds verified usage derivation from retained launch evidence.
	surfaceUsage surfaceUsageMemo
	// execProfilesDir and presetsDir are read-only operator directories surfaced
	// on GET /surface/profiles.json and GET /surface/presets.json (row 269).
	execProfilesDir           string
	presetsDir                string
	allowanceChallenges       allowanceChallengeStore
	uiErrors                  surfaceUIErrorLog
	uiFeedbackMu              sync.Mutex
	uiNoteAssignMu            sync.Mutex
	uiNoteSweepAfter          int64 // unix time; only the scheduler tick touches it
	uiTelemetryMu             sync.Mutex
	appRunsMu                 sync.Mutex
	docparseBin               string
	docparseRunner            func(ctx context.Context, workdir string, args []string) ([]byte, error)
	agentqBin                 string
	agentqRunner              func(ctx context.Context, workdir string, args []string) ([]byte, error)
	assistantRunner           func(ctx context.Context, engine, prompt string) (string, error)
	assistantCLIRunner        func(ctx context.Context, args []string) (string, error)
	assistantScreenshotRunner func(ctx context.Context, url string, width, height int) ([]byte, error)
	assistantPolicyRunner     func(ctx context.Context, env assistantail.Envelope) (assistantail.Result, error)
	earlyEnd                  earlyEndState
	episodeLauncher           func(episodeLaunchExec) error
	episodeGuardCheck         func(context.Context, episodeguard.Request) (episodeguard.Reservation, error)
	claudeTokenLookup         func() (string, string)
	freeMemoryMB              func(context.Context) (int64, error)
	providerQuotaEnabled      bool
	providerQuotaProbe        func(context.Context) ([]byte, error)
	providerQuotas            providerQuotaCache
	schedulerDeliveryRunner   func(context.Context, schedule.ScheduleRecord, string, time.Time) (schedulerDeliveryResult, error)
	schedules                 *schedule.Store
	githubApp                 *githubapp.Client
	schedulerLogReasons       map[string]string
	schedulerBriefSignals     map[string]scheduleBriefSignalState
	schedulerMu               sync.Mutex
	schedulerCancel           context.CancelFunc
	schedulerDone             chan struct{}
	cloudRunnerMu             sync.Mutex
	cloudRunner               cloudrunner.Dispatcher
	cloudHMACKey              []byte
	cloudDeliverFunc          func(ctx context.Context, rec schedule.ScheduleRecord, episodeID, localRepoDir, baseBranch, targetBranch, headSHA string, unbundled cloudrunner.UnbundleInfo, now time.Time) (schedulerDeliveryResult, error)
	outboxMu                  sync.Mutex
	outboxSent                map[string]struct{}
	outboxSentOrd             []string
	outboxSender              outboxSendFunc
	appsDir                   string // row 274 M1: GET /surface/apps.json
	connectors                *daemonConnectors
	allowDomainPrepared       allowDomainChallengeStore

	// resolver maps an inbound Authorization: Bearer session credential to a
	// binding (w-session-authority D5/D6). New wires it to authority.New over
	// authority.ReadOnlyAt(credentialsPath): the credentials store is its own
	// file (row 189), opened read-only per request, never held. It is
	// consulted by the session middleware before any protected handler runs.
	resolver authority.Resolver
	// credentialsPath is the resolved credentials store the resolver reads.
	credentialsPath string

	// reads is the read seam every /v1 GET route goes through. New always wires
	// it to the SAME *store.Store held in `store`, so the production path is
	// unchanged and passes through one extra interface dispatch — the seam
	// exists so a test can WRAP (embed-and-override) the real store to produce
	// a stimulus a real store cannot produce on demand: a getter that blocks.
	//
	// It is deliberately NOT the whole store. Writes (Commit) stay on `store`:
	// putting the write path behind a type named "reads" would widen the seam
	// past this item's scope. The integrity sweep's ScanUnreadableLog /
	// ScanUnreadableWorlds also stay on `store` — they are startup reads, not
	// request reads, and no /v1 route reaches them.
	reads readStore

	// intents is the episode report's journal seam (row 198): New wires it to
	// the same *store.Store. It is apart from reads so readStore stays the
	// getter set the read-deadline wrappers override.
	intents intentReader

	// humanMu serializes Human.Approve across episodes (row 172 D4): the
	// broker's approvals-head append reads then sets without compare-and-set.
	humanMu sync.Mutex
	// narrowLocks serializes POST /v1/session/narrow and revoke-child per episode.
	narrowLocks sync.Map
	// blobLocks serializes Workspace.Read budget check + debit on /v1/workspace/blob
	// and workspace-read-image per episode.
	blobLocks sync.Map
	// credWriteMu serializes short-lived writable opens of credentials.db from
	// daemon HTTP handlers (session narrow / revoke-child).
	credWriteMu sync.Mutex
	// human is the Human.Approve handler d.binder binds: serializedHandler
	// over broker.NewHumanHandler(store). A field so AC8 can wrap a probe.
	human broker.Handler

	// drainTimeout bounds the graceful shutdown. New always sets it to the D7
	// shutdownTimeout; it is a field rather than a direct constant reference so
	// the bound is (a) assertable as wiring and (b) shrinkable in tests, which
	// is the only way the expiry branch of the SHIPPED Shutdown path can be
	// exercised without a ten-second test.
	drainTimeout time.Duration

	// finishNow is the clock the operator finish route reads (row 236): the
	// proof expiry, the approve-time scope bound and the record-time
	// re-check, all in Unix seconds and all under humanMu on the request
	// path. New always sets it to the wall clock. It is a field so a test can
	// pin the exact boundary instead of racing two wall-clock reads; a test
	// may write it only before or between synchronous handler calls. It is
	// NOT the coordinator's clock (coordinator.Config.Now, wired below): no
	// finish-route time is ever compared with a coordinator time.
	finishNow func() int64

	// approveNow is the approval routes' clock (row 201 A3 sprint 2), Unix seconds; New sets the
	// wall clock, and a test may pin it between synchronous handler calls.
	approveNow func() int64

	// onboardingDirs is each onboarding kind's trusted destination dir (§2.1); New never sets it, so every kind is refused.
	onboardingDirs onboardingDestinations

	// readDeadline bounds every store read a GET handler performs. New always
	// sets it from the readDeadline constant; it is a field rather than a
	// direct constant reference for the same two reasons drainTimeout is —
	// the wiring is assertable (MU8: wire it to 0 and TestBoundedWaitsAndBodyLimit
	// reds) and the value is shrinkable in tests, which is the only way the
	// SHIPPED timeout branch can be exercised without a ten-second test.
	readDeadline time.Duration

	// commits is the durable write seam POST /v1/commit goes through (row 23
	// M2). New wires it to the SAME *store.Store as `store`; a test wraps it
	// to produce outcomes a real store cannot produce on demand (a held
	// connection, a post-cutoff expiry). commitBudget is New's commitBudget,
	// a field so the timeout branches are testable without a 3 s test.
	commits      durableStore
	commitBudget time.Duration

	// credentialBudget is New's credentialBudget (B4); a field for the same
	// reason commitBudget is.
	credentialBudget time.Duration

	// errLog is the RESOLVED destination of every sanitized 500's detail line.
	// New resolves Config.ErrorLog's nil to os.Stderr here, so this field is
	// never nil on a constructed daemon and writeInternalError needs no nil check
	// on a path that only runs when something has already gone wrong.
	errLog io.Writer

	// capsule is the runner behind d.coord (nil without --ailang-bin); kept so
	// the daemon can report its cold-run count (row 153).
	capsule *capsule.Runner

	// arch is the archive behind the capsule (nil without --ailang-bin) and
	// interpreterHash the pinned interpreter's ref; templates is the row-153
	// per-descriptor compile-cache status (templates.go).
	arch            *archive.Archive
	interpreterHash hashref.HashRef
	templates       templateBook

	// grader is the workbench grade validator (row 105): nil unless
	// --proof-key-file is set, when New wires the *evidence.Validator it built.
	// It is an interface so a test can compose validator outcomes a real store
	// cannot produce; production always holds the real validator.
	grader proofValidator

	scanPageSize   int
	scanRowBudget  int
	scanTimeBudget time.Duration
	integrity      IntegrityReport

	// projection serves the two additive A2A surface routes
	// (GET /.well-known/agent.json, POST /a2a/; w-a2a-session-projection
	// P6.B-A2A-CARD) over THIS daemon's one resolver, one store handle and one
	// read seam — no second store, credential path or policy engine. The
	// routes are NOT in isProtected: the projection resolves the session
	// itself so /a2a/ can answer in JSON-RPC form.
	projection *projection.Handler

	// coord is the invocation coordinator (nil without --ailang-bin); its
	// Binder is d.binder, over workspace.registry(episode).
	coord *coordinator.Coordinator

	// workspace is the resolved --workspace-root/--tool-ailang-bin pair
	// (row 134 §4.3). Its registry is empty unless both are set.
	workspace *workspaceTools

	// Per-instance stream bounds and lifetime signals.
	aguiBudget    time.Duration
	aguiBodyBound time.Duration
	aguiTick      time.Duration
	aguiStop      chan struct{}
	aguiStopOnce  sync.Once
	aguiSlots     chan struct{}

	// Health facts resolved once at startup and served verbatim.
	interpreterRef     string
	interpreterVersion string
}

// readStore is the daemon's request-read surface: EXACTLY the six store
// getters the seven /v1 GET routes reach, each context-first.
//
// SIX methods. The route count and the method count are different
// numbers and the design doc conflates them in two places: GetLogEntry serves
// BOTH GET /v1/log/{index} and the bounded loop of GET /v1/log, so seven routes
// reach the store through six distinct getters. Commit and GetVerifyResult
// are outside the daemon read path.
//
// *store.Store satisfies this by construction — New assigns the same handle to
// both d.store and d.reads — so the seam adds no production behaviour. Its only
// job is to let a test wrap the real store rather than replace it, which keeps
// every handler-side mutation non-vacuous: the fake substitutes store BODIES,
// and all handler code still runs the production path.
type readStore interface {
	GetObject(ctx context.Context, ref hashref.HashRef) (store.Object, bool, error)
	GetWorld(ctx context.Context, ref hashref.HashRef) (store.World, bool, error)
	GetLogEntry(ctx context.Context, index int64) (store.LogEntry, bool, error)
	LogEntriesAfter(ctx context.Context, after int64, limit int) ([]store.LogEntry, error)
	LogEntriesLatest(ctx context.Context, limit int) ([]store.LogEntry, error)
	GetRegistryHead(ctx context.Context, name string) (hashref.HashRef, bool, error)
	SelectedHead(ctx context.Context) (hashref.HashRef, bool, error)
	ObjectsBySemanticID(ctx context.Context, id, after string, limit int) ([]store.Object, error)
	ObjectReferences(ctx context.Context, ref hashref.HashRef, after *store.ObjectReferenceCursor, limit int) ([]store.ObjectReference, error)
	ObjectCommits(ctx context.Context, ref hashref.HashRef, afterEntry int64, limit int) ([]int64, error)
	GetReceipt(ctx context.Context, id string) (store.Receipt, bool, error)
}

// durableStore is the daemon's durable-write surface: the context-bounded
// commit of row 23's M1. *store.Store satisfies it by construction.
type durableStore interface {
	Commit(ctx context.Context, c store.Commit) error
	AppendIntent(ctx context.Context, id string, intent store.JournalIntent) (int64, hashref.HashRef, error)
}

// IntegrityReport is the bounded startup sweep result.
type IntegrityReport struct {
	LogRowsScanned   int
	WorldRowsScanned int
	Holes            []store.UnreadableRow
	Complete         bool
	ResumeLogIndex   int64
	ResumeWorldRef   string
}

func (d *Daemon) IntegrityReport() IntegrityReport {
	r := d.integrity
	r.Holes = append([]store.UnreadableRow(nil), r.Holes...)
	return r
}

func (r IntegrityReport) Lines() []string {
	lines := make([]string, 0, len(r.Holes)+1)
	for _, hole := range r.Holes {
		if hole.Table == "log_entries" {
			lines = append(lines, fmt.Sprintf("integrity_hole table=log_entries index=%d field=%s",
				hole.Index, hole.Field))
		} else {
			lines = append(lines, fmt.Sprintf("integrity_hole table=worlds ref=%s field=%s",
				hole.Ref, hole.Field))
		}
	}
	if r.Complete {
		lines = append(lines, fmt.Sprintf("integrity_scan_complete log_rows=%d world_rows=%d holes=%d",
			r.LogRowsScanned, r.WorldRowsScanned, len(r.Holes)))
	} else {
		lines = append(lines, fmt.Sprintf("integrity_scan_incomplete log_rows=%d world_rows=%d holes=%d resume_log_index=%d resume_world_ref=%s",
			r.LogRowsScanned, r.WorldRowsScanned, len(r.Holes), r.ResumeLogIndex, r.ResumeWorldRef))
	}
	return lines
}

// HealthResponse is the GET /v1/health body: daemon version, db path and the
// archived-interpreter HashRef + verbatim `ailang --version` recorded in the
// archive manifest (frozen route table, Decision 3).
// TestFrozenV1RouteTableMatchesMux and TestDaemonDependencyAllowlist: additive health data only.
type HealthResponse struct {
	StartedAt      int64                            `json:"started_at"`
	Supervisor     string                           `json:"supervisor"`
	Active         HealthActive                     `json:"active"`
	ExecTools      map[string]string                `json:"exec_tools"`
	ExecToolStatus map[string]broker.ExecToolStatus `json:"exec_tool_status,omitempty"`
	Status         string                           `json:"status"`
	// DaemonVersion is this package's Version.
	DaemonVersion string `json:"daemon_version"`
	// DBPath is the configured store database path.
	DBPath string `json:"db_path"`
	// InterpreterRef is the archived interpreter's canonical "algo:digest", or
	// "" when serve was started without --ailang-bin.
	InterpreterRef string `json:"interpreter_ref"`
	// InterpreterVersion is the verbatim `ailang --version` STDOUT captured in
	// the archive manifest, or "" when no interpreter was archived. STDOUT
	// specifically: the archive probe captures the two streams separately so
	// interpreter chatter on stderr never becomes part of a content-addressed
	// artifact's recorded identity, nor of the epoch-registry candidate
	// releaseFromVersion derives from this same string.
	InterpreterVersion string `json:"interpreter_version"`
	// DegradedEpisodes (row 185) names, in lexical order, each episode
	// directory under --workspace-root that is not a git worktree: one
	// `session new --allow-non-git` adopted. Absent when there is none, or
	// when serve has no --workspace-root, so the body is otherwise unchanged.
	DegradedEpisodes []string `json:"degraded_episodes,omitempty"`

	// Row 189 M3 (AC3): what `episode start` compares before it mints.
	// Build is this daemon binary's build identity (build.go).
	Build BuildIdentity `json:"build"`
	// ToolRef is the archived workspace tool binary's "sha256:<hex>"
	// (--tool-ailang-bin), "" when serve has none.
	ToolRef string `json:"tool_ref"`
	// CredentialsDB is the credentials store this daemon resolves sessions
	// from: a mint into any other file is invisible to it.
	CredentialsDB string `json:"credentials_db"`
	// ExecProfiles are the loaded exec profiles with their digests, by
	// project; ExecProfilesExcluded the profiles directory's left-out ones
	// with the reason (row 189 M2).
	ExecProfiles         []HealthExecProfile   `json:"exec_profiles"`
	ExecProfilesExcluded []HealthExecExclusion `json:"exec_profiles_excluded,omitempty"`
}

// HealthExecProfile is one loaded exec profile.
type HealthExecProfile struct {
	Project string `json:"project"`
	Digest  string `json:"digest"`
	File    string `json:"file"`
}

// HealthExecExclusion is one left-out profile of --exec-profiles-dir.
// OutOfTime (row 256) means every failed arm was recorded at or after the
// startup deadline; startup timeout may have contributed. Review the failure
// reasons and restart if appropriate. The profile remains excluded.
type HealthExecExclusion struct {
	Project   string `json:"project"`
	File      string `json:"file"`
	Reason    string `json:"reason"`
	OutOfTime bool   `json:"out_of_time,omitempty"`
}

// resolveErrorLog turns Config.ErrorLog's optional nil into the concrete
// default ONCE, at construction. Resolving at construction rather than at each
// write is what makes the default assertable: a test reads d.errLog and sees
// os.Stderr, instead of having to prove a negative about a nil branch it cannot
// observe.
func resolveErrorLog(w io.Writer) io.Writer {
	if w == nil {
		return os.Stderr
	}
	return w
}

// New runs the pre-listen half of the serve lifecycle (Decision 5):
//
//	loopback bind check -> store.Open (fail-closed writer) -> optional
//	archive.Archive + ReadManifest -> registry.Bootstrap (idempotent;
//	divergent head = FATAL) -> build the D7-bounded http.Server
//
// The bind policy is checked FIRST, before any writer lock is taken, so a
// misconfigured bind never disturbs a database another process is serving.
// Every failure after store.Open closes the store, releasing the writer lock:
// a refused startup must not strand writer authority.
// ctx is threaded to the steps up to and including the exec startup probe;
// it does not bound every startup operation, and this API supplies no default
// timeout for them. The registry phase (the registry bootstrap, the template
// report and the integrity sweep) runs under its own clock of
// registryPhaseBudget, started from ctx when that phase starts (row 256).
func New(ctx context.Context, cfg Config) (*Daemon, error) {
	return newDaemon(ctx, ctx, registryPhaseBudget, cfg)
}

// BootstrapEpoch seeds epoch 1 in a fresh world store for the given archived
// interpreter version string (used by `ailang-worldd init-seed` and Cloud Run
// ephemeral sidecar bootstrap). Normalizes verbatim multi-line `ailang --version`
// output via releaseFromVersion so it matches EpochsForInterpreter.
func BootstrapEpoch(ctx context.Context, s *store.Store, releaseString string) error {
	_, _, err := registry.Bootstrap(ctx, s, releaseFromVersion(releaseString))
	return err
}

// containerGateCheck is the runtime container gate (w-ple M1). Production
// always uses container.CheckRuntimeGate; tests may override it to exercise
// ephemeral container mode on non-Linux hosts.
var containerGateCheck = container.CheckRuntimeGate

// newDaemon is New with the registry phase's clock started from phaseParent
// rather than from ctx. Run passes serve's own context as phaseParent and,
// as ctx, the startup clock it derived from it, so the registry phase never
// inherits the startup deadline (row 256). This separates context allowances;
// it does not establish the cause of a probe failure or bound ctx-free work.
func newDaemon(ctx, phaseParent context.Context, registryBudget time.Duration, cfg Config) (*Daemon, error) {
	_ = CurrentBuild()
	if strings.TrimSpace(cfg.AilangBin) != "" {
		ailworker.SetDefaultBin(cfg.AilangBin)
	}
	if cfg.SurfaceIndex != "" && cfg.SurfaceFollow != "" {
		return nil, &StartupError{Stage: StageConfig, Detail: "surface follow refused: --surface-follow and --surface-index are mutually exclusive; next: ailang-worldd serve --help"}
	}
	for _, origin := range cfg.SurfaceOrigins {
		if err := checkSurfaceOrigin(origin); err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: err.Error() + "; next: ailang-worldd serve --help"}
		}
	}
	if !isLoopbackHost(cfg.BindHost) {
		return nil, &StartupError{
			Stage: StageBindPolicy,
			Detail: fmt.Sprintf(
				"bind host %q is not loopback (allowed: 127.0.0.1, ::1, localhost); "+
					"M2 is local-first by construction and ships no override flag", cfg.BindHost),
			Err: ErrNonLoopbackBind,
		}
	}
	if cfg.DBPath == "" {
		return nil, &StartupError{Stage: StageConfig, Detail: "no database path configured (--db is required)"}
	}
	if cfg.TaskBridgeWS != "" || len(cfg.TaskBridgeMCPPorts) > 0 {
		if !cfg.EphemeralContainer {
			return nil, &StartupError{Stage: StageConfig, Detail: "--taskbridge-ws and --taskbridge-mcp-ports are only admitted with --ephemeral-container"}
		}
		if cfg.TaskBridgeWS == "" {
			return nil, &StartupError{Stage: StageConfig, Detail: "--taskbridge-mcp-ports requires --taskbridge-ws"}
		}
		if _, err := taskbridge.ValidateEndpoint(cfg.TaskBridgeWS); err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "invalid --taskbridge-ws endpoint", Err: err}
		}
		for _, p := range cfg.TaskBridgeMCPPorts {
			if p < 1 || p > 65535 {
				return nil, &StartupError{Stage: StageConfig, Detail: fmt.Sprintf("invalid --taskbridge-mcp-ports value %d (must be 1..65535)", p)}
			}
		}
	}
	if cfg.EphemeralContainer {
		credPath, err := resolveCredentialsPath(cfg)
		if err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "ephemeral-container refused: cannot resolve credentials path", Err: err}
		}
		addr := net.JoinHostPort(cfg.BindHost, strconv.Itoa(cfg.BindPort))
		if err := containerGateCheck(addr, cfg.DBPath, credPath, cfg.WorkspaceRoot); err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "ephemeral-container gate refused", Err: err}
		}
	}
	if cfg.WorkspaceRoot == "" && (cfg.WorkspaceModuleRoot != "" || len(cfg.WorkspaceEpisodeModuleRoots) > 0 || cfg.WorkspacePackageCache != "") {
		return nil, &StartupError{Stage: StageConfig, Detail: "--workspace-module-root, --workspace-episode-module-root and --workspace-package-cache need --workspace-root"}
	}
	if cfg.SkillsDir != "" && cfg.WorkspaceRoot == "" {
		return nil, &StartupError{Stage: StageConfig, Detail: "--skills-dir needs --workspace-root"}
	}
	// Row 134 AC4.5: refuse a workspace root that contains the daemon's own
	// state BEFORE taking writer authority, like the bind policy.
	workspace := &workspaceTools{errLog: resolveErrorLog(cfg.ErrorLog), ephemeralContainer: cfg.EphemeralContainer}
	if cfg.TaskBridgeWS != "" {
		tb, err := taskbridge.NewClient(taskbridge.Config{
			Endpoint:     cfg.TaskBridgeWS,
			AllowedPorts: cfg.TaskBridgeMCPPorts,
		})
		if err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "taskbridge client init refused", Err: err}
		}
		workspace.taskBridge = tb
		workspace.taskBridgeMCPPorts = append([]int(nil), cfg.TaskBridgeMCPPorts...)
	}
	if cfg.WorkspaceRoot != "" {
		root, stateDir, err := resolveWorkspaceRoot(cfg.WorkspaceRoot, cfg.DBPath)
		if err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "the workspace root is refused", Err: err}
		}
		workspace.root, workspace.stateDir = root, stateDir
		if cfg.SurfaceIndex != "" {
			if err := checkSurfaceIndexOutsideRoot(cfg.SurfaceIndex, root); err != nil {
				return nil, &StartupError{Stage: StageConfig, Detail: "the surface index is refused", Err: err}
			}
		}
		if cfg.ExamplesDir != "" {
			examples, err := resolveExamplesDir(cfg.ExamplesDir, root)
			if err != nil {
				return nil, &StartupError{Stage: StageConfig, Detail: "the examples corpus directory is refused", Err: err}
			}
			workspace.examplesDir = examples
		}
		workspace.skillsDir, err = ResolveSkillsDir(cfg.SkillsDir, root)
		if err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "the skills corpus directory is refused", Err: err}
		}
		def, byEp, err := resolveModuleRoots(cfg.WorkspaceModuleRoot, cfg.WorkspaceEpisodeModuleRoots, root)
		if err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "the module root is refused", Err: err}
		}
		workspace.moduleRoot, workspace.episodeModuleRoot = def, byEp
		if cfg.WorkspacePackageCache != "" {
			cache, digest, n, err := resolvePackageCache(cfg.WorkspacePackageCache, root, stateDir)
			if err != nil {
				return nil, &StartupError{Stage: StageConfig, Detail: "the --workspace-package-cache directory is refused", Err: err}
			}
			workspace.packageCache, workspace.packageCacheDigest = cache, digest
			fmt.Fprintf(workspace.errLog, "ailang-worldd: workspace package cache %s: %d packages, read-only, %s\n", cache, n, digest)
		}
	}

	// Row 189: session credentials live in their own store. A schema-4 world
	// store still holds them; move them out once, before taking the world
	// writer lock for good (MigrateCredentials takes and drops it itself).
	credPath, err := resolveCredentialsPath(cfg)
	if err != nil {
		return nil, &StartupError{Stage: StageConfig, Detail: "the credentials store is refused", Err: err}
	}
	// A credentials store an agent can write is a mint without a human:
	// refuse one under --workspace-root exactly like the store (AC4.5).
	if workspace.root != "" {
		if err := checkCredentialsOutsideRoot(credPath, workspace.root); err != nil {
			return nil, &StartupError{Stage: StageConfig, Detail: "the credentials store is refused", Err: err}
		}
	}
	moved, err := store.MigrateCredentials(ctx, cfg.DBPath, credPath)
	if err != nil {
		return nil, &StartupError{Stage: StageStoreOpen, Detail: "cannot move the session credentials out of the world store", Err: err}
	}
	if moved > 0 {
		fmt.Fprintf(resolveErrorLog(cfg.ErrorLog), "ailang-worldd: moved %d session credential(s) from %s to %s (one-time, world schema 5)\n", moved, cfg.DBPath, credPath)
	}

	s, err := store.Open(cfg.DBPath)
	if err != nil {
		detail := "cannot open the world store for writing"
		if store.IsWriterAlreadyActive(err) {
			detail = "another process already holds writer authority for this database " +
				"(single-writer is enforced, not conventional)"
		}
		return nil, &StartupError{Stage: StageStoreOpen, Detail: detail, Err: err}
	}
	if err := checkReadOrdering(s.BusyTimeout(), readDeadline); err != nil {
		_ = s.Close()
		return nil, &StartupError{Stage: StageStoreOpen,
			Detail: "the store's lock-retry window is not below the read deadline", Err: err}
	}
	if err := ensureCredentialsStore(credPath, resolveErrorLog(cfg.ErrorLog)); err != nil {
		_ = s.Close()
		return nil, &StartupError{Stage: StageStoreOpen, Detail: "cannot open the credentials store", Err: err}
	}

	follow, err := newSurfaceFollow(cfg, workspace.root)
	if err != nil {
		_ = s.Close()
		return nil, &StartupError{Stage: StageConfig, Detail: err.Error()}
	}
	approveNow := cfg.ApprovalClock
	if approveNow == nil {
		approveNow = func() int64 { return time.Now().Unix() }
	}
	d := &Daemon{
		follow:    follow,
		startedAt: time.Now().Unix(),
		cfg:       cfg, store: s, bootstrap: registry.Bootstrap, reads: s, intents: s, commits: s, commitBudget: commitBudget, credentialBudget: credentialBudget, drainTimeout: shutdownTimeout,
		aguiBudget: aguiRunBudget, aguiBodyBound: aguiBodyBound, aguiTick: aguiTick,
		aguiStop: make(chan struct{}), aguiSlots: make(chan struct{}, aguiCap),
		readDeadline: readDeadline, errLog: resolveErrorLog(cfg.ErrorLog), finishNow: func() int64 { return time.Now().Unix() },
		approveNow:   approveNow,
		scanPageSize: integrityScanPageSize, scanRowBudget: integrityScanRowBudget,
		scanTimeBudget: integrityScanTimeBudget, workspace: workspace,
		resolver: authority.New(authority.ReadOnlyAt(credPath)), credentialsPath: credPath,
	}
	d.resolver = activityResolver{inner: d.resolver, activity: &d.activity}

	d.human = serializedHandler{mu: &d.humanMu, h: broker.NewHumanHandler(s)}
	workspace.bindingFor = d.episodeBinding
	workspace.contextFor = func(episodeID, epRoot string) broker.Handler {
		return episodeContextHandler{d: d, episode: episodeID, root: epRoot}
	}
	workspace.historyFor = func(episodeID, _ string) broker.Handler {
		return historyHandler{d: d, episode: episodeID}
	}
	release := unpinnedRelease
	if cfg.ToolAilangBin != "" {
		bin, ref, err := archiveToolBinary(archive.New(cfg.DBPath), cfg.ToolAilangBin, cfg.EphemeralContainer)
		if err != nil {
			return nil, d.abort(StageArchive, "cannot archive the configured workspace tool binary", err)
		}
		workspace.bin, workspace.binRef = bin, ref
	}
	if err := workspace.configureRunCaps(ctx, cfg); err != nil {
		return nil, d.abort(StageConfig, "the run capabilities are refused", err)
	}
	if err := workspace.configureExec(ctx, cfg); err != nil {
		return nil, d.abort(StageConfig, "the exec configuration is refused", err)
	}
	d.execProfilesDir = cfg.ExecProfilesDir
	d.presetsDir = cfg.PresetsDir
	d.appsDir = cfg.AppsDir
	if schedPath := d.schedulesPath(); schedPath != "" {
		if st, err := schedule.Open(schedPath); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: schedules store %s unavailable: %v\n", schedPath, err)
		} else {
			d.schedules = st
		}
	}
	ghAppPath := strings.TrimSpace(cfg.GitHubAppConfigPath)
	if ghAppPath == "" {
		ghAppPath = githubapp.DefaultConfigPath(cfg.DBPath)
	}
	if ghAppPath != "" {
		d.githubApp = githubapp.NewClient(ghAppPath)
	}
	connectors := newDaemonConnectors(cfg.ConnectorsDir, workspace, d.errLog)
	connectors.store = d.store
	connectors.commitBudget = d.commitBudget
	connectors.setDBPath(cfg.DBPath)
	d.connectors = connectors
	if (cfg.WorkspaceRoot == "") != (cfg.ToolAilangBin == "") {
		fmt.Fprintln(d.errLog, "ailang-worldd: workspace tools disabled: --workspace-root and --tool-ailang-bin must both be set; "+
			"every effect-declaring transition is refused")
	}

	if cfg.AilangBin != "" {
		a := archive.New(cfg.DBPath)
		ref, err := a.Archive(cfg.AilangBin)
		if err != nil {
			return nil, d.abort(StageArchive, "cannot archive the configured interpreter", err)
		}
		m, err := a.ReadManifest(ref)
		if err != nil {
			return nil, d.abort(StageArchive, "cannot read the archived interpreter manifest", err)
		}
		d.interpreterRef = ref.String()
		d.arch, d.interpreterHash = a, ref
		d.interpreterVersion = m.Version
		release = releaseFromVersion(m.Version)
		// The capsule's log is the daemon's operator log: a cold (template-less)
		// run writes its `capsule: cold compile` line there (row 153).
		d.capsule = capsule.New(a, capsule.Config{Log: d.errLog})
		d.coord, err = coordinator.New(coordinator.Config{Store: d.store, Runner: d.capsule,
			OnCommitted: func(episode string) { d.activity.recordCommit(episode, time.Now()) },
			Binder:      d.binder, Now: func() int64 { return time.Now().Unix() }, MaxInput: 1 << 20, MaxOutput: 1 << 20})
		if err != nil {
			return nil, d.abort(StageConfig, "cannot construct invocation coordinator", err)
		}
	}
	if err := d.configureGrader(cfg); err != nil {
		return nil, err
	}
	if invokeDeadline <= 0 || invokeDeadline >= writeTimeout {
		return nil, d.abort(StageConfig, "invocation deadline must be shorter than write timeout", nil)
	}

	// Row 256: the registry phase has its own clock, started now. Nothing
	// before this line shares it. Its context allowance is bounded:
	// registryBudget, under phaseParent.
	regCtx, cancelReg := context.WithTimeout(phaseParent, registryBudget)
	defer cancelReg()

	// Idempotent by construction; a head naming different bytes is a genuine
	// divergence and registry.Bootstrap returns an error for it. Surfacing that
	// as a fatal StartupError is the point: a divergent registry head must never
	// be silently accepted or rewritten.
	if err := d.bootstrapRegistry(regCtx, release); err != nil {
		return nil, err
	}

	// Row 153 M3b: say, per descriptor, whether its compile-cache template is
	// ready. A stat each, no build; the rebuild runs from Run after Listen.
	d.reportTemplates(regCtx)

	d.integrity = d.scanIntegrity(regCtx)

	// The A2A projection (w-a2a-session-projection) mounts two additive routes
	// over the handles New already owns: the ONE resolver instance (F3), the
	// registry reader over the ONE open store (the projection holds no store
	// handle at all — P5 made structural), and the read seam for the B3
	// absent-head pre-check. The card-route denial writer is the
	// middleware's own writeSessionDenial so a card denial is byte-identical
	// to the /v1/commit denial (B1); the card route's 503/504 failures reuse
	// the daemon's writeAPIError envelope — the envelope stays daemon-owned
	// and projection never formats it (AC1). MaxWait is the D7 readDeadline:
	// a projection request IS store reads below the transport, so the same
	// proven bound applies.
	proj, err := projection.New(projection.Config{
		Resolver: d.resolver,
		Reader:   transitionreg.NewReader(d.store),
		Heads:    d.reads,
		Deny:     writeSessionDenial,
		Fail:     writeAPIError,
		ErrorLog: d.errLog,
		Agent: protocol.AgentInfo{
			Name:        "ailang-worldd",
			Description: "AILANG World daemon: a published skill accepts one JSON-object data part and produces a JSON-object data artifact; invocation requires an archived interpreter; schemas are carried but not validated.",
			Version:     Version,
		},
		MaxWait:        readDeadline,
		InvokeWait:     invokeDeadline,
		CredentialWait: credentialBudget, CallbackTimeout: invokeDeadline, MaxCallbacks: procbound.MaxOutstanding, WriteWait: writeTimeout,
		Coordinator:          d.coord,
		Connectors:           connectors,
		WorkspaceImages:      d.workspaceImageProvider(),
		WorkspaceCheckpoints: d.workspaceCheckpointProvider(),
		AppRuns:              d.appRunProvider(),
	})
	if err != nil {
		return nil, d.abort(StageConfig, "cannot construct the A2A projection", err)
	}
	d.projection = proj

	d.srv = newServer(d.Handler())
	d.srv.RegisterOnShutdown(func() { d.aguiStopOnce.Do(func() { close(d.aguiStop) }) })
	d.startAutoGC(cfg.DBPath)
	d.startOutOfTimeReprobe()
	d.startExcludedLoadRetry()
	return d, nil
}

// binder is the coordinator's production BinderFor: a live binder over the
// episode's workspace registry (row 134 §4.3) — empty, so R8 refuses every
// declared effect, unless the episode resolves to a served worktree; then
// Workspace.Exec is bound and the nine AILANG names only when that
// episode's AILANG handler builds (row 152).
// Row 172 adds Human.Approve, serialized daemon-wide, so an invocation can request approval and mint its decision packet.
func (d *Daemon) binder(episodeID string, grants []broker.Capability) transitionreg.Binder {
	reg := d.workspace.registry(episodeID)   // a fresh map per call
	reg[broker.EffectHumanApprove] = d.human // row 172 D4 (MD2 target)
	return broker.OpenBinder(d.store, episodeID, grants, reg)
}

// serializedHandler runs one Execute at a time across every episode (row 172 D4).
type serializedHandler struct {
	mu *sync.Mutex
	h  broker.Handler
}

func (s serializedHandler) Execute(ctx context.Context, req broker.EffectRequest, payload []byte) ([]byte, error) {
	s.mu.Lock()         // MD3 target
	defer s.mu.Unlock() // MD3 target
	return s.h.Execute(ctx, req, payload)
}

func (d *Daemon) bootstrapRegistry(ctx context.Context, release string) error {
	if _, _, err := d.bootstrap(ctx, d.store, release); err != nil {
		detail := fmt.Sprintf("cannot bootstrap %s with release %q", registry.SemanticID, release)
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return d.abortBudget(StageRegistry, detail, ctx.Err())
		}
		// Row 139 D3: an existing registry that nominates the served release in
		// no epoch is refused (fail-closed) with the exact command that would
		// admit it, never rewritten.
		var notNominated *registry.NotNominatedError
		if errors.As(err, &notNominated) {
			detail = fmt.Sprintf("the store's %s (head %s: %s) nominates the served interpreter release %q in no epoch",
				registry.SemanticID, notNominated.Head, notNominated.Registry.Summary(), release)
			if cmd, ok := registry.NominateCommand(d.cfg.DBPath, release, d.cfg.AilangBin); ok {
				detail += "; nominate it after its compatibility gate passes (stop this daemon first): " + cmd
			} else {
				detail += "; serve it with --ailang-bin naming a nominated release (" + notNominated.Registry.Summary() + ")"
			}
		}
		return d.abort(StageRegistry, detail, err)
	}
	return nil
}

func (d *Daemon) scanIntegrity(ctx context.Context) IntegrityReport {
	start := time.Now()
	report := IntegrityReport{}
	logDone, worldDone := false, false
	for !logDone || !worldDone {
		remaining := d.scanRowBudget - report.LogRowsScanned - report.WorldRowsScanned
		if remaining <= 0 || time.Since(start) >= d.scanTimeBudget {
			return report
		}
		limit := d.scanPageSize
		if limit > remaining {
			limit = remaining
		}
		if !logDone {
			page, err := d.store.ScanUnreadableLog(ctx, report.ResumeLogIndex, limit)
			if err != nil {
				report.Holes = append(report.Holes, store.UnreadableRow{
					Table: "log_entries", Index: report.ResumeLogIndex,
					Field: "scan", Reason: err.Error(),
				})
				return report
			}
			report.LogRowsScanned += page.Scanned
			report.ResumeLogIndex = page.NextIndex
			report.Holes = append(report.Holes, page.Rows...)
			logDone = page.Done
		}
		remaining = d.scanRowBudget - report.LogRowsScanned - report.WorldRowsScanned
		if remaining <= 0 || time.Since(start) >= d.scanTimeBudget {
			return report
		}
		limit = d.scanPageSize
		if limit > remaining {
			limit = remaining
		}
		if !worldDone {
			page, err := d.store.ScanUnreadableWorlds(ctx, report.ResumeWorldRef, limit)
			if err != nil {
				report.Holes = append(report.Holes, store.UnreadableRow{
					Table: "worlds", Ref: report.ResumeWorldRef,
					Field: "scan", Reason: err.Error(),
				})
				return report
			}
			report.WorldRowsScanned += page.Scanned
			report.ResumeWorldRef = page.NextRef
			report.Holes = append(report.Holes, page.Rows...)
			worldDone = page.Done
		}
	}
	report.Complete = true
	return report
}

// abort releases writer authority and wraps err as a fatal StartupError. Used
// for every failure that happens after store.Open has succeeded.
func (d *Daemon) abort(stage, detail string, err error) error {
	_ = d.store.Close()
	return &StartupError{Stage: stage, Detail: detail, Err: err}
}

// abortBudget hands cleanup to a retained owner so the startup error can
// return while a post-cutoff COMMIT still owns the sole connection.
func (d *Daemon) abortBudget(stage, detail string, err error) error {
	store.Quarantine(d.store)
	settled := make(chan struct{})
	go func() {
		defer close(settled)
		_ = d.store.Close()
	}()
	return &StartupError{Stage: stage, Detail: detail, Err: err, Settled: settled}
}

// releaseFromVersion reduces a verbatim `ailang --version` output (which is
// multi-line: version, commit, build date, banner) to its first non-empty line,
// e.g. "AILANG v0.30.0". That line is the epoch-registry candidate string,
// matching the "AILANG v0.30.0 (commit e37b370)" shape M1's registry tests use.
func releaseFromVersion(version string) string {
	for _, line := range strings.Split(version, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed
		}
	}
	return unpinnedRelease
}

// Handler builds the route table. ServeMux METHOD PATTERNS (go 1.26) make the
// method part of the pattern, so a non-GET on these paths is a 405 from the mux
// rather than a hand-rolled check.
//
// POST /agui/ is an additive read-only AG-UI 1.0 SSE run, bounded to 18 s
// from handler entry. Resume with standard state or Last-Event-ID; see
// docs/QUICKSTART.md, "Watch the world live".
// GET /workbench/live.js serves the embedded same-origin live client; see
// docs/QUICKSTART.md, "Open the live workbench" for the read-only panes.
//
// The eighteen /v1 patterns below are the frozen v1 machine table (twelve GET, six POST).
// GET /v1/receipts/{id} added by row 23 M3, D-WORLD-40; GET /v1/episodes/{episode}/report
// by row 198; POST /v1/episodes/{episode}/finish, the operator route, by row 218 M2
// (D-WORLD-100 R6), and message draft claim and outcome by row 273 S4a. See routes() in worlddapi.ail.
// The next registration, GET /workbench, is the unversioned read-only operator renderer: it is
// NOT part of the frozen table, its HTML may evolve, and it changes the semantics of none of the
// ten. GET /surface/index.json, GET /surface/static (the server-rendered timeline and stack
// pages, row 188 M2/M3) and GET /surface/surface.js (their script, M4a) are also unversioned
// read routes outside the frozen table, as are GET /surface/follow-status.json, GET /surface/model.json and
// GET /surface/stack.json (the app's view model, N1) and GET /surface with /surface/app.js,
// /surface/app.css and /surface/ailang-logo.svg (the app, N2b), and GET /surface/passkey with
// /surface/passkey.js (the passkey ceremony page, row 201 A2: static, it reads nothing), and the
// approval routes of row 201 A3 (requests.json, requests/{id}, the approve POST, the card page
// GET /surface/approve/{id} and its approve.js), each behind approvalRoute's Host check, and
// row 201 A4's decision routes GET /surface/decisions/{ref} and POST /surface/decide/{ref}, and
// row 243 V3's confirmation card GET /surface/confirm/{id}, its confirm.js and its data GET
// /surface/confirmations/{id}, and its one write, POST /surface/confirm/{id} (sprint 4).
// The registry pattern deliberately uses a multi-segment wildcard: registry semantic IDs
// such as "world/epoch-registry/v1" contain slashes.
func (d *Daemon) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/session/self", d.handleSessionSelf)
	mux.HandleFunc("POST /v1/session/narrow", d.handleSessionNarrow)
	mux.HandleFunc("POST /v1/session/revoke-child", d.handleSessionRevokeChild)
	mux.HandleFunc("GET /v1/workspace/blob", d.handleWorkspaceBlob)
	mux.HandleFunc("GET /v1/health", d.handleHealth)
	mux.HandleFunc("GET /v1/head", d.handleHead)
	mux.HandleFunc("GET /v1/worlds/{ref}", d.handleWorld)
	mux.HandleFunc("GET /v1/objects/{ref}", d.handleObject)
	mux.HandleFunc("GET /v1/objects/by-semantic-id/{name...}", d.handleObjectsBySemanticID)
	mux.HandleFunc("GET /v1/log/{index}", d.handleLogEntry)
	mux.HandleFunc("GET /v1/log", d.handleLogRange)
	mux.HandleFunc("GET /v1/registry/{name...}", d.handleRegistry)
	mux.HandleFunc("POST /v1/commit", d.handleCommit)
	mux.HandleFunc("GET /v1/receipts/{id}", d.handleReceipt)
	mux.HandleFunc("GET /v1/episodes/{episode}/report", d.handleEpisodeReport)
	mux.HandleFunc("POST /v1/episodes/{episode}/finish", d.handleEpisodeFinish)
	mux.HandleFunc("POST /v1/message-drafts/{hex}/claim", d.handleMessageDraftClaim)
	mux.HandleFunc("POST /v1/message-drafts/{hex}/outcome", d.handleMessageDraftOutcome)
	mux.HandleFunc("GET /workbench", d.handleWorkbench)
	mux.HandleFunc("GET /workbench/live.js", d.handleWorkbenchScript)
	mux.HandleFunc("GET /surface/index.json", d.handleSurfaceIndex)
	mux.HandleFunc("GET /surface/follow-status.json", d.handleSurfaceFollowStatus)
	mux.HandleFunc("GET /surface/home-summary.json", d.handleHomeSummary)
	mux.HandleFunc("GET /surface", d.handleSurface)
	mux.HandleFunc("GET /surface/static", d.handleSurfaceStatic)
	mux.HandleFunc("GET /surface/surface.js", d.handleSurfaceScript)
	mux.HandleFunc("GET /surface/app.js", d.handleSurfaceAppScript)
	mux.HandleFunc("GET /surface/app.css", d.handleSurfaceAppStyle)
	mux.HandleFunc("GET /surface/ailang-logo.svg", d.handleSurfaceLogo)
	mux.HandleFunc("GET /surface/passkey", d.handleSurfacePasskey)
	mux.HandleFunc("GET /surface/passkey.js", d.handleSurfacePasskeyScript)
	mux.HandleFunc("GET /surface/fonts/{name...}", d.handleSurfaceFont)
	mux.HandleFunc("GET /surface/model.json", d.handleSurfaceModel)
	mux.HandleFunc("GET /surface/stack.json", d.handleSurfaceStack)
	mux.HandleFunc("GET /surface/file.json", d.handleSurfaceFile)
	mux.HandleFunc("GET /surface/blob", d.handleSurfaceBlob)
	mux.HandleFunc("GET /surface/trajectory.json", d.handleSurfaceTrajectory)
	mux.HandleFunc("GET /surface/episode-files.json", d.handleSurfaceEpisodeFiles)
	mux.HandleFunc("GET /surface/conversation.json", d.approvalRoute(d.handleSurfaceConversation))
	mux.HandleFunc("GET /surface/conversation-media", d.approvalRoute(d.handleSurfaceConversationMedia))
	mux.HandleFunc("GET /surface/episode-live.json", d.approvalRoute(d.handleSurfaceEpisodeLive))
	mux.HandleFunc("POST /surface/episode-live.json", d.approvalRoute(d.handleSurfaceEpisodeLiveNote))
	mux.HandleFunc("GET /surface/episode-views.json", d.approvalRoute(d.handleSurfaceEpisodeViews))
	mux.HandleFunc("POST /surface/episode-views.json", d.handleEpisodeViewsCommit)
	mux.HandleFunc("GET /surface/approval-evidence.json", d.approvalRoute(d.handleSurfaceApprovalEvidence))
	mux.HandleFunc("POST /surface/review-followup", d.approvalRoute(d.handleSurfaceReviewFollowUp))
	// The approval routes (row 201 A3): Host-checked against the surface origin set; none under /v1.
	mux.HandleFunc("GET /surface/requests.json", d.approvalRoute(d.handleSurfaceRequests))
	mux.HandleFunc("GET /surface/requests/{id}", d.approvalRoute(d.handleSurfaceRequestCard))
	mux.HandleFunc("POST /surface/approve/{id}", d.approvalRoute(d.handleSurfaceApprove))
	mux.HandleFunc("GET /surface/approve/{id}", d.approvalRoute(d.handleSurfaceApprovePage))
	mux.HandleFunc("GET /surface/approve.js", d.approvalRoute(d.handleSurfaceApproveScript))
	mux.HandleFunc("GET /surface/decisions/{ref}", d.approvalRoute(d.handleSurfaceDecision))
	mux.HandleFunc("POST /surface/decide/{ref}", d.approvalRoute(d.handleSurfaceDecide))
	mux.HandleFunc("GET /surface/decide/{ref}", d.approvalRoute(d.handleSurfaceDecidePage))
	mux.HandleFunc("GET /surface/decide.js", d.approvalRoute(d.handleSurfaceDecideScript))
	mux.HandleFunc("GET /surface/confirm/{id}", d.approvalRoute(d.handleSurfaceConfirmPage))
	mux.HandleFunc("POST /surface/confirm/{id}", d.approvalRoute(d.handleSurfaceConfirm))
	mux.HandleFunc("GET /surface/confirm.js", d.approvalRoute(d.handleSurfaceConfirmScript))
	mux.HandleFunc("GET /surface/operator-card.js", d.approvalRoute(operatorScript))
	mux.HandleFunc("GET /surface/confirmations/{id}", d.approvalRoute(d.handleSurfaceConfirmation))
	mux.HandleFunc("GET /surface/verb.json", d.approvalRoute(d.handleSurfaceVerb))         // row 243 V1: the bar's verbs, read-only
	mux.HandleFunc("GET /surface/profiles.json", d.approvalRoute(d.handleSurfaceProfiles)) // row 269 Phase 1: read-only exec profiles
	mux.HandleFunc("GET /surface/presets.json", d.approvalRoute(d.handleSurfacePresets))   // row 269 Phase 1: read-only launch presets
	mux.HandleFunc("GET /surface/allowances.json", d.approvalRoute(d.handleSurfaceAllowances))
	mux.HandleFunc("POST /surface/allowances", d.approvalRoute(d.handleSurfaceAllowancesPost))
	mux.HandleFunc("GET /surface/schedules.json", d.approvalRoute(d.handleSurfaceSchedules))
	mux.HandleFunc("POST /surface/schedules", d.approvalRoute(d.handleSurfaceSchedulesPost))
	mux.HandleFunc("GET /surface/provider-quotas.json", d.approvalRoute(d.handleSurfaceProviderQuotas))
	mux.HandleFunc("POST /surface/episode-launch", d.approvalRoute(d.handleSurfaceEpisodeLaunch))
	mux.HandleFunc("GET /surface/episode-launches.json", d.approvalRoute(d.handleSurfaceEpisodeLaunches))
	mux.HandleFunc("GET /surface/resources.json", d.approvalRoute(d.handleSurfaceResources))
	mux.HandleFunc("POST /surface/client-error", d.approvalRoute(d.handleSurfaceClientError))
	mux.HandleFunc("GET /surface/ui-feedback.json", d.approvalRoute(d.handleSurfaceUIFeedback))
	mux.HandleFunc("POST /surface/ui-feedback", d.approvalRoute(d.handleSurfaceUIFeedbackPost))
	mux.HandleFunc("GET /surface/ui-telemetry.json", d.approvalRoute(d.handleSurfaceUITelemetry))
	mux.HandleFunc("POST /surface/ui-telemetry", d.approvalRoute(d.handleSurfaceUITelemetryPost))
	mux.HandleFunc("GET /surface/apps.json", d.approvalRoute(d.handleSurfaceApps))           // row 274 M1: read-only app catalog
	mux.HandleFunc("GET /surface/directory.json", d.approvalRoute(d.handleSurfaceDirectory)) // W3-3: unified component & app directory
	mux.HandleFunc("POST /surface/app-inputs", d.approvalRoute(d.handleSurfaceAppInputs))    // staged local input upload for World Apps
	mux.HandleFunc("POST /surface/apps/run-ail", d.approvalRoute(d.handleSurfaceAppAILRun))
	mux.HandleFunc("GET /surface/apps/connectors.json", d.approvalRoute(d.handleSurfaceAppConnectors))
	mux.HandleFunc("POST /surface/apps/connectors/call", d.approvalRoute(d.handleSurfaceAppConnectorCall))
	mux.HandleFunc("POST /surface/apps/connectors/allow-domain", d.approvalRoute(d.handleSurfaceAppConnectorAllowDomain))
	mux.HandleFunc("POST /surface/apps/docparse/run", d.approvalRoute(d.handleSurfaceDocparseRun))
	mux.HandleFunc("POST /surface/apps/files/open", d.approvalRoute(d.handleSurfaceFilesOpen))
	mux.HandleFunc("POST /surface/apps/files/run", d.approvalRoute(d.handleSurfaceFilesRun))
	mux.HandleFunc("POST /surface/apps/agentq/run", d.approvalRoute(d.handleSurfaceAgentQRun))
	mux.HandleFunc("POST /surface/apps/assistant/run", d.approvalRoute(d.handleSurfaceAssistantRun))
	mux.HandleFunc("POST /surface/apps/assistant/stream", d.approvalRoute(d.handleSurfaceAssistantStream))
	mux.HandleFunc("POST /surface/apps/assistant/cli", d.approvalRoute(d.handleSurfaceAssistantCLI))
	mux.HandleFunc("POST /surface/apps/assistant/screenshot", d.approvalRoute(d.handleSurfaceAssistantScreenshot))
	mux.HandleFunc("GET /surface/setup-status.json", d.approvalRoute(d.handleSurfaceSetupStatus))
	mux.HandleFunc("GET /surface/upgrade-status.json", d.approvalRoute(d.handleSurfaceUpgradeStatus))
	mux.HandleFunc("POST /surface/upgrade", d.approvalRoute(d.handleSurfaceUpgradePost))
	mux.HandleFunc("GET /surface/app-runs.json", d.approvalRoute(d.handleSurfaceAppRuns))
	mux.HandleFunc("GET /surface/app-runs/blob", d.approvalRoute(d.handleSurfaceAppRunsBlob))
	mux.HandleFunc("GET /surface/app-evolution.json", d.approvalRoute(d.handleSurfaceAppEvolutionGet))
	mux.HandleFunc("POST /surface/app-evolution", d.approvalRoute(d.handleSurfaceAppEvolutionPost))
	mux.HandleFunc("GET /surface/repo-files.json", d.approvalRoute(d.handleSurfaceRepoFiles)) // read-only repo HEAD file browser for World Apps
	mux.HandleFunc("GET /surface/repos", d.approvalRoute(d.handleSurfaceReposPage))           // row 269 Phase 1: Repos & Presets UI
	mux.HandleFunc("GET /surface/repos.js", d.approvalRoute(d.handleSurfaceReposScript))      // row 269 Phase 1: Repos & Presets script
	// The two A2A projection routes (w-a2a-session-projection P6.B-A2A-CARD)
	// are ADDITIVE: the frozen /v1/ table above is untouched, and the routes
	// are NOT in isProtected — the projection handler resolves the session
	// itself so /a2a/ can answer in JSON-RPC form (B5).
	mux.HandleFunc("GET /.well-known/agent.json", d.projection.AgentCard)
	mux.HandleFunc("POST /a2a/", d.projection.A2A)
	mux.HandleFunc("POST /mcp/", d.projection.MCP)
	mux.HandleFunc("POST /agui/", d.handleAGUI)
	return trackActivityRequests(NewSessionMiddleware(d.resolver, d.credentialBudget, d.writeInternalError).Wrap(d.isProtected, d.surfaceFontPaths(d.onboardingRoutes(d.operatorRoutes(mux)))))
}

// isProtected reports whether a request must carry a valid session credential
// (w-session-authority D6). This sprint it is ONLY POST /v1/commit — the
// daemon's sole mutation. The /v1 GET routes pass through unauthenticated as
// declared residual R1 (full /v1/* read enforcement is a follow-up queue row,
// row 199; a config flip here later is a rewrite-free change). Row 198's
// episode report is one of them: no episode-scoped read protection exists to
// put it behind, so it is exactly as open as its siblings, and row 199's list
// names it.
func (d *Daemon) isProtected(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == "/v1/commit"
}

// handleHealth serves GET /v1/health.
func (d *Daemon) handleHealth(w http.ResponseWriter, _ *http.Request) {
	body := HealthResponse{
		Status:             "ok",
		DaemonVersion:      Version,
		DBPath:             d.cfg.DBPath,
		InterpreterRef:     d.interpreterRef,
		InterpreterVersion: d.interpreterVersion,
		DegradedEpisodes:   d.workspace.degradedEpisodes(),
		Build:              CurrentBuild(),
		StartedAt:          d.startedAt, Supervisor: serviceSupervisor(), Active: d.activity.snapshot(time.Now().Unix()),
		CredentialsDB: d.credentialsPath,
	}
	if d.workspace.bin != "" {
		body.ToolRef = d.workspace.binRef.String()
	}
	body.ExecProfiles, body.ExecProfilesExcluded = d.workspace.healthProfiles()
	body.ExecTools = d.workspace.healthExecTools()
	body.ExecToolStatus = d.workspace.healthExecToolStatus()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// The status line is already written; there is nothing left to say to
		// the client, and the server must not panic on a dropped connection.
		return
	}
}

// handleHead serves GET /v1/head: the store's selected head as canonical
// "algo:digest" text (Decision 3 — one hash encoding everywhere; the daemon
// never invents a second one).
//
// Success remains canonical plain text. Errors use the same JSON APIError
// envelope as every other v1 route: no selected head is NotFound (404), and a
// store failure is Internal (500) — sanitized through writeInternalError like
// every other 500, because this route reaches the store through the SAME read
// seam as the five in handlers.go and leaks exactly the same host detail.
func (d *Daemon) handleHead(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ref, ok, err := d.reads.SelectedHead(ctx)
	if err != nil {
		if timedOut(ctx, err) {
			writeReadTimeout(w, d.readDeadline)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	if !ok {
		writeAPIError(w, "NotFound", "no world head has been selected yet", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, ref.String())
}

// newServer constructs the daemon's http.Server with ALL FOUR D7 timeouts set
// at construction. It is a named constructor precisely so the timeouts have a
// single definition site that a test can assert against — a zero value in any
// of these fields is a test failure, not a default.
func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// Listen binds the configured loopback socket. Port 0 yields a kernel-assigned
// ephemeral port, which is why Addr must be read back from the listener rather
// than reconstructed from Config.
func (d *Daemon) Listen() error {
	addr := net.JoinHostPort(d.cfg.BindHost, strconv.Itoa(d.cfg.BindPort))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return &StartupError{Stage: StageListen, Detail: "cannot bind " + addr, Err: err}
	}
	d.ln = ln
	return nil
}

// Addr returns the RESOLVED listen address ("host:port"), empty before Listen.
func (d *Daemon) Addr() string {
	if d.ln == nil {
		return ""
	}
	return d.ln.Addr().String()
}

// URL returns the resolved base URL a client should pass as --addr.
func (d *Daemon) URL() string {
	if d.ln == nil {
		return ""
	}
	return "http://" + d.Addr()
}

// Serve runs the HTTP server until Shutdown or Close; it returns
// http.ErrServerClosed on an orderly stop, exactly like http.Server.Serve.
func (d *Daemon) Serve() error { return d.srv.Serve(d.ln) }

// Shutdown performs the D7 bounded graceful drain: in-flight requests finish
// under drainTimeout (= shutdownTimeout), and if they do not, connections are
// hard-closed and a non-nil error is returned so the caller can exit non-zero.
// The drain is never unbounded.
func (d *Daemon) Shutdown() error {
	d.closeWorkspaceExec()
	return drain(d.srv, d.drainTimeout)
}

// Close releases writer authority by closing the store (which releases the
// cross-process writer lock).
func (d *Daemon) Close() error {
	if d.aguiStop != nil {
		d.aguiStopOnce.Do(func() { close(d.aguiStop) })
	}
	d.closeWorkspaceExec()
	d.stopScheduler()
	d.stopSurfaceFollow()
	d.stopTemplateMaintenance()
	return d.store.Close()
}

func (d *Daemon) closeWorkspaceExec() {
	if d.workspace == nil {
		return
	}
	if d.workspace.taskBridge != nil {
		_ = d.workspace.taskBridge.Close()
	}
	if d.workspace.exec == nil {
		return
	}
	exec := d.workspace.exec
	if exec.long != nil {
		exec.long.Shutdown()
	}
	if exec.toolState != nil {
		exec.toolState.Close()
	}
}

// shutdowner is the http.Server subset drain needs. It exists so the
// deadline-expiry branch — the branch that must never be reachable in
// production, and therefore the branch a real server cannot easily exercise —
// is still honestly tested rather than assumed.
type shutdowner interface {
	Shutdown(ctx context.Context) error
	Close() error
}

// drain implements Decision 7's shutdown rule: Shutdown(ctx) under a deadline,
// then a hard Close() if the deadline expires, reporting the incomplete drain
// instead of waiting it out forever.
func drain(srv shutdowner, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close()
		return fmt.Errorf(
			"daemon: graceful drain did not finish within %s; connections were hard-closed: %w",
			timeout, err)
	}
	return nil
}

// Run is the whole serve lifecycle (Decision 5):
//
//	New -> Listen -> ANNOUNCE the resolved address on announce -> Serve ->
//	ctx cancelled (SIGINT/SIGTERM at the caller) -> bounded Shutdown -> Close
//
// The announcement is written AFTER the socket is bound and BEFORE serving, so
// a caller that reads the line is guaranteed the port is already accepting.
// Run returns a non-nil error when the drain did not finish, so the process can
// exit non-zero on an incomplete shutdown.
func startBounded(ctx context.Context, cfg Config, budget time.Duration, construct func(context.Context, Config) (*Daemon, error)) (*Daemon, error) {
	startupCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	return construct(startupCtx, cfg)
}

// serve's two startup clocks (row 256). startupBudget is HEAD's one 9 s
// clock, unchanged; pre-registry context-aware work observes this deadline.
// Context-free archives do not. registryPhaseBudget is a second, fresh clock for the registry
// phase, the same 9 s: the registry bootstrap never gets less time than HEAD
// gave it when nothing before it was slow. Both are bounded, and together
// (18 s) account for ctx-aware work. The three archives and scheduling
// have no established wall-time bound; the 30 s health wait can still expire.
// They are vars only as test seams; TestServeStartupClocksArePinned pins
// the production values.
var (
	startupBudget       = 9 * time.Second
	registryPhaseBudget = 9 * time.Second
)

// startDaemon is Run's construction: pre-registry work receives the startup
// context; the registry phase's clock starts from serve's own ctx.
func startDaemon(ctx context.Context, cfg Config, startup, registry time.Duration) (*Daemon, error) {
	return startBounded(ctx, cfg, startup, func(startupCtx context.Context, cfg Config) (*Daemon, error) {
		return newDaemon(startupCtx, ctx, registry, cfg)
	})
}

func Run(ctx context.Context, cfg Config, announce io.Writer) error {
	_ = CurrentBuild() // Freeze executable bytes before any listener accepts.
	d, err := startDaemon(ctx, cfg, startupBudget, registryPhaseBudget)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()

	if err := d.Listen(); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(announce, "%s%s\n", ListenAnnouncePrefix, d.URL()); err != nil {
		return &StartupError{Stage: StageListen, Detail: "cannot announce the resolved listen address", Err: err}
	}
	// Announce the sweep ONLY when there is something to warn about — a hole, or a
	// scan that could not finish. A clean, complete sweep says nothing, so a healthy
	// store's announce stream stays byte-identical to the pre-sweep contract.
	//
	// It is NOT a silent skip: holes and truncation — the two states an operator
	// must act on — are still reported, and a truncated scan still says so
	// explicitly rather than reading as a clean bill of health. The daemon never
	// emits an all-clear for a store it did not fully verify.
	//
	// Be precise about WHICH guarantee this is, because the two are different and
	// only one of them holds. TRUTHFULNESS is guaranteed: no output ever claims a
	// store is clean when it is not. DELIVERY is best-effort: a consumer that
	// reads to EOF — which is what an operator running the daemon as a subprocess
	// does — receives every line, but a caller that stops reading after the
	// listen line, or a process torn down before the goroutine is scheduled, may
	// never see the warnings. That is the deliberate trade for never letting a
	// diagnostic wedge startup, and it is a weaker DELIVERY promise than the
	// synchronous form had — not a weaker claim about the store.
	//
	// The write happens on its own goroutine, and that is load-bearing rather than
	// stylistic. `announce` is frequently an io.Pipe (daemon_test.go:585 and the
	// CLI/main subprocess tests): SYNCHRONOUS and unbuffered, so every Write blocks
	// until a reader consumes it, and those callers read exactly ONE line — the
	// listen announcement — then stop reading. A synchronous write here therefore
	// blocked Run before it reached Serve() below, so the socket it had just
	// announced never served (observed as GET /v1/health timing out).
	//
	// Emitting only warnings fixed that for a healthy store, but NOT for a store
	// that genuinely has something to say: with a hole present, or a sweep
	// truncated by the row/time budget, the same one-line reader deadlocked again.
	// Startup diagnostics must never be able to wedge startup, whatever the store
	// contains — so Run never waits on the consumer. Ordering is still guaranteed:
	// the listen line is written synchronously above, before this goroutine starts.
	// A consumer that stops reading simply leaves the goroutine parked until the
	// stream is closed; it cannot delay Serve, the health surface, or shutdown.
	if report := d.IntegrityReport(); !report.Complete || len(report.Holes) > 0 {
		lines := report.Lines()
		go func() {
			for _, line := range lines {
				if _, err := fmt.Fprintln(announce, line); err != nil {
					return // the consumer went away; a diagnostic must not outlive it
				}
			}
		}()
	}

	// Row 153 M3b: rebuild missing templates only now that the listener is bound
	// and announced; the goroutine is cancelled and joined by Close.
	d.providerQuotaEnabled = true
	d.startTemplateMaintenance(ctx)
	d.startSurfaceFollow(ctx)
	d.startScheduler(ctx)

	served := make(chan error, 1)
	go func() { served <- d.Serve() }()

	select {
	case err := <-served:
		// The server stopped on its own (a listener failure); ErrServerClosed
		// cannot occur here because nothing has asked it to stop yet.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	drainErr := d.Shutdown()
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return drainErr
}
