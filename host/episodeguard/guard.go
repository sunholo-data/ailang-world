// Package episodeguard provides the single shared duplicate-launch guard and
// durable launch-record store used by every episode start route:
//   - ailang-worldd run
//   - ailang-worldd episode start
//   - POST /surface/episode-launch
//   - the operator runner (and surface operator-action start requests)
//   - schedules (daemon tick, surface run-now, and CLI schedule run-now)
//
// All status classification and duplicate-launch decisions are evaluated live
// by AILANG policy (host/assistantail/policy.ail). Go performs only I/O,
// cross-process locking, and durable launch-record persistence.
package episodeguard

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	// PendingWindowSeconds bounds how long an unbound "launching" reservation
	// counts as an active running candidate before materializing in credentials.db.
	PendingWindowSeconds int64 = 60

	// LaunchesFileName is the durable launch registry file stored beside credentials.db.
	LaunchesFileName = "episode-launches.json"

	// LaunchesLockName is the OS-level flock file serializing concurrent starts.
	LaunchesLockName = "episode-launches.lock"

	maxStoredLaunches = 64
	maxEpisodeScan    = 80
	episodeFinishV1   = "world/episode-finish/v1"
)

// DuplicateError is returned when a launch is refused because an episode on the
// same preset with an identical task digest is already running.
type DuplicateError struct {
	Preset         string
	RunningEpisode string
	TaskSHA256     string
}

func (e *DuplicateError) Error() string {
	if e == nil {
		return "duplicate episode launch refused"
	}
	if strings.TrimSpace(e.RunningEpisode) != "" {
		return fmt.Sprintf("episode %s for preset %q with the same task is already running", e.RunningEpisode, e.Preset)
	}
	return fmt.Sprintf("a launch for preset %q with the same task was just started and is already running", e.Preset)
}

// LaunchRecord is one durable server-side launch record persisted in
// <worldDir>/episode-launches.json. It maps a durable launch_id returned at
// launch time to the real episode_id once materialized.
type LaunchRecord struct {
	LaunchID      string `json:"launch_id"`
	EpisodeID     string `json:"episode_id,omitempty"`
	Preset        string `json:"preset"`
	TaskSHA256    string `json:"task_sha256"`
	AltTaskSHA256 string `json:"alt_task_sha256,omitempty"`
	Source        string `json:"source,omitempty"`
	StartedAt     int64  `json:"started_at"`
	UpdatedAt     int64  `json:"updated_at"`
	State         string `json:"state"` // "launching" | "bound" | "failed" | "released"
	Error         string `json:"error,omitempty"`
}

type launchStoreDoc struct {
	Version  int            `json:"version"`
	Launches []LaunchRecord `json:"launches"`
}

// ActivityProbe returns optional live daemon activity signals (in-flight
// requests, recent tool activity, recent commits) keyed by episode ID.
type ActivityProbe func(now time.Time) (inFlight map[string]bool, lastActivity map[string]time.Time, recentCommits map[string]time.Time)

// FinishReader reads an episode's finish record from the world store.
type FinishReader func(ctx context.Context, episode string) (hasFinish bool, outcome string, err error)

// Request configures one serialized duplicate-check-and-reserve call.
type Request struct {
	CredentialsPath  string
	WorldDBPath      string
	AilangBin        string
	Preset           string
	EpisodeID        string
	TaskSHA256       string
	AltTaskSHA256    string
	ConfirmDuplicate bool
	ExistingLaunchID string
	DryRun           bool // check duplicate without creating a reservation
	Source           string
	Now              int64
	Activity         ActivityProbe
	ReadFinish       FinishReader

	// Optional test seams for injecting policy evaluators; nil in production
	// (uses live assistantail.EvaluateEpisodeStatuses and EvaluateDuplicateLaunch).
	StatusEvaluator    func(ctx context.Context, bin string, inputs []assistantail.EpisodeStateInput) ([]assistantail.EpisodeStatusResult, error)
	DuplicateEvaluator func(ctx context.Context, bin string, input assistantail.DuplicateLaunchInput) (assistantail.DuplicateLaunchResult, error)
}

// Reservation is returned by CheckAndReserve when a launch is admitted.
type Reservation struct {
	LaunchID   string
	TaskSHA256 string
	CredPath   string
	Skipped    bool // true when preset or task digest is empty (no duplicate check needed)
}

// NormalizeDigest canonicalizes a 64-char hex or sha256:<hex> digest string.
func NormalizeDigest(raw string) string {
	clean := strings.ToLower(strings.TrimSpace(raw))
	if clean == "" {
		return ""
	}
	if strings.HasPrefix(clean, "sha256:") {
		return clean
	}
	if len(clean) == 64 {
		isHex := true
		for _, r := range clean {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
				isHex = false
				break
			}
		}
		if isHex {
			return "sha256:" + clean
		}
	}
	return clean
}

// TaskTextDigests computes both the newline-terminated task-file digest and the
// raw trimmed task digest for a text brief.
func TaskTextDigests(taskText string) (fileDigest, rawDigest string) {
	trimmed := strings.TrimSpace(taskText)
	if trimmed == "" {
		return "", ""
	}
	fileSum := sha256.Sum256([]byte(trimmed + "\n"))
	rawSum := sha256.Sum256([]byte(trimmed))
	return "sha256:" + hex.EncodeToString(fileSum[:]), "sha256:" + hex.EncodeToString(rawSum[:])
}

// TaskBytesDigests computes the exact byte digest of a task file plus the
// normalized trimmed-with-newline alternate digest so files with/without
// trailing whitespace match consistently across CLI and web routes.
func TaskBytesDigests(data []byte) (exactDigest, altDigest string) {
	if len(data) == 0 {
		return "", ""
	}
	sum := sha256.Sum256(data)
	exact := "sha256:" + hex.EncodeToString(sum[:])
	fileD, rawD := TaskTextDigests(string(data))
	if fileD != "" && fileD != exact {
		return exact, fileD
	}
	if rawD != "" && rawD != exact {
		return exact, rawD
	}
	return exact, ""
}

// WorldDirForCredentials returns the directory holding credentials.db and the
// episode launch registry files.
func WorldDirForCredentials(credPath string) string {
	clean := strings.TrimSpace(credPath)
	if clean == "" {
		return ""
	}
	return filepath.Dir(filepath.Clean(clean))
}

var (
	inProcMuMapMu sync.Mutex
	inProcLocks   = map[string]*sync.Mutex{}
)

func lockForPath(lockPath string) *sync.Mutex {
	inProcMuMapMu.Lock()
	defer inProcMuMapMu.Unlock()
	m, ok := inProcLocks[lockPath]
	if !ok {
		m = &sync.Mutex{}
		inProcLocks[lockPath] = m
	}
	return m
}

func withGuardLock(credPath string, fn func(worldDir string) error) error {
	worldDir := WorldDirForCredentials(credPath)
	if worldDir == "" {
		return errors.New("episodeguard: credentials path is empty")
	}
	if err := os.MkdirAll(worldDir, 0o700); err != nil {
		return fmt.Errorf("episodeguard: mkdir %s: %w", worldDir, err)
	}
	lockPath := filepath.Join(worldDir, LaunchesLockName)
	procMu := lockForPath(lockPath)
	procMu.Lock()
	defer procMu.Unlock()

	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("episodeguard: open lock %s: %w", lockPath, err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("episodeguard: flock %s: %w", lockPath, err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()

	return fn(worldDir)
}

func readLaunchesLocked(worldDir string) (launchStoreDoc, error) {
	path := filepath.Join(worldDir, LaunchesFileName)
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return launchStoreDoc{Version: 1}, nil
		}
		return launchStoreDoc{}, fmt.Errorf("episodeguard: read %s: %w", path, err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return launchStoreDoc{Version: 1}, nil
	}
	var doc launchStoreDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return launchStoreDoc{}, fmt.Errorf("episodeguard: parse %s: %w", path, err)
	}
	if doc.Version == 0 {
		doc.Version = 1
	}
	return doc, nil
}

func writeLaunchesAtomicLocked(worldDir string, doc launchStoreDoc) error {
	if doc.Version == 0 {
		doc.Version = 1
	}
	if len(doc.Launches) > maxStoredLaunches {
		doc.Launches = doc.Launches[len(doc.Launches)-maxStoredLaunches:]
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("episodeguard: marshal launches: %w", err)
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(worldDir, ".episode-launches-*.tmp")
	if err != nil {
		return fmt.Errorf("episodeguard: create temp: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpPath) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	dest := filepath.Join(worldDir, LaunchesFileName)
	if err := os.Rename(tmpPath, dest); err != nil {
		cleanup()
		return err
	}
	return nil
}

func newLaunchID(now int64) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("lnch-%d-%s", now, hex.EncodeToString(b[:]))
}

func makeWorldFinishReader(worldDBPath string) (FinishReader, func()) {
	clean := strings.TrimSpace(worldDBPath)
	if clean == "" {
		return nil, func() {}
	}
	if _, err := os.Stat(clean); err != nil {
		return nil, func() {}
	}
	ro, err := store.OpenReadOnly(clean)
	if err != nil {
		return nil, func() {}
	}
	reader := func(ctx context.Context, episode string) (bool, string, error) {
		ref, ok, err := ro.GetRegistryHead(ctx, "world/episode-finish/"+episode)
		if err != nil || !ok {
			return false, "", err
		}
		obj, ok, err := ro.GetObject(ctx, ref)
		if err != nil || !ok || obj.SemanticID != episodeFinishV1 {
			return false, "", err
		}
		var rec struct {
			Outcome string `json:"outcome"`
		}
		if err := json.Unmarshal(obj.Payload, &rec); err != nil {
			return false, "", err
		}
		return true, strings.TrimSpace(rec.Outcome), nil
	}
	return reader, func() { _ = ro.Close() }
}

// CheckAndReserve atomically serializes duplicate detection and launch
// reservation across processes and goroutines. It classifies existing episodes
// via assistantail.EvaluateEpisodeStatuses and decides duplicates via
// assistantail.EvaluateDuplicateLaunch. On refusal, no reservation is left
// behind and a *DuplicateError naming the running episode is returned.
func CheckAndReserve(ctx context.Context, req Request) (Reservation, error) {
	preset := strings.TrimSpace(req.Preset)
	taskDigest := NormalizeDigest(req.TaskSHA256)
	altDigest := NormalizeDigest(req.AltTaskSHA256)
	if altDigest == taskDigest {
		altDigest = ""
	}
	if preset == "" || taskDigest == "" {
		return Reservation{Skipped: true, CredPath: req.CredentialsPath}, nil
	}
	now := req.Now
	if now <= 0 {
		now = time.Now().Unix()
	}
	nowTime := time.Unix(now, 0).UTC()

	statusEval := req.StatusEvaluator
	if statusEval == nil {
		statusEval = assistantail.EvaluateEpisodeStatuses
	}
	dupEval := req.DuplicateEvaluator
	if dupEval == nil {
		dupEval = assistantail.EvaluateDuplicateLaunch
	}

	var result Reservation
	err := withGuardLock(req.CredentialsPath, func(worldDir string) error {
		doc, err := readLaunchesLocked(worldDir)
		if err != nil {
			return err
		}

		type epCand struct {
			id               string
			start            *store.EpisodeStart
			sessionUnexpired bool
			sessionCreatedAt int64
		}
		cands := map[string]*epCand{}
		ensure := func(id string) *epCand {
			id = strings.TrimSpace(id)
			if id == "" {
				return nil
			}
			if c, ok := cands[id]; ok {
				return c
			}
			c := &epCand{id: id}
			cands[id] = c
			return c
		}

		if _, statErr := os.Stat(req.CredentialsPath); statErr == nil {
			ro, openErr := store.OpenCredentialsReadOnlyContext(ctx, req.CredentialsPath)
			if openErr != nil {
				return fmt.Errorf("episodeguard: open credentials: %w", openErr)
			}
			starts, startErr := ro.ListRecentEpisodeStarts(ctx, maxEpisodeScan)
			if startErr == nil {
				for i := range starts {
					st := starts[i]
					if c := ensure(st.Episode); c != nil {
						cp := st
						c.start = &cp
					}
				}
			}
			sessions, sessErr := ro.ListSessions(ctx, "", store.MaxListSessions)
			if sessErr == nil {
				for _, row := range sessions {
					if row.EpisodeID == "" {
						continue
					}
					c := ensure(row.EpisodeID)
					if c == nil {
						continue
					}
					if row.ExpiresAt > now {
						c.sessionUnexpired = true
					}
					if row.CreatedAt > 0 && (c.sessionCreatedAt == 0 || row.CreatedAt < c.sessionCreatedAt) {
						c.sessionCreatedAt = row.CreatedAt
					}
				}
			}
			_ = ro.Close()
		}

		var inFlight map[string]bool
		var lastActivity, recentCommits map[string]time.Time
		if req.Activity != nil {
			inFlight, lastActivity, recentCommits = req.Activity(nowTime)
			for ep := range inFlight {
				ensure(ep)
			}
			for ep := range lastActivity {
				ensure(ep)
			}
			for ep := range recentCommits {
				ensure(ep)
			}
		}

		ordered := make([]*epCand, 0, len(cands))
		for _, c := range cands {
			ordered = append(ordered, c)
		}
		sort.Slice(ordered, func(i, j int) bool {
			si, sj := "", ""
			if ordered[i].start != nil {
				si = ordered[i].start.StartedAt
			}
			if ordered[j].start != nil {
				sj = ordered[j].start.StartedAt
			}
			if si != sj {
				return si > sj
			}
			return ordered[i].id > ordered[j].id
		})
		if len(ordered) > maxEpisodeScan {
			ordered = ordered[:maxEpisodeScan]
		}

		finishReader := req.ReadFinish
		closeWorld := func() {}
		if finishReader == nil && strings.TrimSpace(req.WorldDBPath) != "" {
			finishReader, closeWorld = makeWorldFinishReader(req.WorldDBPath)
		}
		defer closeWorld()

		stateInputs := make([]assistantail.EpisodeStateInput, len(ordered))
		for i, c := range ordered {
			hasFinish := false
			finishOutcome := ""
			if finishReader != nil {
				if hf, out, ferr := finishReader(ctx, c.id); ferr == nil && hf {
					hasFinish = true
					finishOutcome = out
				}
			}
			_, hasRecentAct := lastActivity[c.id]
			_, hasRecentCommit := recentCommits[c.id]
			recentAct := hasRecentAct || hasRecentCommit

			launchInProgress := false
			hasLaunchEnded := false
			exitUnproven := false
			launchExitZero := false
			launchReasonExit := false
			if c.start != nil {
				if c.start.LaunchesStarted > len(c.start.Launches) {
					launchInProgress = true
				}
				if len(c.start.Launches) > 0 {
					last := c.start.Launches[len(c.start.Launches)-1]
					if strings.TrimSpace(last.EndedAt) != "" {
						hasLaunchEnded = true
						exitUnproven = last.ExitUnproven
						launchExitZero = last.Exit == 0
						launchReasonExit = last.FinishReason == "exit"
					}
				}
			}
			stateInputs[i] = assistantail.EpisodeStateInput{
				ID:               c.id,
				HasFinish:        hasFinish,
				FinishOutcome:    finishOutcome,
				InFlight:         inFlight[c.id],
				LaunchInProgress: launchInProgress,
				RecentActivity:   recentAct,
				SessionUnexpired: c.sessionUnexpired,
				HasLaunchEnded:   hasLaunchEnded,
				ExitUnproven:     exitUnproven,
				LaunchExitZero:   launchExitZero,
				LaunchReasonExit: launchReasonExit,
			}
		}

		statusByID := make(map[string]string, len(ordered))
		if len(stateInputs) > 0 {
			statuses, evalErr := statusEval(ctx, req.AilangBin, stateInputs)
			if evalErr != nil {
				return fmt.Errorf("episodeguard: classify episode statuses: %w", evalErr)
			}
			for _, s := range statuses {
				statusByID[s.ID] = s.Status
			}
		}

		// Reconcile pending "launching" records against materialized episodes.
		// Transition a "launching" record to "bound" once its episode has
		// actually entered launch (LaunchesStarted > 0 or Launches recorded) or
		// finished; until then, bind its EpisodeID while keeping State="launching"
		// across the brief post-mint startup window so concurrent starts see it.
		docDirty := false
		for i := range doc.Launches {
			rec := &doc.Launches[i]
			if rec.State != "launching" {
				continue
			}
			var matched *epCand
			if rec.EpisodeID != "" {
				matched = cands[rec.EpisodeID]
			}
			if matched == nil {
				// Match by exact preset + exact task digest started at/after launch.
				for _, c := range ordered {
					if c.start == nil || strings.TrimSpace(c.start.Preset.Name) != rec.Preset || c.start.Task == nil {
						continue
					}
					epDigest := NormalizeDigest(c.start.Task.SHA256)
					if epDigest == "" || (epDigest != rec.TaskSHA256 && (rec.AltTaskSHA256 == "" || epDigest != rec.AltTaskSHA256)) {
						continue
					}
					if ts, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(c.start.StartedAt)); parseErr == nil && ts.Unix() >= rec.StartedAt-2 {
						matched = c
						break
					}
				}
			}
			if matched != nil {
				if rec.EpisodeID == "" {
					rec.EpisodeID = matched.id
					rec.UpdatedAt = now
					docDirty = true
				}
				st := statusByID[matched.id]
				hasLaunchRecord := matched.start != nil && (matched.start.LaunchesStarted > 0 || len(matched.start.Launches) > 0)
				if hasLaunchRecord || st == "running" || st == "awaiting_review" || st == "finished" || st == "failed" {
					rec.State = "bound"
					rec.UpdatedAt = now
					docDirty = true
				}
			}
		}

		// Build duplicate candidates from materialized episodes + active pending launches.
		dupCandidates := make([]assistantail.DuplicateCandidate, 0, len(ordered)+len(doc.Launches))
		for _, c := range ordered {
			if c.start == nil || c.start.Task == nil {
				continue
			}
			st := statusByID[c.id]
			if st == "" {
				st = "unknown"
			}
			dupCandidates = append(dupCandidates, assistantail.DuplicateCandidate{
				ID:         c.id,
				Preset:     strings.TrimSpace(c.start.Preset.Name),
				TaskSHA256: NormalizeDigest(c.start.Task.SHA256),
				Status:     st,
			})
		}

		existingIdx := -1
		for i := range doc.Launches {
			rec := doc.Launches[i]
			if req.ExistingLaunchID != "" && rec.LaunchID == req.ExistingLaunchID {
				existingIdx = i
				continue
			}
			if rec.State != "launching" {
				continue
			}
			// Expired pending launch window is no longer considered running.
			if now-rec.StartedAt > PendingWindowSeconds || rec.StartedAt > now+5 {
				continue
			}
			candID := rec.EpisodeID
			if candID == "" {
				candID = rec.LaunchID
			}
			dupCandidates = append(dupCandidates, assistantail.DuplicateCandidate{
				ID:         candID,
				Preset:     rec.Preset,
				TaskSHA256: rec.TaskSHA256,
				Status:     "running",
			})
		}

		if len(dupCandidates) > 0 {
			decision, evalErr := dupEval(ctx, req.AilangBin, assistantail.DuplicateLaunchInput{
				Preset:           preset,
				TaskSHA256:       taskDigest,
				AltTaskSHA256:    altDigest,
				ConfirmDuplicate: req.ConfirmDuplicate,
				Episodes:         dupCandidates,
			})
			if evalErr != nil {
				return fmt.Errorf("episodeguard: evaluate duplicate launch: %w", evalErr)
			}
			if !decision.Allowed {
				if docDirty {
					_ = writeLaunchesAtomicLocked(worldDir, doc)
				}
				return &DuplicateError{
					Preset:         preset,
					RunningEpisode: decision.RunningEpisode,
					TaskSHA256:     taskDigest,
				}
			}
		}

		if req.DryRun {
			if docDirty {
				_ = writeLaunchesAtomicLocked(worldDir, doc)
			}
			result = Reservation{
				TaskSHA256: taskDigest,
				CredPath:   req.CredentialsPath,
			}
			return nil
		}

		launchID := strings.TrimSpace(req.ExistingLaunchID)
		if existingIdx >= 0 {
			if strings.TrimSpace(req.EpisodeID) != "" {
				doc.Launches[existingIdx].EpisodeID = strings.TrimSpace(req.EpisodeID)
			}
			doc.Launches[existingIdx].UpdatedAt = now
			launchID = doc.Launches[existingIdx].LaunchID
		} else {
			if launchID == "" {
				launchID = newLaunchID(now)
			}
			doc.Launches = append(doc.Launches, LaunchRecord{
				LaunchID:      launchID,
				EpisodeID:     strings.TrimSpace(req.EpisodeID),
				Preset:        preset,
				TaskSHA256:    taskDigest,
				AltTaskSHA256: altDigest,
				Source:        strings.TrimSpace(req.Source),
				StartedAt:     now,
				UpdatedAt:     now,
				State:         "launching",
			})
		}
		if err := writeLaunchesAtomicLocked(worldDir, doc); err != nil {
			return err
		}
		result = Reservation{
			LaunchID:   launchID,
			TaskSHA256: taskDigest,
			CredPath:   req.CredentialsPath,
		}
		return nil
	})
	if err != nil {
		return Reservation{}, err
	}
	return result, nil
}

// BindEpisode records the real episode ID onto a durable launch record.
// When launching is true, the record stays in State="launching" until the
// episode records a launch start/end; when launching is false (mint-only start),
// it transitions immediately to State="bound".
func BindEpisode(credPath, launchID, episodeID string, launching bool, now int64) error {
	launchID = strings.TrimSpace(launchID)
	episodeID = strings.TrimSpace(episodeID)
	if credPath == "" || launchID == "" || episodeID == "" {
		return nil
	}
	if now <= 0 {
		now = time.Now().Unix()
	}
	return withGuardLock(credPath, func(worldDir string) error {
		doc, err := readLaunchesLocked(worldDir)
		if err != nil {
			return err
		}
		for i := range doc.Launches {
			if doc.Launches[i].LaunchID == launchID {
				doc.Launches[i].EpisodeID = episodeID
				if launching {
					doc.Launches[i].State = "launching"
				} else {
					doc.Launches[i].State = "bound"
				}
				doc.Launches[i].Error = ""
				doc.Launches[i].UpdatedAt = now
				return writeLaunchesAtomicLocked(worldDir, doc)
			}
		}
		return nil
	})
}

// MarkFailed marks a durable launch record as failed so it no longer blocks
// future launches and surfaces the failure status on launch cards.
func MarkFailed(credPath, launchID, reason string, now int64) error {
	return setLaunchState(credPath, launchID, "failed", reason, now)
}

// Release marks a pending reservation as released (e.g. aborted before launch).
func Release(credPath, launchID string, now int64) error {
	return setLaunchState(credPath, launchID, "released", "", now)
}

func setLaunchState(credPath, launchID, state, reason string, now int64) error {
	launchID = strings.TrimSpace(launchID)
	if credPath == "" || launchID == "" {
		return nil
	}
	if now <= 0 {
		now = time.Now().Unix()
	}
	return withGuardLock(credPath, func(worldDir string) error {
		doc, err := readLaunchesLocked(worldDir)
		if err != nil {
			return err
		}
		for i := range doc.Launches {
			if doc.Launches[i].LaunchID == launchID {
				if doc.Launches[i].State == "bound" && state == "released" {
					return nil
				}
				doc.Launches[i].State = state
				doc.Launches[i].Error = strings.TrimSpace(reason)
				doc.Launches[i].UpdatedAt = now
				return writeLaunchesAtomicLocked(worldDir, doc)
			}
		}
		return nil
	})
}

// BindEpisode updates the reservation's durable record with the real episode ID.
func (r Reservation) BindEpisode(episodeID string, launching bool, now int64) error {
	if r.Skipped || r.LaunchID == "" {
		return nil
	}
	return BindEpisode(r.CredPath, r.LaunchID, episodeID, launching, now)
}

// MarkFailed marks the reservation as failed.
func (r Reservation) MarkFailed(reason string, now int64) error {
	if r.Skipped || r.LaunchID == "" {
		return nil
	}
	return MarkFailed(r.CredPath, r.LaunchID, reason, now)
}

// Release releases the reservation if launch was aborted before minting.
func (r Reservation) Release(now int64) error {
	if r.Skipped || r.LaunchID == "" {
		return nil
	}
	return Release(r.CredPath, r.LaunchID, now)
}

// ListLaunches returns a snapshot of the durable launch records stored beside
// credentials.db.
func ListLaunches(credPath string) ([]LaunchRecord, error) {
	if strings.TrimSpace(credPath) == "" {
		return nil, nil
	}
	var out []LaunchRecord
	err := withGuardLock(credPath, func(worldDir string) error {
		doc, err := readLaunchesLocked(worldDir)
		if err != nil {
			return err
		}
		out = append([]LaunchRecord(nil), doc.Launches...)
		return nil
	})
	return out, err
}
