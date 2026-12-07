package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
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

// OutcomeCost is the optional cost section of world/task-outcome/v1 and
// world/episode-report/v1. Fields are declared in json-name order so
// encoding/json emits sorted keys for canonical outcome payloads.
type OutcomeCost struct {
	BilledUSD      float64  `json:"billed_usd"`
	BillingSource  string   `json:"billing_source"`
	GradingCostUSD *float64 `json:"grading_cost_usd,omitempty"`
	ListPriceUSD   float64  `json:"list_price_usd"`
	ModelCalls     int     `json:"model_calls"`
	TokensCached   int64   `json:"tokens_cached"`
	TokensIn       int64   `json:"tokens_in"`
	TokensOut      int64   `json:"tokens_out"`
}

// Validate checks that all OutcomeCost fields are non-negative, finite, and
// use a recognized billing_source.
func (c *OutcomeCost) Validate() error {
	if c == nil {
		return nil
	}
	if c.TokensIn < 0 {
		return fmt.Errorf("cost.tokens_in must be >= 0 (got %d)", c.TokensIn)
	}
	if c.TokensOut < 0 {
		return fmt.Errorf("cost.tokens_out must be >= 0 (got %d)", c.TokensOut)
	}
	if c.TokensCached < 0 {
		return fmt.Errorf("cost.tokens_cached must be >= 0 (got %d)", c.TokensCached)
	}
	if c.ModelCalls < 0 {
		return fmt.Errorf("cost.model_calls must be >= 0 (got %d)", c.ModelCalls)
	}
	if math.IsNaN(c.ListPriceUSD) || math.IsInf(c.ListPriceUSD, 0) || c.ListPriceUSD < 0 {
		return fmt.Errorf("cost.list_price_usd must be finite and >= 0 (got %v)", c.ListPriceUSD)
	}
	if math.IsNaN(c.BilledUSD) || math.IsInf(c.BilledUSD, 0) || c.BilledUSD < 0 {
		return fmt.Errorf("cost.billed_usd must be finite and >= 0 (got %v)", c.BilledUSD)
	}
	if c.GradingCostUSD != nil && (math.IsNaN(*c.GradingCostUSD) || math.IsInf(*c.GradingCostUSD, 0) || *c.GradingCostUSD < 0) {
		return fmt.Errorf("cost.grading_cost_usd must be finite and >= 0 (got %v)", *c.GradingCostUSD)
	}
	switch c.BillingSource {
	case "", "metered", "flat-rate", "unknown":
	default:
		return fmt.Errorf("cost.billing_source %q must be empty, metered, flat-rate, or unknown", c.BillingSource)
	}
	return nil
}

// reportOutcomeScanMax bounds how many world/task-outcome/v1 objects an
// episode report scans when aggregating cost across the store.
var reportOutcomeScanMax = 2000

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

// episodeOutcomeCost aggregates optional cost sections from world/task-outcome/v1
// objects belonging to episode (referenced by finish.Checks or indexed by
// semantic ID). Returns nil when no valid cost section is recorded.
func (d *Daemon) episodeOutcomeCost(ctx context.Context, episode string, finish *EpisodeFinish) *OutcomeCost {
	if d.reads == nil || episode == "" {
		return nil
	}
	seen := make(map[hashref.HashRef]struct{})
	var agg OutcomeCost
	found := false

	addObj := func(obj store.Object, allowEmptyEpisode bool) {
		if obj.SemanticID != taskOutcomeV1 {
			return
		}
		if _, dup := seen[obj.Hash]; dup {
			return
		}
		seen[obj.Hash] = struct{}{}
		var o struct {
			EpisodeID string       `json:"episodeId"`
			Cost      *OutcomeCost `json:"cost"`
		}
		if json.Unmarshal(obj.Payload, &o) != nil || o.Cost == nil {
			return
		}
		if o.EpisodeID != episode && !(allowEmptyEpisode && o.EpisodeID == "") {
			return
		}
		if o.Cost.Validate() != nil {
			return
		}
		if !found {
			agg = *o.Cost
			found = true
			return
		}
		agg.TokensIn += o.Cost.TokensIn
		agg.TokensOut += o.Cost.TokensOut
		agg.TokensCached += o.Cost.TokensCached
		agg.ModelCalls += o.Cost.ModelCalls
		agg.ListPriceUSD += o.Cost.ListPriceUSD
		agg.BilledUSD += o.Cost.BilledUSD
		if o.Cost.GradingCostUSD != nil {
			if agg.GradingCostUSD == nil {
				v := *o.Cost.GradingCostUSD
				agg.GradingCostUSD = &v
			} else {
				*agg.GradingCostUSD += *o.Cost.GradingCostUSD
			}
		}
		if o.Cost.BillingSource != "" {
			if agg.BillingSource == "" {
				agg.BillingSource = o.Cost.BillingSource
			} else if agg.BillingSource != o.Cost.BillingSource {
				agg.BillingSource = "unknown"
			}
		}
	}

	if finish != nil {
		for _, refText := range finish.Checks {
			ref, err := hashref.Parse(refText)
			if err != nil {
				continue
			}
			obj, ok, err := d.reads.GetObject(ctx, ref)
			if err != nil || !ok {
				continue
			}
			addObj(obj, true)
		}
	}

	after := ""
	scanned := 0
	for scanned < reportOutcomeScanMax {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		pageSize := store.MaxSemanticIDPage
		if rem := reportOutcomeScanMax - scanned; rem < pageSize {
			pageSize = rem
		}
		page, err := d.reads.ObjectsBySemanticID(ctx, taskOutcomeV1, after, pageSize)
		if err != nil || len(page) == 0 {
			break
		}
		for _, meta := range page {
			after = meta.Hash.String()
			scanned++
			if _, dup := seen[meta.Hash]; dup {
				continue
			}
			obj, ok, err := d.reads.GetObject(ctx, meta.Hash)
			if err != nil || !ok {
				continue
			}
			addObj(obj, false)
		}
		if len(page) < pageSize {
			break
		}
	}

	if !found {
		return nil
	}
	return &agg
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
