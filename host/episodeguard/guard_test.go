package episodeguard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/store"
)

func testCredStore(t *testing.T) (string, *store.Credentials) {
	t.Helper()
	dir := t.TempDir()
	credPath := filepath.Join(dir, "credentials.db")
	st, err := store.OpenCredentials(credPath)
	if err != nil {
		t.Fatalf("OpenCredentials: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return credPath, st
}

func seedRunningEpisode(t *testing.T, st *store.Credentials, epID, preset, task string, startedAt time.Time, ended *store.EpisodeLaunch) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fileDigest, _ := TaskTextDigests(task)
	start := &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   epID,
		StartedAt: startedAt.UTC().Format(time.RFC3339),
		Preset:    store.StartPreset{Name: preset},
		Task: &store.StartTask{
			Path:   "/tmp/" + epID + ".task.md",
			SHA256: fileDigest,
			Title:  task,
		},
	}
	row := store.SessionRow{
		CredentialID: "cred-" + epID,
		EpisodeID:    epID,
		GrantsJSON:   "[]",
		CreatedAt:    startedAt.Unix(),
		ExpiresAt:    startedAt.Add(time.Hour).Unix(),
	}
	if err := st.MintSessionWithStart(ctx, row, start); err != nil {
		t.Fatalf("MintSessionWithStart: %v", err)
	}
	if err := st.BeginEpisodeLaunch(ctx, epID); err != nil {
		t.Fatalf("BeginEpisodeLaunch: %v", err)
	}
	if ended != nil {
		if err := st.AppendEpisodeLaunch(ctx, epID, *ended); err != nil {
			t.Fatalf("AppendEpisodeLaunch: %v", err)
		}
	}
}

func TestCheckAndReserveFailsClosedWhenAilangUnavailable(t *testing.T) {
	credPath, st := testCredStore(t)
	now := time.Unix(1_760_000_000, 0).UTC()
	seedRunningEpisode(t, st, "demo-run-1", "demo", "Same task", now.Add(-30*time.Second), nil)

	fileDigest, rawDigest := TaskTextDigests("Same task")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := CheckAndReserve(ctx, Request{
		CredentialsPath: credPath,
		AilangBin:       filepath.Join(t.TempDir(), "missing-ailang"),
		Preset:          "demo",
		TaskSHA256:      fileDigest,
		AltTaskSHA256:   rawDigest,
		Now:             now.Unix(),
	})
	if err == nil {
		t.Fatal("expected fail-closed error when ailang binary is unavailable, got nil")
	}
	var dupErr *DuplicateError
	if errors.As(err, &dupErr) {
		t.Fatalf("expected ailang failure error, not DuplicateError: %v", err)
	}
}

func TestCheckAndReserveLockSerializationAndDurableBinding(t *testing.T) {
	credPath, _ := testCredStore(t)
	now := int64(1_760_000_000)
	fileDigest, rawDigest := TaskTextDigests("Concurrent task")

	// Minimal test stub that exercises flock serialization and durable
	// launch-record handoff even when pinned ailang is outside the sandbox.
	stubDup := func(_ context.Context, _ string, in assistantail.DuplicateLaunchInput) (assistantail.DuplicateLaunchResult, error) {
		for _, ep := range in.Episodes {
			if ep.Status == "running" && ep.Preset == in.Preset && (ep.TaskSHA256 == in.TaskSHA256 || (in.AltTaskSHA256 != "" && ep.TaskSHA256 == in.AltTaskSHA256)) {
				return assistantail.DuplicateLaunchResult{
					OK:             true,
					Allowed:        in.ConfirmDuplicate,
					Duplicate:      true,
					RunningEpisode: ep.ID,
				}, nil
			}
		}
		return assistantail.DuplicateLaunchResult{OK: true, Allowed: true}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Two near-simultaneous starts race for the same preset + task digest.
	startCh := make(chan struct{})
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		reserved []Reservation
		dups     []*DuplicateError
		otherErr []error
	)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-startCh
			res, err := CheckAndReserve(ctx, Request{
				CredentialsPath:    credPath,
				Preset:             "demo",
				TaskSHA256:         fileDigest,
				AltTaskSHA256:      rawDigest,
				Source:             "cli",
				Now:                now,
				DuplicateEvaluator: stubDup,
			})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				reserved = append(reserved, res)
				return
			}
			var de *DuplicateError
			if errors.As(err, &de) {
				dups = append(dups, de)
			} else {
				otherErr = append(otherErr, err)
			}
		}()
	}
	close(startCh)
	wg.Wait()

	if len(otherErr) != 0 {
		t.Fatalf("unexpected errors: %v", otherErr)
	}
	if len(reserved) != 1 || len(dups) != 1 {
		t.Fatalf("got reserved=%d dups=%d, want 1 and 1", len(reserved), len(dups))
	}
	if dups[0].RunningEpisode != reserved[0].LaunchID {
		t.Fatalf("duplicate error named %q, want %q", dups[0].RunningEpisode, reserved[0].LaunchID)
	}

	// 2. Child handoff with ExistingLaunchID does not collide with itself and binds EpisodeID.
	childRes, err := CheckAndReserve(ctx, Request{
		CredentialsPath:    credPath,
		Preset:             "demo",
		EpisodeID:          "demo-ep-42",
		TaskSHA256:         fileDigest,
		AltTaskSHA256:      rawDigest,
		ExistingLaunchID:   reserved[0].LaunchID,
		Source:             "cli",
		Now:                now + 1,
		DuplicateEvaluator: stubDup,
	})
	if err != nil {
		t.Fatalf("child handoff failed: %v", err)
	}
	if childRes.LaunchID != reserved[0].LaunchID {
		t.Fatalf("child LaunchID = %q, want %q", childRes.LaunchID, reserved[0].LaunchID)
	}
	if err := childRes.BindEpisode("demo-ep-42", true, now+2); err != nil {
		t.Fatalf("BindEpisode: %v", err)
	}

	// 3. A third start is now refused naming the bound real episode ID.
	_, err = CheckAndReserve(ctx, Request{
		CredentialsPath:    credPath,
		Preset:             "demo",
		TaskSHA256:         fileDigest,
		AltTaskSHA256:      rawDigest,
		Source:             "schedule",
		Now:                now + 3,
		DuplicateEvaluator: stubDup,
	})
	var dupErr *DuplicateError
	if !errors.As(err, &dupErr) {
		t.Fatalf("expected DuplicateError, got %v", err)
	}
	if dupErr.RunningEpisode != "demo-ep-42" || !strings.Contains(dupErr.Error(), "demo-ep-42") {
		t.Fatalf("expected refusal naming demo-ep-42, got %+v (%q)", dupErr, dupErr.Error())
	}

	// 4. Marking the launch failed releases the reservation and records failure durably.
	if err := childRes.MarkFailed("worktree error", now+4); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	launches, err := ListLaunches(credPath)
	if err != nil {
		t.Fatalf("ListLaunches: %v", err)
	}
	if len(launches) != 1 || launches[0].State != "failed" || launches[0].Error != "worktree error" || launches[0].EpisodeID != "demo-ep-42" {
		t.Fatalf("unexpected durable launches: %+v", launches)
	}
	if _, err := CheckAndReserve(ctx, Request{
		CredentialsPath:    credPath,
		Preset:             "demo",
		TaskSHA256:         fileDigest,
		AltTaskSHA256:      rawDigest,
		Source:             "cli",
		Now:                now + 5,
		DuplicateEvaluator: stubDup,
	}); err != nil {
		t.Fatalf("expected retry after MarkFailed to succeed, got %v", err)
	}
}

func TestCheckAndReserveLiveAILANG(t *testing.T) {
	bin, err := ailworker.ResolveAilangBin()
	if err != nil {
		if env := strings.TrimSpace(os.Getenv("AILANG_BIN")); env != "" {
			bin = env
		} else {
			t.Skip("pinned ailang binary not available in sandbox")
		}
	}

	credPath, st := testCredStore(t)
	now := time.Unix(1_760_000_000, 0).UTC()
	seedRunningEpisode(t, st, "demo-live-1", "demo", "Fix duplicate guard", now.Add(-20*time.Second), nil)
	seedRunningEpisode(t, st, "demo-ended-1", "demo", "Already done task", now.Add(-120*time.Second), &store.EpisodeLaunch{
		Mode:         "headless",
		StartedAt:    now.Add(-120 * time.Second).Format(time.RFC3339),
		EndedAt:      now.Add(-40 * time.Second).Format(time.RFC3339),
		Exit:         0,
		FinishReason: "exit",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dupFile, dupRaw := TaskTextDigests("Fix duplicate guard")
	_, err = CheckAndReserve(ctx, Request{
		CredentialsPath: credPath,
		AilangBin:       bin,
		Preset:          "demo",
		TaskSHA256:      dupFile,
		AltTaskSHA256:   dupRaw,
		Source:          "cli",
		Now:             now.Unix(),
	})
	var dupErr *DuplicateError
	if !errors.As(err, &dupErr) || dupErr.RunningEpisode != "demo-live-1" {
		t.Fatalf("expected DuplicateError naming demo-live-1, got %v", err)
	}

	// Explicit confirmation overrides refusal.
	res, err := CheckAndReserve(ctx, Request{
		CredentialsPath:  credPath,
		AilangBin:        bin,
		Preset:           "demo",
		TaskSHA256:       dupFile,
		AltTaskSHA256:    dupRaw,
		ConfirmDuplicate: true,
		Source:           "cli",
		Now:              now.Unix(),
	})
	if err != nil {
		t.Fatalf("confirmed duplicate failed: %v", err)
	}
	_ = res.Release(now.Unix())

	// Ended task is allowed without confirmation.
	doneFile, doneRaw := TaskTextDigests("Already done task")
	resDone, err := CheckAndReserve(ctx, Request{
		CredentialsPath: credPath,
		AilangBin:       bin,
		Preset:          "demo",
		TaskSHA256:      doneFile,
		AltTaskSHA256:   doneRaw,
		Source:          "cli",
		Now:             now.Unix(),
	})
	if err != nil {
		t.Fatalf("ended task relaunch failed: %v", err)
	}
	_ = resDone.Release(now.Unix())
}
