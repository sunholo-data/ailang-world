package daemon

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// packageRegistry is the staged worker registry. Its mutation handler runs
// under the coordinator's episode dispatch lock once the selector is enabled.
func (d *Daemon) packageRegistry(episodeID string, grants []broker.Capability) broker.Registry {
	w := d.workspace
	i := slices.IndexFunc(grants, func(g broker.Capability) bool { return broker.IsReservedGrantScope(g.Scope) })
	if !w.enabled() || i < 0 || broker.ValidatePackageWorkerGrantSet(grants) != nil {
		return nil
	}
	epRoot, ok := w.episodeRoot(episodeID)
	if !ok {
		return nil
	}
	scope := grants[i].Scope
	key := fmt.Sprintf("package-%x", sha256.Sum256([]byte(episodeID+"\x00"+scope)))
	cfg := broker.AilangToolConfig{Bin: w.bin, BinRef: w.binRef, PackageCacheDigest: w.packageCacheDigest,
		PolicyPath: filepath.Join(w.stateDir, "policies", key+".toml"), CacheDir: filepath.Join(w.stateDir, "cache", key)}
	entry, _ := w.packageTools.LoadOrStore(key, &broker.StagedPackageFileTool{Config: cfg, Prepare: func() error {
		if err := verifyArchivedTool(cfg.Bin, cfg.BinRef); err != nil {
			return err
		}
		if err := w.checkLockCoverage(episodeID, epRoot); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(cfg.PolicyPath), 0o700); err != nil {
			return err
		}
		return w.linkPackageCache(episodeID, cfg.CacheDir)
	}})
	mutation := broker.HandlerFunc(func(ctx context.Context, req broker.EffectRequest, body []byte) ([]byte, error) {
		refuse := func(reason string) ([]byte, error) {
			return nil, &broker.HandlerFailure{Class: broker.FailPackageScopeDenied, Detail: reason}
		}
		if req.Scope != scope {
			return refuse("scope-mismatch")
		}
		if root, ok := w.episodeRoot(episodeID); !ok || root != epRoot || !worktree.IsLinked(root) {
			return refuse("worktree")
		}
		moduleRoot, _ := w.sandboxRoot(episodeID, epRoot) // An unresolved root is empty and fails preflight.
		readCtx, cancel := context.WithTimeout(ctx, credentialBudget)
		defer cancel()
		rows, err := authority.ReadOnlyAt(d.credentialsPath).ListPackageReservations(readCtx, episodeID)
		if err != nil {
			return refuse("reservation-census")
		}
		var row store.PackageReservation
		subroots := make([]string, 0, len(rows))
		for _, candidate := range rows {
			subroots = append(subroots, strings.TrimPrefix(candidate.Scope, "package:"))
			if candidate.Scope == scope {
				row = candidate
			}
		}
		if row.Scope == "" {
			return refuse("reservation-missing")
		}
		var protected []string
		if w.exec != nil {
			binding, err := d.episodeBinding(episodeID)
			if err != nil {
				return nil, err
			}
			if profile, _ := w.exec.profileFor(episodeID, binding); profile != nil {
				protected = profile.Protected
			}
		}
		return entry.(*broker.StagedPackageFileTool).Execute(ctx, req, body, epRoot, moduleRoot, row, subroots, protected)
	})
	lazy := broker.HandlerFunc(func(ctx context.Context, req broker.EffectRequest, body []byte) ([]byte, error) {
		h, err := w.ailangFamily(episodeID, epRoot)
		if err != nil {
			return nil, err
		}
		return h.Execute(ctx, req, body)
	})
	var read broker.Handler = lazy
	if w.contextFor != nil {
		read = workspaceReadRouter{worktree: lazy, episode: w.contextFor(episodeID, epRoot), history: w.historyFor(episodeID, epRoot)}
	}
	return broker.Registry{broker.EffectWorkspaceWrite: mutation, broker.EffectWorkspaceDelete: mutation,
		broker.EffectWorkspaceRead: read, broker.EffectAilangDiscover: lazy}
}
