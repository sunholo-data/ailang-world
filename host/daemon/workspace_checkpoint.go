package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/projection"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const (
	checkpointRefPrefix = "refs/world-checkpoints/"
	emptyGitTreeSHA     = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

	maxCheckpointLabelRunes = 80
	maxRestorePathsListed   = 50
	defaultDiffMaxChars     = 8000
	maxDiffMaxChars         = 16000
	minDiffMaxChars         = 256
	maxSummaryCheckpoints   = 10
	maxSummaryModifiedFiles = 30
	defaultSummaryFailures  = 5
	maxSummaryFailures      = 10
	maxFailureReasonRunes   = 160

	workspaceCheckpointRequestV1 = "world/workspace-checkpoint-request/v1"
	workspaceCheckpointResultV1  = "world/workspace-checkpoint-result/v1"
)

var checkpointIDPattern = regexp.MustCompile(`^cp-([0-9]{3,})-([a-f0-9]{6,12})$`)

type checkpointInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	SHA   string `json:"sha"`
	seq   int
}

type summaryFailure struct {
	Entry  int64  `json:"entry"`
	Tool   string `json:"tool"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type daemonWorkspaceCheckpointProvider struct {
	d *Daemon
}

func (d *Daemon) workspaceCheckpointProvider() projection.WorkspaceCheckpointProvider {
	return &daemonWorkspaceCheckpointProvider{d: d}
}

func (p *daemonWorkspaceCheckpointProvider) hasLocalWorkspace() bool {
	return p != nil && p.d != nil && p.d.workspace != nil && p.d.workspace.root != ""
}

func (p *daemonWorkspaceCheckpointProvider) CanWriteCheckpoints(binding *authority.SessionBinding) bool {
	if !p.hasLocalWorkspace() || binding == nil {
		return false
	}
	dec := broker.Allows(
		broker.NewCapabilitySnapshot(binding.Caps, time.Now().Unix()),
		broker.Requirement{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Cost: 0},
	)
	return dec.Allowed
}

func (p *daemonWorkspaceCheckpointProvider) CanReadCheckpoints(binding *authority.SessionBinding) bool {
	if !p.hasLocalWorkspace() || binding == nil {
		return false
	}
	dec := broker.Allows(
		broker.NewCapabilitySnapshot(binding.Caps, time.Now().Unix()),
		broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Cost: 0},
	)
	return dec.Allowed
}

// episodeProtected returns the episode's canonical protected patterns (if an
// exec profile is configured for the episode).
func (w *workspaceTools) episodeProtected(episodeID string) ([]string, error) {
	if w == nil || w.exec == nil {
		return nil, nil
	}
	var b execBinding
	if w.bindingFor != nil {
		var err error
		if b, err = w.bindingFor(episodeID); err != nil {
			return nil, err
		}
	}
	if profile, _ := w.exec.profileFor(episodeID, b); profile != nil {
		return profile.Protected, nil
	}
	return nil, nil
}

func marshalCheckpointRefusal(reason string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"ok":      false,
		"refused": reason,
	})
}

func sanitizeCheckpointLabel(raw string) string {
	var b strings.Builder
	runes := 0
	for _, r := range strings.TrimSpace(raw) {
		if r < 0x20 || r == 0x7f {
			if r == '\t' || r == '\n' || r == '\r' {
				r = ' '
			} else {
				continue
			}
		}
		if runes >= maxCheckpointLabelRunes {
			break
		}
		b.WriteRune(r)
		runes++
	}
	return strings.TrimSpace(b.String())
}

func truncateCheckpointRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= maxRunes {
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

func validateCheckpointID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if !checkpointIDPattern.MatchString(id) {
		return "", errors.New(`invalid "checkpoint_id" (expected format cp-001-<hex>)`)
	}
	return id, nil
}

func validateCheckpointPathFilter(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	cleaned, err := validateWorkspaceBlobPath(raw)
	if err != nil {
		var berr *workspaceBlobError
		if errors.As(err, &berr) {
			return "", errors.New(berr.reason)
		}
		return "", err
	}
	return cleaned, nil
}

func (d *Daemon) authorizeEpisodeEffect(
	ctx context.Context,
	binding *authority.SessionBinding,
	effect, scope string,
	now int64,
) (broker.Decision, []broker.Capability, error) {
	spend, err := d.store.EffectSpend(ctx, binding.EpisodeID)
	if err != nil {
		return broker.Decision{}, nil, fmt.Errorf("daemon: read effect spend: %w", err)
	}
	seeded := make([]broker.Capability, len(binding.Caps))
	copy(seeded, binding.Caps)
	for i := range seeded {
		if spent := spend[store.EffectKey{Effect: seeded[i].Effect, Scope: seeded[i].Scope}]; spent > 0 {
			seeded[i].Budget = max(seeded[i].Budget-spent, 0)
		}
	}
	dec := broker.Allows(
		broker.NewCapabilitySnapshot(seeded, now),
		broker.Requirement{Effect: effect, Scope: scope, Cost: 1},
	)
	return dec, seeded, nil
}

func computeRemainingBudgets(seeded []broker.Capability, debitedEffect, debitedScope string) map[string]int64 {
	remaining := make(map[string]int64, len(seeded))
	for _, g := range seeded {
		b := g.Budget
		if g.Effect == debitedEffect && g.Scope == debitedScope {
			b = max(b-1, 0)
		}
		key := g.Effect
		if g.Scope != "" {
			key += "@" + g.Scope
		}
		if prev, ok := remaining[key]; !ok || b > prev {
			remaining[key] = b
		}
	}
	return remaining
}

func (d *Daemon) recordCheckpointEffect(
	ctx context.Context,
	episodeID, effect, opKind string,
	reqObj, resObj map[string]any,
	budgetBefore, budgetAfter, now int64,
) error {
	reqPayload, err := json.Marshal(reqObj)
	if err != nil {
		return fmt.Errorf("daemon: encode %s request: %w", opKind, err)
	}
	reqRef := hashref.SumSHA256(reqPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          reqRef,
		InterfaceHash: hashref.SumSHA256([]byte(workspaceCheckpointRequestV1)),
		SemanticID:    workspaceCheckpointRequestV1,
		Provenance:    "daemon:" + opKind,
		Payload:       reqPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store %s request: %w", opKind, err)
	}

	resPayload, err := json.Marshal(resObj)
	if err != nil {
		return fmt.Errorf("daemon: encode %s result: %w", opKind, err)
	}
	resRef := hashref.SumSHA256(resPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          resRef,
		InterfaceHash: hashref.SumSHA256([]byte(workspaceCheckpointResultV1)),
		SemanticID:    workspaceCheckpointResultV1,
		Provenance:    "daemon:" + opKind,
		Payload:       resPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store %s result: %w", opKind, err)
	}

	invID, _, err := d.store.AppendNextEffectIntent(ctx, episodeID, store.EffectIntent{
		EpisodeID:   episodeID,
		Effect:      effect,
		Scope:       broker.WorkspaceScope,
		Cost:        1,
		RequestRef:  reqRef,
		LogicalTime: now,
	})
	if err != nil {
		return fmt.Errorf("daemon: append %s intent: %w", opKind, err)
	}

	recPayload := broker.EncodeRecord(broker.EffectRecord{
		Effect:       effect,
		Scope:        broker.WorkspaceScope,
		Cost:         1,
		BudgetBefore: budgetBefore,
		BudgetAfter:  budgetAfter,
		Allowed:      true,
		Failed:       false,
		RequestRef:   reqRef,
		ResultRef:    resRef,
	})
	recRef := hashref.SumSHA256(recPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          recRef,
		InterfaceHash: hashref.SumSHA256([]byte(broker.EffectRecordV1)),
		SemanticID:    broker.EffectRecordV1,
		Provenance:    "daemon:" + opKind,
		Payload:       recPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store %s record: %w", opKind, err)
	}

	if _, _, err := d.store.AppendEffectOutcome(ctx, invID, store.EffectOutcome{
		InvocationID: invID,
		Status:       "succeeded",
		RecordRef:    recRef,
		LogicalTime:  now,
	}); err != nil {
		return fmt.Errorf("daemon: append %s outcome: %w", opKind, err)
	}
	return nil
}

func checkpointRefNamespace(episodeID string) string {
	return checkpointRefPrefix + episodeID + "/"
}

func checkpointRefName(episodeID, cpID string) string {
	return checkpointRefNamespace(episodeID) + cpID
}

func listEpisodeCheckpoints(ctx context.Context, epRoot, episodeID string) ([]checkpointInfo, error) {
	prefix := checkpointRefNamespace(episodeID)
	out, err := worktree.Output(ctx, "git", []string{
		"-C", epRoot,
		"for-each-ref",
		"--format=%(refname)%00%(objectname)%00%(contents:subject)",
		prefix,
	})
	if err != nil {
		return nil, err
	}
	var list []checkpointInfo
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\x00", 3)
		if len(parts) < 2 {
			continue
		}
		refName := parts[0]
		sha := strings.TrimSpace(parts[1])
		label := ""
		if len(parts) == 3 {
			label = strings.TrimSpace(parts[2])
		}
		if !strings.HasPrefix(refName, prefix) {
			continue
		}
		cpID := strings.TrimPrefix(refName, prefix)
		m := checkpointIDPattern.FindStringSubmatch(cpID)
		if m == nil {
			continue
		}
		seq, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		list = append(list, checkpointInfo{
			ID:    cpID,
			Label: label,
			SHA:   sha,
			seq:   seq,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].seq != list[j].seq {
			return list[i].seq < list[j].seq
		}
		return list[i].ID < list[j].ID
	})
	if list == nil {
		list = []checkpointInfo{}
	}
	return list, nil
}

func snapshotWorktreeTree(ctx context.Context, epRoot string) (string, error) {
	tmpDir, err := os.MkdirTemp("", "world-cp-idx-*")
	if err != nil {
		return "", fmt.Errorf("create temp index dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	tmpIndex := filepath.Join(tmpDir, "index")
	env := append(worktree.Env(os.Environ()), "GIT_INDEX_FILE="+tmpIndex)
	if _, err := worktree.RunIsolated(ctx, "git", []string{"-C", epRoot, "add", "-A"}, env, nil); err != nil {
		return "", fmt.Errorf("stage worktree snapshot: %w", err)
	}
	treeOut, err := worktree.RunIsolated(ctx, "git", []string{"-C", epRoot, "write-tree"}, env, nil)
	if err != nil {
		return "", fmt.Errorf("write worktree snapshot tree: %w", err)
	}
	treeSHA := strings.TrimSpace(treeOut)
	if treeSHA == "" {
		return "", errors.New("empty tree sha from git write-tree")
	}
	return treeSHA, nil
}

func resolveHeadCommitOrEmptyTree(ctx context.Context, epRoot string) (sha string, hasCommit bool) {
	out, err := worktree.Output(ctx, "git", []string{"-C", epRoot, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"})
	if err == nil {
		if s := strings.TrimSpace(out); s != "" {
			return s, true
		}
	}
	return emptyGitTreeSHA, false
}

func resolveEpisodeCheckpointCommit(ctx context.Context, epRoot, episodeID, cpID string) (string, bool) {
	ref := checkpointRefName(episodeID, cpID)
	out, err := worktree.Output(ctx, "git", []string{"-C", epRoot, "rev-parse", "--verify", "--quiet", ref + "^{commit}"})
	if err != nil {
		return "", false
	}
	sha := strings.TrimSpace(out)
	return sha, sha != ""
}

func parseNulSeparatedStrings(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "\x00")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func diffTreeChangedPaths(ctx context.Context, epRoot, baseSHA, targetSHA, pathFilter string) ([]string, error) {
	args := []string{"-C", epRoot, "-c", "core.quotePath=false", "diff-tree", "-r", "--no-commit-id", "--name-only", "-z", baseSHA, targetSHA}
	if pathFilter != "" {
		args = append(args, "--", pathFilter)
	}
	out, err := worktree.Output(ctx, "git", args)
	if err != nil {
		return nil, err
	}
	return parseNulSeparatedStrings(out), nil
}

func hasGitSegment(rel string) bool {
	for _, seg := range strings.Split(path.Clean(rel), "/") {
		if strings.EqualFold(seg, ".git") {
			return true
		}
	}
	return false
}

// CreateCheckpoint implements the `workspace-checkpoint` MCP tool.
func (p *daemonWorkspaceCheckpointProvider) CreateCheckpoint(
	ctx context.Context,
	binding *authority.SessionBinding,
	args map[string]any,
) ([]byte, map[string]int64, error) {
	for k := range args {
		if k != "label" {
			out, mErr := marshalCheckpointRefusal(fmt.Sprintf("unknown argument %q", k))
			return out, nil, mErr
		}
	}
	var label string
	if raw, exists := args["label"]; exists && raw != nil {
		s, ok := raw.(string)
		if !ok {
			out, mErr := marshalCheckpointRefusal(`argument "label" must be a string`)
			return out, nil, mErr
		}
		label = sanitizeCheckpointLabel(s)
	}

	release, err := p.d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	now := time.Now().Unix()
	dec, seeded, err := p.d.authorizeEpisodeEffect(ctx, binding, broker.EffectWorkspaceWrite, broker.WorkspaceScope, now)
	if err != nil {
		return nil, nil, err
	}
	if !dec.Allowed {
		out, mErr := marshalCheckpointRefusal(fmt.Sprintf("Workspace.Write not authorized (%s)", dec.Label))
		return out, nil, mErr
	}

	epRoot, ok := p.d.workspace.episodeRoot(binding.EpisodeID)
	if !ok {
		out, mErr := marshalCheckpointRefusal("episode worktree not found")
		return out, nil, mErr
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", epRoot, "rev-parse", "--is-inside-work-tree"}); err != nil {
		out, mErr := marshalCheckpointRefusal("episode workspace is not a git worktree")
		return out, nil, mErr
	}

	treeSHA, err := snapshotWorktreeTree(ctx, epRoot)
	if err != nil {
		return nil, nil, err
	}

	existing, err := listEpisodeCheckpoints(ctx, epRoot, binding.EpisodeID)
	if err != nil {
		return nil, nil, fmt.Errorf("list episode checkpoints: %w", err)
	}
	nextSeq := 1
	var prevSHA string
	hasPrevCommit := false
	if len(existing) > 0 {
		last := existing[len(existing)-1]
		nextSeq = last.seq + 1
		prevSHA = last.SHA
		hasPrevCommit = true
	} else {
		prevSHA, hasPrevCommit = resolveHeadCommitOrEmptyTree(ctx, epRoot)
	}

	changedPaths, err := diffTreeChangedPaths(ctx, epRoot, prevSHA, treeSHA, "")
	if err != nil {
		return nil, nil, fmt.Errorf("compute checkpoint changed files: %w", err)
	}

	commitArgs := []string{"-C", epRoot, "commit-tree", treeSHA}
	if hasPrevCommit {
		commitArgs = append(commitArgs, "-p", prevSHA)
	}
	commitArgs = append(commitArgs, "-m", label)
	commitEnv := append(
		worktree.Env(os.Environ()),
		"GIT_AUTHOR_NAME=ailang-world",
		"GIT_AUTHOR_EMAIL=world@ailang.local",
		"GIT_COMMITTER_NAME=ailang-world",
		"GIT_COMMITTER_EMAIL=world@ailang.local",
	)
	commitOut, err := worktree.RunIsolated(ctx, "git", commitArgs, commitEnv, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("create checkpoint commit: %w", err)
	}
	commitSHA := strings.TrimSpace(commitOut)
	if len(commitSHA) < 8 {
		return nil, nil, fmt.Errorf("unexpected checkpoint commit sha %q", commitSHA)
	}

	cpID := fmt.Sprintf("cp-%03d-%s", nextSeq, commitSHA[:8])
	refName := checkpointRefName(binding.EpisodeID, cpID)
	if _, err := worktree.Output(ctx, "git", []string{"-C", epRoot, "update-ref", refName, commitSHA}); err != nil {
		return nil, nil, fmt.Errorf("persist checkpoint ref: %w", err)
	}

	createdAt := time.Unix(now, 0).UTC().Format(time.RFC3339)
	if err := p.d.recordCheckpointEffect(
		ctx,
		binding.EpisodeID,
		broker.EffectWorkspaceWrite,
		"workspace-checkpoint",
		map[string]any{"op": "workspace-checkpoint", "label": label},
		map[string]any{"ok": true, "checkpoint_id": cpID, "sha": commitSHA, "files_changed": len(changedPaths)},
		dec.Remaining+1,
		dec.Remaining,
		now,
	); err != nil {
		return nil, nil, err
	}

	remaining := computeRemainingBudgets(seeded, broker.EffectWorkspaceWrite, broker.WorkspaceScope)
	payload, err := json.Marshal(map[string]any{
		"ok":            true,
		"checkpoint_id": cpID,
		"label":         label,
		"files_changed": len(changedPaths),
		"sha":           commitSHA,
		"created_at":    createdAt,
	})
	return payload, remaining, err
}

// RestoreCheckpoint implements the `workspace-restore` MCP tool.
func (p *daemonWorkspaceCheckpointProvider) RestoreCheckpoint(
	ctx context.Context,
	binding *authority.SessionBinding,
	args map[string]any,
) ([]byte, map[string]int64, error) {
	for k := range args {
		if k != "checkpoint_id" {
			out, mErr := marshalCheckpointRefusal(fmt.Sprintf("unknown argument %q", k))
			return out, nil, mErr
		}
	}
	rawID, ok := args["checkpoint_id"].(string)
	if !ok || strings.TrimSpace(rawID) == "" {
		out, mErr := marshalCheckpointRefusal(`missing required string argument "checkpoint_id"`)
		return out, nil, mErr
	}
	cpID, err := validateCheckpointID(rawID)
	if err != nil {
		out, mErr := marshalCheckpointRefusal(err.Error())
		return out, nil, mErr
	}

	release, err := p.d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	now := time.Now().Unix()
	dec, seeded, err := p.d.authorizeEpisodeEffect(ctx, binding, broker.EffectWorkspaceWrite, broker.WorkspaceScope, now)
	if err != nil {
		return nil, nil, err
	}
	if !dec.Allowed {
		out, mErr := marshalCheckpointRefusal(fmt.Sprintf("Workspace.Write not authorized (%s)", dec.Label))
		return out, nil, mErr
	}

	epRoot, ok := p.d.workspace.episodeRoot(binding.EpisodeID)
	if !ok {
		out, mErr := marshalCheckpointRefusal("episode worktree not found")
		return out, nil, mErr
	}

	cpSHA, found := resolveEpisodeCheckpointCommit(ctx, epRoot, binding.EpisodeID, cpID)
	if !found {
		out, mErr := marshalCheckpointRefusal(fmt.Sprintf("checkpoint %q not found for this episode", cpID))
		return out, nil, mErr
	}

	protected, err := p.d.workspace.episodeProtected(binding.EpisodeID)
	if err != nil {
		out, mErr := marshalCheckpointRefusal("episode policy binding error")
		return out, nil, mErr
	}

	curTreeSHA, err := snapshotWorktreeTree(ctx, epRoot)
	if err != nil {
		return nil, nil, err
	}

	// diff-tree <cpSHA> <curTreeSHA>:
	//   A -> present in current worktree, absent in checkpoint => remove
	//   M/T/D -> modified or deleted since checkpoint => restore from checkpoint
	nsOut, err := worktree.Output(ctx, "git", []string{
		"-C", epRoot, "-c", "core.quotePath=false",
		"diff-tree", "-r", "--no-commit-id", "--name-status", "--no-renames", "-z",
		cpSHA, curTreeSHA,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("diff checkpoint against current worktree: %w", err)
	}

	tokens := parseNulSeparatedStrings(nsOut)
	var toRestore []string
	var toRemove []string
	for i := 0; i+1 < len(tokens); i += 2 {
		status := tokens[i]
		rel := tokens[i+1]
		if rel == "" || hasGitSegment(rel) {
			continue
		}
		if len(protected) > 0 && broker.MatchProtected(protected, rel) {
			continue
		}
		if strings.HasPrefix(status, "A") {
			toRemove = append(toRemove, rel)
		} else {
			toRestore = append(toRestore, rel)
		}
	}

	// Remove files added after the checkpoint (strictly confined to epRoot).
	for _, rel := range toRemove {
		if err := removeConfinedWorktreePath(epRoot, rel); err != nil {
			return nil, nil, fmt.Errorf("remove post-checkpoint file %q: %w", rel, err)
		}
	}

	// Restore modified/deleted files using a temporary index loaded from cpSHA
	// so the episode worktree's real git index is not disturbed.
	if len(toRestore) > 0 {
		if err := restorePathsFromCommit(ctx, epRoot, cpSHA, toRestore); err != nil {
			return nil, nil, err
		}
	}

	totalReverted := len(toRestore) + len(toRemove)
	truncated := false
	restoredOut := toRestore
	if restoredOut == nil {
		restoredOut = []string{}
	}
	if len(restoredOut) > maxRestorePathsListed {
		restoredOut = restoredOut[:maxRestorePathsListed]
		truncated = true
	}
	removedOut := toRemove
	if removedOut == nil {
		removedOut = []string{}
	}
	if len(removedOut) > maxRestorePathsListed {
		removedOut = removedOut[:maxRestorePathsListed]
		truncated = true
	}

	if err := p.d.recordCheckpointEffect(
		ctx,
		binding.EpisodeID,
		broker.EffectWorkspaceWrite,
		"workspace-restore",
		map[string]any{"op": "workspace-restore", "checkpoint_id": cpID},
		map[string]any{"ok": true, "checkpoint_id": cpID, "total_reverted": totalReverted},
		dec.Remaining+1,
		dec.Remaining,
		now,
	); err != nil {
		return nil, nil, err
	}

	remaining := computeRemainingBudgets(seeded, broker.EffectWorkspaceWrite, broker.WorkspaceScope)
	payload, err := json.Marshal(map[string]any{
		"ok":             true,
		"checkpoint_id":  cpID,
		"restored_paths": restoredOut,
		"removed_paths":  removedOut,
		"total_reverted": totalReverted,
		"truncated":      truncated,
	})
	return payload, remaining, err
}

func removeConfinedWorktreePath(epRoot, rel string) error {
	clean := path.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || hasGitSegment(clean) {
		return fmt.Errorf("unsafe worktree relative path %q", rel)
	}
	cur := epRoot
	segs := strings.Split(clean, "/")
	for i, seg := range segs {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if i < len(segs)-1 && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to traverse symlink at %q", seg)
		}
	}
	if err := os.Remove(cur); err != nil && !os.IsNotExist(err) {
		return err
	}
	// Prune now-empty parent directories inside epRoot.
	dir := filepath.Dir(cur)
	prefix := epRoot + string(filepath.Separator)
	for dir != epRoot && strings.HasPrefix(dir, prefix) {
		if err := os.Remove(dir); err != nil {
			break
		}
		dir = filepath.Dir(dir)
	}
	return nil
}

func restorePathsFromCommit(ctx context.Context, epRoot, cpSHA string, relPaths []string) error {
	tmpDir, err := os.MkdirTemp("", "world-cp-restore-*")
	if err != nil {
		return fmt.Errorf("create temp restore index dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	tmpIndex := filepath.Join(tmpDir, "index")
	env := append(worktree.Env(os.Environ()), "GIT_INDEX_FILE="+tmpIndex)
	if _, err := worktree.RunIsolated(ctx, "git", []string{"-C", epRoot, "read-tree", cpSHA}, env, nil); err != nil {
		return fmt.Errorf("read checkpoint tree into temp index: %w", err)
	}

	// If any target path is currently a directory where the checkpoint stores a
	// file, remove the conflicting directory before checkout-index.
	for _, rel := range relPaths {
		target := filepath.Join(epRoot, filepath.FromSlash(rel))
		if info, err := os.Lstat(target); err == nil && info.IsDir() {
			if err := os.RemoveAll(target); err != nil {
				return fmt.Errorf("clear conflicting directory %q: %w", rel, err)
			}
		}
	}

	const batchSize = 200
	for start := 0; start < len(relPaths); start += batchSize {
		end := min(start+batchSize, len(relPaths))
		args := make([]string, 0, 5+(end-start))
		args = append(args, "-C", epRoot, "checkout-index", "-f", "--")
		args = append(args, relPaths[start:end]...)
		if _, err := worktree.RunIsolated(ctx, "git", args, env, nil); err != nil {
			return fmt.Errorf("checkout-index restore batch: %w", err)
		}
	}
	return nil
}

// DiffCheckpoint implements the `workspace-checkpoint-diff` MCP tool.
func (p *daemonWorkspaceCheckpointProvider) DiffCheckpoint(
	ctx context.Context,
	binding *authority.SessionBinding,
	args map[string]any,
) ([]byte, map[string]int64, error) {
	for k := range args {
		switch k {
		case "since_checkpoint_id", "path", "max_chars":
		default:
			out, mErr := marshalCheckpointRefusal(fmt.Sprintf("unknown argument %q", k))
			return out, nil, mErr
		}
	}

	var sinceID string
	if raw, exists := args["since_checkpoint_id"]; exists && raw != nil {
		s, ok := raw.(string)
		if !ok {
			out, mErr := marshalCheckpointRefusal(`argument "since_checkpoint_id" must be a string`)
			return out, nil, mErr
		}
		if strings.TrimSpace(s) != "" {
			id, err := validateCheckpointID(s)
			if err != nil {
				out, mErr := marshalCheckpointRefusal(err.Error())
				return out, nil, mErr
			}
			sinceID = id
		}
	}

	var pathFilter string
	if raw, exists := args["path"]; exists && raw != nil {
		s, ok := raw.(string)
		if !ok {
			out, mErr := marshalCheckpointRefusal(`argument "path" must be a string`)
			return out, nil, mErr
		}
		cleaned, err := validateCheckpointPathFilter(s)
		if err != nil {
			out, mErr := marshalCheckpointRefusal(err.Error())
			return out, nil, mErr
		}
		pathFilter = cleaned
	}

	maxChars := defaultDiffMaxChars
	if raw, exists := args["max_chars"]; exists && raw != nil {
		v, err := parseStrictInt(raw, "max_chars")
		if err != nil {
			out, mErr := marshalCheckpointRefusal(err.Error())
			return out, nil, mErr
		}
		if v < 0 {
			out, mErr := marshalCheckpointRefusal(`argument "max_chars" must be >= 0`)
			return out, nil, mErr
		}
		if v > 0 {
			if v < minDiffMaxChars {
				v = minDiffMaxChars
			}
			if v > maxDiffMaxChars {
				v = maxDiffMaxChars
			}
			maxChars = v
		}
	}

	denyRead, err := p.d.workspace.episodeDenyRead(binding.EpisodeID)
	if err != nil {
		out, mErr := marshalCheckpointRefusal("episode policy binding error")
		return out, nil, mErr
	}
	if pathFilter != "" && len(denyRead) > 0 && broker.MatchProtected(denyRead, pathFilter) {
		out, mErr := marshalCheckpointRefusal("path is denied by episode deny_read policy")
		return out, nil, mErr
	}

	release, err := p.d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	now := time.Now().Unix()
	dec, seeded, err := p.d.authorizeEpisodeEffect(ctx, binding, broker.EffectWorkspaceRead, broker.WorkspaceScope, now)
	if err != nil {
		return nil, nil, err
	}
	if !dec.Allowed {
		out, mErr := marshalCheckpointRefusal(fmt.Sprintf("Workspace.Read not authorized (%s)", dec.Label))
		return out, nil, mErr
	}

	epRoot, ok := p.d.workspace.episodeRoot(binding.EpisodeID)
	if !ok {
		out, mErr := marshalCheckpointRefusal("episode worktree not found")
		return out, nil, mErr
	}

	checkpoints, err := listEpisodeCheckpoints(ctx, epRoot, binding.EpisodeID)
	if err != nil {
		return nil, nil, fmt.Errorf("list episode checkpoints: %w", err)
	}

	baseLabel := "HEAD"
	var baseSHA string
	if sinceID != "" {
		var found bool
		baseSHA, found = resolveEpisodeCheckpointCommit(ctx, epRoot, binding.EpisodeID, sinceID)
		if !found {
			out, mErr := marshalCheckpointRefusal(fmt.Sprintf("checkpoint %q not found for this episode", sinceID))
			return out, nil, mErr
		}
		baseLabel = sinceID
	} else {
		baseSHA, _ = resolveHeadCommitOrEmptyTree(ctx, epRoot)
	}

	curTreeSHA, err := snapshotWorktreeTree(ctx, epRoot)
	if err != nil {
		return nil, nil, err
	}

	changedPaths, err := diffTreeChangedPaths(ctx, epRoot, baseSHA, curTreeSHA, pathFilter)
	if err != nil {
		return nil, nil, fmt.Errorf("list changed paths: %w", err)
	}
	allowedPaths := make([]string, 0, len(changedPaths))
	for _, rel := range changedPaths {
		if hasGitSegment(rel) {
			continue
		}
		if len(denyRead) > 0 && broker.MatchProtected(denyRead, rel) {
			continue
		}
		allowedPaths = append(allowedPaths, rel)
	}

	var statOut, diffOut string
	truncated := false
	if len(allowedPaths) > 0 {
		// If no deny_read exclusions were dropped, pass pathFilter (or none) so
		// git diff does not hit argv limits on huge diffs.
		var diffScope []string
		if len(allowedPaths) == len(changedPaths) {
			if pathFilter != "" {
				diffScope = []string{"--", pathFilter}
			}
		} else {
			diffScope = append([]string{"--"}, allowedPaths...)
		}

		statArgs := append([]string{"-C", epRoot, "-c", "core.quotePath=false", "diff", "--stat", baseSHA, curTreeSHA}, diffScope...)
		if s, err := worktree.Output(ctx, "git", statArgs); err == nil {
			statOut = strings.TrimRight(s, "\n")
		}
		diffArgs := append([]string{"-C", epRoot, "-c", "core.quotePath=false", "diff", baseSHA, curTreeSHA}, diffScope...)
		dText, err := worktree.Output(ctx, "git", diffArgs)
		if err != nil {
			return nil, nil, fmt.Errorf("compute checkpoint diff: %w", err)
		}
		if len(dText) > maxChars {
			diffOut = truncateCheckpointRunes(dText, maxChars)
			truncated = true
		} else {
			diffOut = dText
		}
	}

	if err := p.d.recordCheckpointEffect(
		ctx,
		binding.EpisodeID,
		broker.EffectWorkspaceRead,
		"workspace-checkpoint-diff",
		map[string]any{"op": "workspace-checkpoint-diff", "base": baseLabel, "path": pathFilter},
		map[string]any{"ok": true, "base": baseLabel, "files_changed": len(allowedPaths), "truncated": truncated},
		dec.Remaining+1,
		dec.Remaining,
		now,
	); err != nil {
		return nil, nil, err
	}

	remaining := computeRemainingBudgets(seeded, broker.EffectWorkspaceRead, broker.WorkspaceScope)
	payload, err := json.Marshal(map[string]any{
		"ok":            true,
		"base":          baseLabel,
		"files_changed": len(allowedPaths),
		"stat":          statOut,
		"diff":          diffOut,
		"truncated":     truncated,
		"checkpoints":   checkpoints,
	})
	return payload, remaining, err
}

// EpisodeSummary implements the `episode-summary` MCP tool.
func (p *daemonWorkspaceCheckpointProvider) EpisodeSummary(
	ctx context.Context,
	binding *authority.SessionBinding,
	args map[string]any,
) ([]byte, map[string]int64, error) {
	for k := range args {
		switch k {
		case "since_checkpoint_id", "recent_failures_limit":
		default:
			out, mErr := marshalCheckpointRefusal(fmt.Sprintf("unknown argument %q", k))
			return out, nil, mErr
		}
	}

	var sinceID string
	if raw, exists := args["since_checkpoint_id"]; exists && raw != nil {
		s, ok := raw.(string)
		if !ok {
			out, mErr := marshalCheckpointRefusal(`argument "since_checkpoint_id" must be a string`)
			return out, nil, mErr
		}
		if strings.TrimSpace(s) != "" {
			id, err := validateCheckpointID(s)
			if err != nil {
				out, mErr := marshalCheckpointRefusal(err.Error())
				return out, nil, mErr
			}
			sinceID = id
		}
	}

	failLimit := defaultSummaryFailures
	if raw, exists := args["recent_failures_limit"]; exists && raw != nil {
		v, err := parseStrictInt(raw, "recent_failures_limit")
		if err != nil {
			out, mErr := marshalCheckpointRefusal(err.Error())
			return out, nil, mErr
		}
		if v < 0 {
			out, mErr := marshalCheckpointRefusal(`argument "recent_failures_limit" must be >= 0`)
			return out, nil, mErr
		}
		if v > maxSummaryFailures {
			v = maxSummaryFailures
		}
		failLimit = v
	}

	denyRead, err := p.d.workspace.episodeDenyRead(binding.EpisodeID)
	if err != nil {
		out, mErr := marshalCheckpointRefusal("episode policy binding error")
		return out, nil, mErr
	}

	release, err := p.d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	now := time.Now().Unix()
	dec, seeded, err := p.d.authorizeEpisodeEffect(ctx, binding, broker.EffectWorkspaceRead, broker.WorkspaceScope, now)
	if err != nil {
		return nil, nil, err
	}
	if !dec.Allowed {
		out, mErr := marshalCheckpointRefusal(fmt.Sprintf("Workspace.Read not authorized (%s)", dec.Label))
		return out, nil, mErr
	}

	epRoot, ok := p.d.workspace.episodeRoot(binding.EpisodeID)
	if !ok {
		out, mErr := marshalCheckpointRefusal("episode worktree not found")
		return out, nil, mErr
	}

	checkpoints, err := listEpisodeCheckpoints(ctx, epRoot, binding.EpisodeID)
	if err != nil {
		return nil, nil, fmt.Errorf("list episode checkpoints: %w", err)
	}
	if len(checkpoints) > maxSummaryCheckpoints {
		checkpoints = checkpoints[len(checkpoints)-maxSummaryCheckpoints:]
	}

	var baseSHA string
	if sinceID != "" {
		var found bool
		baseSHA, found = resolveEpisodeCheckpointCommit(ctx, epRoot, binding.EpisodeID, sinceID)
		if !found {
			out, mErr := marshalCheckpointRefusal(fmt.Sprintf("checkpoint %q not found for this episode", sinceID))
			return out, nil, mErr
		}
	} else {
		baseSHA, _ = resolveHeadCommitOrEmptyTree(ctx, epRoot)
	}

	curTreeSHA, err := snapshotWorktreeTree(ctx, epRoot)
	if err != nil {
		return nil, nil, err
	}
	changedPaths, err := diffTreeChangedPaths(ctx, epRoot, baseSHA, curTreeSHA, "")
	if err != nil {
		return nil, nil, fmt.Errorf("list modified files: %w", err)
	}
	modified := make([]string, 0, min(len(changedPaths), maxSummaryModifiedFiles))
	totalModified := 0
	for _, rel := range changedPaths {
		if hasGitSegment(rel) {
			continue
		}
		if len(denyRead) > 0 && broker.MatchProtected(denyRead, rel) {
			continue
		}
		totalModified++
		if len(modified) < maxSummaryModifiedFiles {
			modified = append(modified, rel)
		}
	}

	failures := []summaryFailure{}
	if failLimit > 0 && p.d.intents != nil && p.d.reads != nil {
		world := readTrajectoryWorld(ctx, p.d.intents, p.d.reads, binding.EpisodeID, time.Time{})
		var allFailures []summaryFailure
		for _, call := range world.Calls {
			switch call.Status {
			case "refused", "denied", "failed":
				allFailures = append(allFailures, summaryFailure{
					Entry:  call.Entry,
					Tool:   call.Tool,
					Status: call.Status,
					Reason: truncateCheckpointRunes(call.Reason, maxFailureReasonRunes),
				})
			}
		}
		if len(allFailures) > failLimit {
			allFailures = allFailures[len(allFailures)-failLimit:]
		}
		if len(allFailures) > 0 {
			failures = allFailures
		}
	}

	if err := p.d.recordCheckpointEffect(
		ctx,
		binding.EpisodeID,
		broker.EffectWorkspaceRead,
		"episode-summary",
		map[string]any{"op": "episode-summary", "since_checkpoint_id": sinceID, "recent_failures_limit": failLimit},
		map[string]any{"ok": true, "total_modified": totalModified, "checkpoints": len(checkpoints), "recent_failures": len(failures)},
		dec.Remaining+1,
		dec.Remaining,
		now,
	); err != nil {
		return nil, nil, err
	}

	remaining := computeRemainingBudgets(seeded, broker.EffectWorkspaceRead, broker.WorkspaceScope)
	payload, err := json.Marshal(map[string]any{
		"ok":                true,
		"episode":           binding.EpisodeID,
		"budgets_remaining": remaining,
		"checkpoints":       checkpoints,
		"modified_files":    modified,
		"total_modified":    totalModified,
		"recent_failures":   failures,
	})
	return payload, remaining, err
}
