package broker

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

type ExecLongRecovery struct {
	Loaded, Abandoned, Expired, TempRemoved int
	Issues                                  []error
}

// Recover reconciles the run registry under the daemon's writer authority
// before it begins serving requests.
func (m *ExecLongManager) Recover(stateDir string) (ExecLongRecovery, error) {
	return m.recover(stateDir, time.Now(), agentrun.ProcessIdentity, killGroup)
}

func (m *ExecLongManager) recover(stateDir string, now time.Time, identity func(int) (string, bool), signal func(int) error) (report ExecLongRecovery, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activeCount != 0 || m.shuttingDown {
		return report, errors.New("broker: exec long: recover requires an idle manager")
	}
	state, err := filepath.EvalSymlinks(stateDir)
	if err != nil {
		return report, err
	}
	episodes, err := os.ReadDir(filepath.Join(state, "exec-runs"))
	if errors.Is(err, os.ErrNotExist) {
		return report, nil
	}
	if err != nil {
		return report, err
	}
	for _, ep := range episodes {
		if !ep.IsDir() || !execProjectPattern.MatchString(ep.Name()) {
			report.Issues = append(report.Issues, fmt.Errorf("invalid run registry episode %q", ep.Name()))
			continue
		}
		dir := filepath.Join(state, "exec-runs", ep.Name())
		entries, err := os.ReadDir(dir)
		if err != nil {
			report.Issues = append(report.Issues, err)
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			path := filepath.Join(dir, name)
			if entry.Type().IsRegular() && strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".tmp") {
				if err := os.Remove(path); err != nil {
					report.Issues = append(report.Issues, err)
				} else {
					report.TempRemoved++
				}
				continue
			}
			if !strings.HasSuffix(name, ".json") {
				continue
			}
			if !entry.Type().IsRegular() {
				report.Issues = append(report.Issues, fmt.Errorf("run record %q is not regular", path))
				continue
			}
			r, err := readRunRecord(path)
			if err == nil {
				err = r.validate(ep.Name(), strings.TrimSuffix(name, ".json"))
			}
			if err != nil {
				report.Issues = append(report.Issues, fmt.Errorf("run record %q: %w", path, err))
				continue
			}
			if r.EndedAtMS != 0 && now.Sub(time.UnixMilli(r.EndedAtMS)) > execLongRetention {
				if err := os.Remove(path); err != nil {
					report.Issues = append(report.Issues, err)
				} else {
					report.Expired++
					delete(m.registry, r.RunID)
				}
				continue
			}
			if r.Status == execLongIntent || r.Status == execLongGated || r.Status == ExecLongStatusRunning {
				if err := abandonRunRecord(path, state, now, &r, identity, signal, &report); err != nil {
					report.Issues = append(report.Issues, fmt.Errorf("recover run %q: %w", r.RunID, err))
					continue
				}
				report.Abandoned++
			}
			m.registry[r.RunID] = execLongRecordRef{episode: r.Episode, path: path}
			report.Loaded++
		}
	}
	return report, nil
}

func (r execLongRecord) validate(episode, id string) error {
	_, hexErr := hex.DecodeString(id)
	if r.Schema != execLongRecordSchema || r.Episode != episode || r.RunID != id || len(id) != 32 || hexErr != nil {
		return errors.New("schema, episode or run id mismatch")
	}
	switch r.Status {
	case execLongIntent:
		return nil
	case execLongGated, ExecLongStatusRunning:
		if r.PID > 1 && r.PID == r.PGID && r.Birth != "" {
			return nil
		}
	case ExecLongStatusFinished, ExecLongStatusAbandoned, ExecLongStatusCancelled, ExecLongStatusTimedOut:
		if r.EndedAtMS != 0 {
			return nil
		}
	}
	return fmt.Errorf("invalid run state %q", r.Status)
}

func abandonRunRecord(path, state string, now time.Time, r *execLongRecord, identity func(int) (string, bool), signal func(int) error, report *ExecLongRecovery) error {
	if r.Status != execLongIntent {
		birth, live := identity(r.PID)
		if live && birth == r.Birth {
			if err := signal(r.PGID); err != nil && !procbound.NothingToKill(err, func() bool {
				return procbound.GroupEmpty(r.PGID)
			}) {
				return err
			}
			if err := waitRecoveredGroup(r.PGID); err != nil {
				return err
			}
		}
	}
	for _, artifact := range []struct{ prefix, path string }{
		{filepath.Join("exec-cache", r.Episode), r.Staged.RunDir},
		{"exec", r.Staged.SettingsPath},
		{filepath.Join("exec-runs", r.Episode), r.Staged.GitDir},
	} {
		if err := removeRecoveredArtifact(state, artifact.prefix, artifact.path); err != nil {
			report.Issues = append(report.Issues, err)
		}
	}
	r.Reason = "daemon restarted before launch"
	if r.Status == ExecLongStatusRunning {
		r.Reason = "daemon restarted"
	}
	r.EndedAtMS = now.UnixMilli()
	if r.StartedAtMS > 0 && r.EndedAtMS > r.StartedAtMS {
		r.ElapsedMS = r.EndedAtMS - r.StartedAtMS
	}
	r.Status, r.Result = ExecLongStatusAbandoned, nil
	return writeRunRecord(path, *r, nil)
}

func waitRecoveredGroup(pgid int) error {
	timer := time.NewTimer(2 * pipeCloseGrace)
	defer timer.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for !procbound.GroupEmpty(pgid) {
		select {
		case <-timer.C:
			return fmt.Errorf("process group %d still present after recovery signal", pgid)
		case <-tick.C:
		}
	}
	return nil
}

func removeRecoveredArtifact(state, prefix, path string) error {
	if path == "" {
		return nil
	}
	rel, err := filepath.Rel(state, path)
	if err != nil || !filepath.IsLocal(rel) || !strings.HasPrefix(rel, prefix+string(os.PathSeparator)) {
		return fmt.Errorf("refused run artifact %q outside %q", path, filepath.Join(state, prefix))
	}
	root, err := os.OpenRoot(state)
	if err != nil {
		return err
	}
	defer root.Close()
	// Refuse any parent symlink, including ones pointing elsewhere inside
	// state. RemoveAll does not follow the leaf or symlinks in its children.
	for p := filepath.Dir(rel); p != "."; p = filepath.Dir(p) {
		st, err := root.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil || !st.IsDir() {
			return fmt.Errorf("refused run artifact %q through non-directory %q", path, p)
		}
	}
	return root.RemoveAll(rel)
}
