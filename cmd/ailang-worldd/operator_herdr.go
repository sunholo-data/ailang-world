package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

type operatorHerdrConfig struct {
	Binary    string `json:"binary"`
	Digest    string `json:"digest"`
	Session   string `json:"session"`
	Workspace string `json:"workspace"`
	Pane      string `json:"pane"`
	Terminal  string `json:"terminal"`
}

type operatorHerdrCommand func(context.Context, ...string) ([]byte, error)

func (h operatorHerdrConfig) destination() string {
	return strings.Join([]string{h.Session, h.Workspace, h.Pane, h.Terminal}, "/")
}

var herdrPart = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_:-]{0,63}$`)

func (h operatorHerdrConfig) snapshot(ctx context.Context, call operatorHerdrCommand, run string) error {
	raw, err := call(ctx, "api", "snapshot")
	if err != nil {
		return errors.New("socket")
	}
	var reply struct {
		Result struct {
			Type     string
			Snapshot struct {
				Version    string
				Protocol   int
				Workspaces []struct {
					ID string `json:"workspace_id"`
				}
				Panes []struct {
					Workspace string `json:"workspace_id"`
					Pane      string `json:"pane_id"`
					Terminal  string `json:"terminal_id"`
					Tokens    map[string]string
				}
			}
		}
	}
	if len(raw) > 1<<20 || json.Unmarshal(raw, &reply) != nil || reply.Result.Type != "session_snapshot" ||
		reply.Result.Snapshot.Version != "0.9.3" || reply.Result.Snapshot.Protocol != 22 {
		return errors.New("version")
	}
	var workspaces, panes int
	for _, w := range reply.Result.Snapshot.Workspaces {
		if w.ID == h.Workspace {
			workspaces++
		}
	}
	for _, p := range reply.Result.Snapshot.Panes {
		if p.Workspace == h.Workspace && p.Pane == h.Pane && p.Terminal == h.Terminal && p.Tokens["run"] == run {
			panes++
		}
	}
	if workspaces != 1 || panes != 1 {
		return errors.New("workspace or pane metadata")
	}
	return nil
}

func (h operatorHerdrConfig) command(c runnerConfig) operatorHerdrCommand {
	return func(ctx context.Context, args ...string) ([]byte, error) {
		if !h.executable(c) {
			return nil, errors.New("executable")
		}
		env := []string{"HOME=" + c.Home, "PATH=" + runnerSystemPath}
		return toolprobe.OutputEnv(ctx, h.Binary, c.Home, env, append([]string{"--session", h.Session}, args...)...)
	}
}

func (h operatorHerdrConfig) executable(c runnerConfig) bool {
	st, err := os.Lstat(h.Binary)
	return err == nil && st.Mode().Perm()&0100 != 0 && h.Digest != "" &&
		runnerPath(c.Home, h.Binary, c.UID, false, 0) == nil && serviceFileHash(h.Binary) == h.Digest
}

func (h operatorHerdrConfig) socket(c runnerConfig) bool {
	path := filepath.Join(c.Home, ".config", "herdr", "sessions", h.Session, "herdr.sock")
	st, err := os.Lstat(path)
	return err == nil && st.Mode().Type() == os.ModeSocket && int(st.Sys().(*syscall.Stat_t).Uid) == c.UID &&
		runnerPath(c.Home, filepath.Dir(path), c.UID, true, 0) == nil
}

func (e serviceEnv) herdrReview(ctx context.Context, c runnerConfig, run string) store.OperatorHerdrReview {
	h := c.Herdr
	if h == nil || !h.executable(c) {
		return store.OperatorHerdrReview{Block: "executable"}
	}
	for _, id := range []string{h.Session, h.Workspace, h.Pane, h.Terminal} {
		if !herdrPart.MatchString(id) {
			return store.OperatorHerdrReview{Block: "workspace or pane metadata"}
		}
	}
	if !h.socket(c) {
		return store.OperatorHerdrReview{Block: "socket"}
	}
	if err := h.snapshot(ctx, h.command(c), run); err != nil {
		return store.OperatorHerdrReview{Block: err.Error()}
	}
	wrapper, err := e.herdrWrapper(c)
	if err != nil {
		return store.OperatorHerdrReview{Block: "confinement"}
	}
	raw, _ := json.Marshal(h)
	return store.OperatorHerdrReview{Destination: h.destination(), Binding: serviceHash(append(raw, serviceFileHash(wrapper)...))}
}

func (e serviceEnv) herdrWrapper(c runnerConfig) (string, error) {
	hosts := filepath.Join(c.Home, ".ailang-world", "hosts")
	wrapper := filepath.Join(hosts, "bin", "codex-world")
	binary := resolveDoctorTool("codex", append(append([]string(nil), c.ToolDirs...), "/usr/bin", "/bin"))
	if runnerPath(c.Home, wrapper, c.UID, false, 0) != nil || binary == "" || c.Executables[binary] == "" ||
		serviceFileHash(binary) != c.Executables[binary] {
		return "", errors.New("confinement")
	}
	return launchLauncherFiles("codex", hosts, c.Address)
}

func (e serviceEnv) checkHerdr(ctx context.Context, c runnerConfig, a approval.OperatorAction, run string) error {
	r := e.herdrReview(ctx, c, run)
	if r.Block != "" {
		return errors.New("herdr blocked: " + r.Block)
	}
	if r.Destination != operatorFileFact(a, "launch_destination") || r.Binding != operatorFileFact(a, "launch_herdr_config") {
		return errors.New("herdr blocked: destination or configuration changed")
	}
	return nil
}

func (e serviceEnv) herdrTicket(id string) string {
	return filepath.Join(filepath.Dir(e.runnerPaths().Log), id+".herdr-ticket")
}

func (e serviceEnv) dispatchOperatorHerdr(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
	h := job.config.Herdr
	id := job.row.ID
	if h == nil || !verbs.ValidOperatorActionID(id) {
		return store.ErrOperatorInput
	}
	path := e.herdrTicket(id)
	if err := runnerPath(job.config.Home, filepath.Dir(path), job.config.UID, true, 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(job.secret[:])
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	if _, err := call(ctx, "pane", "report-metadata", h.Pane, "--source", "ailang-world", "--token", "run="+id); err != nil {
		return errOperatorHerdrUncertain
	}
	if err := h.snapshot(ctx, call, id); err != nil {
		return errOperatorHerdrUncertain
	}
	return e.runHerdrPane(ctx, job, call)
}

var errOperatorHerdrUncertain = errors.New("herdr hand-off uncertain; inspect the reserved pane and launch receipt")
var errOperatorHerdrPending = errors.New("herdr hand-off pending confirmation; inspect service runner launch-status")

func (e serviceEnv) runHerdrPane(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
	id := job.row.ID
	// E4 found zero stdout on success. A transport error cannot prove non-execution.
	if serviceFileHash(e.paths.Binary) != job.config.Executables[e.paths.Binary] {
		return errOperatorHerdrUncertain
	}
	_, runErr := call(ctx, "pane", "run", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+" operator-herdr-worker "+id)
	observed := observeOperatorHerdr(ctx, job, call)
	if runErr != nil && errors.Is(observed, errOperatorHerdrPending) {
		return errOperatorHerdrUncertain
	}
	return observed
}

func observeOperatorHerdr(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
	h, id := job.config.Herdr, job.row.ID
	if err := h.snapshot(ctx, call, id); err != nil {
		return errOperatorHerdrUncertain
	}
	ro, err := store.OpenCredentialsReadOnly(runnerDB(job.config.Credentials))
	if err != nil {
		return errOperatorHerdrUncertain
	}
	defer ro.Close()
	launch, err := ro.ReadOperatorLaunch(ctx, id)
	if err := classifyOperatorHerdrLaunch(launch, err); err != nil {
		return err
	}
	step, err := ro.OperatorStep(ctx, store.OperatorStepKey{Action: launch.Key.Action, Kind: "herdr-handoff", Identity: h.destination()})
	var receipt store.OperatorLaunchReceipt
	if err != nil || step.Phase != "observed" || step.Version != 2 || step.Owner != launch.Key.Owner ||
		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Run != id || receipt.Executable != launch.Receipt.Executable ||
		receipt.PID != launch.Receipt.PID || receipt.Birth != launch.Receipt.Birth || receipt.Status != "launched" {
		return errOperatorHerdrUncertain
	}
	return nil
}

// classifyOperatorHerdrLaunch returns nil when the hand-off receipt must be checked.
func classifyOperatorHerdrLaunch(launch store.OperatorLaunchSnapshot, err error) error {
	if err != nil || launch.NoSpawn {
		return errOperatorHerdrUncertain
	}
	if launch.Phase == "reserved" {
		return errOperatorHerdrPending
	}
	if launch.Phase != "observed" {
		return errOperatorHerdrUncertain
	}
	return nil
}

func (e serviceEnv) runOperatorHerdrWorker(args []string, out io.Writer, build, pane string) int {
	if len(args) != 1 || !verbs.ValidOperatorActionID(args[0]) {
		return exitUsage
	}
	tty, err := openLaunchTerminal()
	if err != nil {
		return serviceMessage(out, "herdr blocked: terminal", "a controlling TTY is required", "", exitUsage)
	}
	defer tty.Close()
	proc, stop := serveSignalContext()
	defer stop()
	if err := e.executeHerdrWorker(proc, args[0], out, build, pane, tty); err != nil {
		return serviceMessage(out, "herdr blocked: ticket or live launch binding", "inspect the action card and reserved pane", "", exitUsage)
	}
	return exitOK
}

func (e serviceEnv) executeHerdrWorker(proc context.Context, id string, out io.Writer, build, pane string, tty *os.File) error {
	c, _, err := e.installedRunner()
	if err != nil || c.Herdr == nil || build != c.Executables[e.paths.Binary] || pane != c.Herdr.Pane {
		return store.ErrOperatorConflict
	}
	ctx, cancel := e.operatorContext(operatorLaunchBudget)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(c.Credentials)
	if err != nil {
		return err
	}
	defer ro.Close()
	row, err := ro.OperatorAction(ctx, id, e.terminal.now())
	if err != nil || row.State != "running" || !verbs.EpisodeIDPattern.MatchString(row.Episode) {
		return store.ErrOperatorConflict
	}
	if e.terminal.now() >= row.ExpiresAt {
		return store.ErrOperatorExpired
	}
	ep, err := openRunnerLock(store.OperatorEpisodeLockPath(c.Credentials, row.Episode), 0)
	if err != nil {
		return err
	}
	defer ep.Close()
	life, err := runnerLifecycleLock(filepath.Dir(e.paths.Record))
	if err != nil {
		return err
	}
	defer life.Close()
	if lock, err := openRunnerLock(c.Credentials+".operator-runner.lock", 0); err == nil {
		lock.Close()
		return store.ErrOperatorRunner
	} else if !errors.Is(err, syscall.EWOULDBLOCK) {
		return store.ErrOperatorRunner
	}
	h, err := ro.OperatorHeartbeat(ctx)
	if err != nil || h.Owner.Nonce != row.Owner || !h.Available(build, "start", e.terminal.now()) {
		return store.ErrOperatorRunner
	}
	_, a, err := ro.ReadOperatorSpawnInput(ctx, id)
	if err != nil || a.Options.Headless {
		return store.ErrOperatorConflict
	}
	path := e.herdrTicket(id)
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !validOperatorHerdrTicketStat(st, c.UID) {
		return store.ErrOperatorConflict
	}
	job := operatorLaunchJob{config: c, row: row, locks: [3]*os.File{nil, ep, life}, tty: tty}
	if _, err := io.ReadFull(f, job.secret[:]); err != nil {
		return err
	}
	launch, err := ro.ReadOperatorLaunch(ctx, id)
	if err != nil || launch.Key.Identity != id+":"+strings.TrimPrefix(serviceHash(job.secret[:]), "sha256:") {
		return store.ErrOperatorConflict
	}
	return e.executeOperatorLaunch(proc, job, out)
}

func validOperatorHerdrTicketStat(st os.FileInfo, uid int) bool {
	return st.Mode().IsRegular() && st.Mode().Perm() == 0600 && st.Size() == 32 &&
		int(st.Sys().(*syscall.Stat_t).Uid) == uid && st.Sys().(*syscall.Stat_t).Nlink == 1
}
