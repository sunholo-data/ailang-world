package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const execLongRecordSchema = "world/exec-long-run/v1"

const (
	execLongIntent = "intent"
	execLongGated  = "gated"
)

type execLongStaged struct {
	RunDir       string `json:"run_dir"`
	SettingsPath string `json:"settings_path"`
	GitDir       string `json:"gitdir,omitempty"`
	BaseSHA      string `json:"base_sha,omitempty"`
}

type execLongRecord struct {
	Schema      string         `json:"schema"`
	RunID       string         `json:"run_id"`
	Episode     string         `json:"episode"`
	Status      string         `json:"status"`
	Command     string         `json:"command"`
	Argv        []string       `json:"argv"`
	Staged      execLongStaged `json:"staged"`
	CreatedAtMS int64          `json:"created_at_ms"`
	PID         int            `json:"pid,omitempty"`
	PGID        int            `json:"pgid,omitempty"`
	Birth       string         `json:"birth,omitempty"`
	SpawnedAtMS int64          `json:"spawned_at_ms,omitempty"`
	StartedAtMS int64          `json:"started_at_ms,omitempty"`
	DeadlineMS  int64          `json:"deadline_ms,omitempty"`
	CapMS       int            `json:"cap_ms,omitempty"`
	EndedAtMS   int64          `json:"ended_at_ms,omitempty"`
	ElapsedMS   int64          `json:"elapsed_ms,omitempty"`
	Reason      string         `json:"reason,omitempty"`
	Result      *execResult    `json:"result,omitempty"`
}

func execLongRecordPath(state, episode, id string) string {
	return filepath.Join(state, "exec-runs", episode, id+".json")
}

// writeRunRecord is the publication boundary for every state. The file is
// flushed before it becomes visible and the rename is flushed before return.
func writeRunRecord(path string, r execLongRecord, syncFile func(*os.File) error) error {
	if syncFile == nil {
		syncFile = (*os.File).Sync
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(r)
	if err == nil {
		err = syncFile(f)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return syncFile(d)
}

// Start observers travel with its context so concurrent tests and ordinary
// callers do not share mutable hooks.
type execLongObserverKey struct{}

func observeExecLong(ctx context.Context, event string, r execLongRecord) error {
	observe, _ := ctx.Value(execLongObserverKey{}).(func(string, execLongRecord) error)
	if observe != nil {
		return observe(event, r)
	}
	return nil
}

func publishExecLongStart(ctx context.Context, path string, r execLongRecord) error {
	if err := observeExecLong(ctx, "write-"+r.Status, r); err != nil {
		return err
	}
	if err := writeRunRecord(path, r, nil); err != nil {
		return fmt.Errorf("broker: exec long: publish %s: %w", r.Status, err)
	}
	return observeExecLong(ctx, r.Status, r)
}

type execLongRecordRef struct {
	episode, path string
}

func readRunRecord(path string) (execLongRecord, error) {
	var r execLongRecord
	data, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	err = json.Unmarshal(data, &r)
	return r, err
}
