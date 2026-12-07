package daemon

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"
)

const (
	surfaceResourcesSchema = "world/surface-resources/v1"
	maxResourceWalkFiles   = 25000
	resourceWalkBudget     = 2 * time.Second

	warnWorldDBBytes     = 1 << 30  // 1 GiB
	warnWorktreesBytes   = 5 << 30  // 5 GiB
	warnObservatoryBytes = 2 << 30  // 2 GiB
	warnTotalWorldBytes  = 10 << 30 // 10 GiB
)

type surfaceResourcesResponse struct {
	Schema       string                    `json:"schema"`
	MeasuredAt   string                    `json:"measured_at"`
	TotalBytes   int64                     `json:"total_bytes"`
	Truncated    bool                      `json:"truncated,omitempty"`
	Buckets      []surfaceResourceBucket   `json:"buckets"`
	TopWorktrees []surfaceWorktreeUsage    `json:"top_worktrees,omitempty"`
	Daemon         surfaceDaemonRuntimeStats `json:"daemon"`
	Warnings       []string                  `json:"warnings,omitempty"`
	RecentUIErrors []surfaceUIError          `json:"recent_ui_errors,omitempty"`
}

type surfaceResourceBucket struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Bytes      int64  `json:"bytes"`
	EntryCount int    `json:"entry_count,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
}

type surfaceWorktreeUsage struct {
	Name      string `json:"name"`
	Bytes     int64  `json:"bytes"`
	Truncated bool   `json:"truncated,omitempty"`
}

type surfaceDaemonRuntimeStats struct {
	HeapAllocBytes uint64 `json:"heap_alloc_bytes"`
	SysBytes       uint64 `json:"sys_bytes"`
	Goroutines     int    `json:"goroutines"`
	UptimeSeconds  int64  `json:"uptime_s"`
}

var daemonBootTime = time.Now()

func (d *Daemon) handleSurfaceResources(w http.ResponseWriter, r *http.Request, _ []string) {
	ctx, cancel := context.WithTimeout(r.Context(), resourceWalkBudget)
	defer cancel()
	resp := d.measureSurfaceResources(ctx)
	d.writeSurfaceJSON(w, r, http.StatusOK, surfaceResourcesSchema, resp)
}

func (d *Daemon) measureSurfaceResources(ctx context.Context) surfaceResourcesResponse {
	now := time.Now().UTC()
	var buckets []surfaceResourceBucket
	var warnings []string
	var totalBytes int64
	truncated := false
	remainingFiles := maxResourceWalkFiles

	addBucket := func(id, label string, size int64, count int, trunc bool) {
		buckets = append(buckets, surfaceResourceBucket{
			ID:         id,
			Label:      label,
			Bytes:      size,
			EntryCount: count,
			Truncated:  trunc,
		})
		totalBytes += size
		if trunc {
			truncated = true
		}
	}

	if d.cfg.DBPath != "" {
		dbBytes, dbCount := measureSQLiteFamily(d.cfg.DBPath)
		addBucket("world_db", "World DB (store + WAL)", dbBytes, dbCount, false)
		if dbBytes >= warnWorldDBBytes {
			warnings = append(warnings, fmt.Sprintf("world.db is %s (consider checkpointing or archiving old episodes)", formatResourceBytes(dbBytes)))
		}

		worldDir := filepath.Dir(d.cfg.DBPath)
		sessBytes, sessCount, sessTrunc := walkDirSize(ctx, filepath.Join(worldDir, "sessions"), &remainingFiles)
		addBucket("sessions", "Episode sessions & transcripts", sessBytes, sessCount, sessTrunc)

		ailangDir := filepath.Dir(worldDir)
		if filepath.Base(ailangDir) == ".ailang" {
			obsPath := filepath.Join(ailangDir, "state", "observatory.db")
			obsBytes, obsCount := measureSQLiteFamily(obsPath)
			if obsCount > 0 {
				addBucket("observatory_db", "AILANG Observatory DB", obsBytes, obsCount, false)
				if obsBytes >= warnObservatoryBytes {
					warnings = append(warnings, fmt.Sprintf("observatory.db is %s (run PRAGMA wal_checkpoint(TRUNCATE); VACUUM or remove if disposable)", formatResourceBytes(obsBytes)))
				}
			}
		}
	}

	if d.cfg.CredentialsPath != "" {
		credBytes, credCount := measureSQLiteFamily(d.cfg.CredentialsPath)
		addBucket("credentials_db", "Credentials DB", credBytes, credCount, false)
	}

	var topWorktrees []surfaceWorktreeUsage
	if d.cfg.WorkspaceRoot != "" {
		entries, err := os.ReadDir(d.cfg.WorkspaceRoot)
		var wtTotal int64
		wtTrunc := false
		wtCount := 0
		if err == nil {
			for _, e := range entries {
				if ctx.Err() != nil || remainingFiles <= 0 {
					wtTrunc = true
					break
				}
				if !e.IsDir() {
					continue
				}
				wtCount++
				sz, _, tr := walkDirSize(ctx, filepath.Join(d.cfg.WorkspaceRoot, e.Name()), &remainingFiles)
				wtTotal += sz
				if tr {
					wtTrunc = true
				}
				topWorktrees = append(topWorktrees, surfaceWorktreeUsage{
					Name:      e.Name(),
					Bytes:     sz,
					Truncated: tr,
				})
			}
		}
		sort.Slice(topWorktrees, func(i, j int) bool {
			if topWorktrees[i].Bytes != topWorktrees[j].Bytes {
				return topWorktrees[i].Bytes > topWorktrees[j].Bytes
			}
			return topWorktrees[i].Name < topWorktrees[j].Name
		})
		if len(topWorktrees) > 5 {
			topWorktrees = topWorktrees[:5]
		}
		addBucket("worktrees", "Episode worktrees", wtTotal, wtCount, wtTrunc)
		if wtTotal >= warnWorktreesBytes {
			warnings = append(warnings, fmt.Sprintf("Episode worktrees use %s across %d directories (prune finished worktrees to reclaim space)", formatResourceBytes(wtTotal), wtCount))
		}
	}

	if d.cfg.WorkspacePackageCache != "" {
		pkgBytes, pkgCount, pkgTrunc := walkDirSize(ctx, d.cfg.WorkspacePackageCache, &remainingFiles)
		addBucket("package_cache", "Workspace package cache", pkgBytes, pkgCount, pkgTrunc)
	}

	if totalBytes >= warnTotalWorldBytes {
		warnings = append(warnings, fmt.Sprintf("Total measured AILANG World storage is %s", formatResourceBytes(totalBytes)))
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	return surfaceResourcesResponse{
		Schema:       surfaceResourcesSchema,
		MeasuredAt:   now.Format(time.RFC3339),
		TotalBytes:   totalBytes,
		Truncated:    truncated,
		Buckets:      buckets,
		TopWorktrees: topWorktrees,
		Daemon: surfaceDaemonRuntimeStats{
			HeapAllocBytes: ms.HeapAlloc,
			SysBytes:       ms.Sys,
			Goroutines:     runtime.NumGoroutine(),
			UptimeSeconds:  int64(time.Since(daemonBootTime).Seconds()),
		},
		Warnings:       warnings,
		RecentUIErrors: d.uiErrors.snapshot(),
	}
}

func measureSQLiteFamily(base string) (int64, int) {
	var total int64
	count := 0
	for _, suffix := range []string{"", "-wal", "-shm"} {
		info, err := os.Lstat(base + suffix)
		if err == nil && info.Mode().IsRegular() {
			total += info.Size()
			count++
		}
	}
	return total, count
}

func walkDirSize(ctx context.Context, root string, budget *int) (int64, int, bool) {
	var total int64
	var files int
	truncated := false
	_ = filepath.WalkDir(root, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil {
			truncated = true
			return fs.SkipAll
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if budget != nil {
			if *budget <= 0 {
				truncated = true
				return fs.SkipAll
			}
			*budget--
		}
		if info, statErr := entry.Info(); statErr == nil && info.Mode().IsRegular() {
			total += info.Size()
			files++
		}
		return nil
	})
	return total, files, truncated
}

func formatResourceBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GiB", float64(n)/float64(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
