package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/appregistry"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const taskOutcomeV1 = "world/task-outcome/v1"

// Bounds for resolving declared app outputs inside an episode worktree.
// Variables (not consts) so tests can lower them without writing gigabytes.
var (
	reportOutputMaxFiles = 64
	reportOutputMaxBytes = int64(32 << 20)
	reportOutputMaxWalk  = 10000
)

// episodeStartApp extracts the pinned app metadata from an episode start's
// recorded launch preset bytes, or returns nil for non-app episodes.
func episodeStartApp(start *store.EpisodeStart) *ReportApp {
	if start == nil || start.Preset.Bytes == "" {
		return nil
	}
	var preset struct {
		App *ReportApp `json:"app"`
	}
	if json.Unmarshal([]byte(start.Preset.Bytes), &preset) != nil || preset.App == nil {
		return nil
	}
	if !appmanifest.NameOk(preset.App.Name) || preset.App.Version <= 0 {
		return nil
	}
	if preset.App.Manifest != "" {
		if _, err := hashref.Parse(preset.App.Manifest); err != nil {
			return nil
		}
	}
	return preset.App
}

// episodeOutputs resolves an app episode's declared output globs inside its
// worktree and pairs each output with its recorded finish check verdict.
// Missing manifests, absent worktrees, or non-app episodes return nil.
func (d *Daemon) episodeOutputs(ctx context.Context, episode string, app *ReportApp, finish *EpisodeFinish) []ReportOutput {
	if app == nil || app.Manifest == "" || d.store == nil || d.workspace == nil || d.workspace.root == "" {
		return nil
	}
	ref, err := hashref.Parse(app.Manifest)
	if err != nil {
		return nil
	}
	manifest, _, err := appregistry.ReadManifest(ctx, d.store, ref)
	if err != nil || len(manifest.Outputs) == 0 {
		return nil
	}
	epRoot, ok := d.workspace.episodeRoot(episode)
	if !ok {
		return nil
	}
	verdicts := d.finishCheckVerdicts(ctx, episode, finish)
	return resolveAppOutputs(ctx, epRoot, manifest.Outputs, verdicts)
}

// finishCheckVerdicts reads each world/task-outcome/v1 ref recorded on finish
// and maps check name -> "passed" | "failed".
func (d *Daemon) finishCheckVerdicts(ctx context.Context, episode string, finish *EpisodeFinish) map[string]string {
	if finish == nil || len(finish.Checks) == 0 || d.reads == nil {
		return nil
	}
	verdicts := make(map[string]string, len(finish.Checks))
	for _, refText := range finish.Checks {
		ref, err := hashref.Parse(refText)
		if err != nil {
			continue
		}
		obj, ok, err := d.reads.GetObject(ctx, ref)
		if err != nil || !ok || obj.SemanticID != taskOutcomeV1 {
			continue
		}
		var o struct {
			EpisodeID string `json:"episodeId"`
			Task      string `json:"task"`
			Outcome   struct {
				Class string `json:"class"`
			} `json:"outcome"`
		}
		if json.Unmarshal(obj.Payload, &o) != nil || o.Task == "" {
			continue
		}
		if o.EpisodeID != "" && o.EpisodeID != episode {
			continue
		}
		if o.Outcome.Class == "PASS" {
			verdicts[o.Task] = "passed"
		} else {
			verdicts[o.Task] = "failed"
		}
	}
	return verdicts
}

// resolveAppOutputs walks worktree safely (never following symlinks, never
// entering .git, bounded by entry/file/byte caps) and hashes files matching
// any declared app output glob.
func resolveAppOutputs(ctx context.Context, worktree string, decls []appmanifest.Output, verdicts map[string]string) []ReportOutput {
	if worktree == "" || len(decls) == 0 {
		return nil
	}
	rootClean := filepath.Clean(worktree)
	rootPrefix := rootClean + string(filepath.Separator)

	var out []ReportOutput
	walked := 0
	_ = filepath.WalkDir(rootClean, func(full string, d fs.DirEntry, err error) error {
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		walked++
		if walked > reportOutputMaxWalk {
			return filepath.SkipAll
		}
		if full == rootClean {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		relOS, err := filepath.Rel(rootClean, full)
		if err != nil || !filepath.IsLocal(relOS) {
			return nil
		}
		rel := filepath.ToSlash(relOS)
		decl, matched := matchingOutputDecl(decls, rel)
		if !matched {
			return nil
		}
		if len(out) >= reportOutputMaxFiles {
			return filepath.SkipAll
		}
		sum, size, ok := hashWorktreeFile(rootPrefix, full)
		if !ok {
			return nil
		}
		rec := ReportOutput{
			Path:   rel,
			SHA256: sum,
			Bytes:  size,
		}
		if decl.Check != "" {
			rec.Check = decl.Check
			if v, has := verdicts[decl.Check]; has {
				rec.CheckResult = v
			} else {
				rec.CheckResult = "not_run"
			}
		}
		out = append(out, rec)
		return nil
	})
	if len(out) == 0 {
		return nil
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func matchingOutputDecl(decls []appmanifest.Output, rel string) (appmanifest.Output, bool) {
	for _, decl := range decls {
		if decl.Kind != "file" {
			continue
		}
		if matchOutputGlob(decl.Glob, rel) {
			return decl, true
		}
	}
	return appmanifest.Output{}, false
}

// hashWorktreeFile verifies full resolves without symlinks inside rootPrefix,
// opens it with O_NOFOLLOW, and hashes up to reportOutputMaxBytes.
func hashWorktreeFile(rootPrefix, full string) (string, int64, bool) {
	if !strings.HasPrefix(full, rootPrefix) {
		return "", 0, false
	}
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil || resolved != full || !strings.HasPrefix(resolved, rootPrefix) {
		return "", 0, false
	}
	f, err := os.OpenFile(full, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return "", 0, false
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > reportOutputMaxBytes {
		return "", 0, false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, reportOutputMaxBytes+1))
	if err != nil || n > reportOutputMaxBytes {
		return "", 0, false
	}
	return hex.EncodeToString(h.Sum(nil)), n, true
}

// matchOutputGlob matches a slash-separated relative path against an app
// output glob, supporting "**" across zero or more path segments as well as
// path.Match wildcards within a segment.
func matchOutputGlob(pattern, rel string) bool {
	if pattern == "" || rel == "" {
		return false
	}
	patParts := strings.Split(pattern, "/")
	pathParts := strings.Split(rel, "/")
	pLen, sLen := len(patParts), len(pathParts)
	dp := make([][]bool, pLen+1)
	for i := range dp {
		dp[i] = make([]bool, sLen+1)
	}
	dp[pLen][sLen] = true
	for pi := pLen - 1; pi >= 0; pi-- {
		if patParts[pi] == "**" {
			dp[pi][sLen] = dp[pi+1][sLen]
		}
		for si := sLen - 1; si >= 0; si-- {
			if patParts[pi] == "**" {
				dp[pi][si] = dp[pi+1][si] || dp[pi][si+1]
				continue
			}
			ok, err := path.Match(patParts[pi], pathParts[si])
			if err == nil && ok {
				dp[pi][si] = dp[pi+1][si+1]
			}
		}
	}
	return dp[0][0]
}
