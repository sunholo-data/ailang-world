package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

type surfaceFollow struct {
	config          surfacefollow.Config
	publisher       *surfacefollow.Publisher
	collector       *surfacefollow.Collector
	fileReads       atomic.Int32
	trajectoryReads atomic.Int32
	liveReads       atomic.Int32
	commitReads     atomic.Int32
	commitMessages  map[string]surfacepage.NodeCommit
	// episodes is the open-episode source; nil selects the daemon's
	// credentials store and finish records at start.
	episodes surfacefollow.EpisodeSource
	// snapshot, when set, replaces the publisher's snapshot for the
	// surface routes (tests inject a published envelope).
	snapshot      func() *surfacefollow.Snapshot
	mu            sync.Mutex
	cancel        context.CancelFunc
	followerDone  chan struct{}
	publisherDone chan struct{}
}

func newSurfaceFollow(cfg Config, root string) (*surfaceFollow, error) {
	if cfg.SurfaceIndex != "" {
		return nil, nil
	}
	if cfg.SurfaceFollow == "" && cfg.PresetsDir == "" {
		return nil, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		if cfg.SurfaceFollow != "" {
			return nil, fmt.Errorf("surface follow refused: cannot resolve home; next: ailang-worldd serve --help")
		}
		home = ""
	}
	var roots []string
	if root != "" {
		roots = []string{root}
	}
	var (
		config surfacefollow.Config
		data   []byte
	)
	if cfg.SurfaceFollow != "" {
		config, err = surfacefollow.LoadConfig(cfg.SurfaceFollow, surfacefollow.LoadOptions{Home: home, ForbiddenRoots: roots})
		if err != nil {
			return nil, err
		}
		path := cfg.SurfaceFollow
		if strings.HasPrefix(path, "~/") {
			path = filepath.Join(home, path[2:])
		}
		data, err = os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("surface follow refused: cannot read config bytes; next: ailang-worldd serve --help")
		}
	} else {
		config = surfacefollow.Config{Schema: surfacefollow.ConfigSchema}
	}
	stateDir, err := canonicalStateDir(cfg.DBPath)
	if err != nil {
		if cfg.SurfaceFollow != "" {
			return nil, fmt.Errorf("surface follow refused: cannot resolve state directory; next: ailang-worldd serve --help")
		}
		return nil, nil
	}
	if cfg.PresetsDir != "" {
		cacheDir := filepath.Join(stateDir, "surface-follow")
		auto := discoverPresetFollowRepos(cfg.PresetsDir, home, cacheDir, config.Repos)
		if len(auto) > 0 {
			config.Repos = append(config.Repos, auto...)
			if len(config.Repos) > maxFollowRepos {
				config.Repos = config.Repos[:maxFollowRepos]
			}
			if merged, err := json.Marshal(config); err == nil {
				data = merged
			}
		}
	}
	if len(config.Repos) == 0 {
		return nil, nil
	}
	p, err := surfacefollow.NewPublisher(config, data, stateDir, roots, resolveErrorLog(cfg.ErrorLog))
	if err != nil {
		return nil, err
	}
	return &surfaceFollow{config: config, publisher: p, collector: surfacefollow.NewCollector(nil, nil)}, nil
}

func (d *Daemon) startSurfaceFollow(ctx context.Context) {
	f := d.follow
	if f == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancel != nil {
		return
	}
	ctx, f.cancel = context.WithCancel(ctx)
	f.followerDone, f.publisherDone = make(chan struct{}), make(chan struct{})
	if f.episodes == nil {
		f.episodes = newFollowEpisodesWithSchedules(d.credentialsPath, d.store, func() *schedule.Store {
			st, err := d.scheduleStore()
			if err != nil {
				return nil
			}
			return st
		}, d.presetsDir)
	}
	follower := &surfacefollow.Follower{Config: f.config, Collector: f.collector, Sink: f.publisher.Sink, Seed: f.publisher.Seed(),
		Episodes: f.episodes, EpisodeSink: f.publisher.SinkEpisodes}
	go func() {
		defer close(f.publisherDone)
		f.publisher.Run(ctx)
	}()
	go func() {
		defer close(f.followerDone)
		_ = follower.Run(ctx)
	}()
}

func (d *Daemon) stopSurfaceFollow() {
	f := d.follow
	if f == nil {
		return
	}
	f.mu.Lock()
	cancel, followerDone, publisherDone := f.cancel, f.followerDone, f.publisherDone
	f.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for _, done := range []chan struct{}{followerDone, publisherDone} {
		select {
		case <-done:
		case <-timer.C:
			fmt.Fprintln(d.errLog, "ailang-worldd: surface follow did not stop within 2s")
			return
		}
	}
}

func (d *Daemon) handleFollowIndex(w http.ResponseWriter, _ *http.Request) {
	s := d.followSnapshot()
	if len(s.Envelope.Repos) == 0 {
		var states []string
		for _, r := range s.Status.Repos {
			state := r.State
			if r.LastFailure != nil {
				state += ": " + r.LastFailure.Class
			}
			states = append(states, r.ID+": "+state)
		}
		writeAPIError(w, "SurfaceIndexRefused", "the follow index has no accepted partitions: "+strings.Join(states, "; "), http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write(s.Bytes)
}

func (d *Daemon) handleSurfaceFollowStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	status := surfacefollow.StatusDocument{Schema: surfacefollow.StatusSchema, Mode: "none", Repos: []surfacefollow.RepoStatus{}}
	if d.follow != nil {
		s := d.followSnapshot()
		status = s.Status
	} else if d.cfg.SurfaceIndex != "" {
		status.Mode = "index"
	}
	_ = json.NewEncoder(w).Encode(status)
}
