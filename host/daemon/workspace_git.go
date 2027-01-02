package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/projection"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	workspaceGitRequestV1 = "world/workspace-git-request/v1"
	workspaceGitResultV1  = "world/workspace-git-result/v1"
)

type daemonWorkspaceGitProvider struct {
	d *Daemon
}

func (d *Daemon) workspaceGitProvider() projection.WorkspaceGitProvider {
	return &daemonWorkspaceGitProvider{d: d}
}

func (p *daemonWorkspaceGitProvider) hasLocalWorkspace() bool {
	return p != nil && p.d != nil && p.d.workspace != nil && p.d.workspace.root != ""
}

func (p *daemonWorkspaceGitProvider) CanReadGit(binding *authority.SessionBinding) bool {
	if !p.hasLocalWorkspace() || binding == nil {
		return false
	}
	dec := broker.Allows(
		broker.NewCapabilitySnapshot(binding.Caps, time.Now().Unix()),
		broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Cost: 0},
	)
	return dec.Allowed
}

func marshalGitRefusal(reason string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"ok":      false,
		"refused": reason,
	})
}

func parseOptionalGitInt(args map[string]any, key string) (int, bool, error) {
	raw, exists := args[key]
	if !exists || raw == nil {
		return 0, false, nil
	}
	switch v := raw.(type) {
	case float64:
		if math.Trunc(v) != v || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false, fmt.Errorf("argument %q must be an integer", key)
		}
		return int(v), true, nil
	case int:
		return v, true, nil
	case int64:
		return int(v), true, nil
	default:
		return 0, false, fmt.Errorf("argument %q must be an integer", key)
	}
}

func parseOptionalGitBool(args map[string]any, key string) (bool, error) {
	raw, exists := args[key]
	if !exists || raw == nil {
		return false, nil
	}
	b, ok := raw.(bool)
	if !ok {
		return false, fmt.Errorf("argument %q must be a boolean", key)
	}
	return b, nil
}

func parseOptionalGitString(args map[string]any, key string) (string, error) {
	raw, exists := args[key]
	if !exists || raw == nil {
		return "", nil
	}
	s, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("argument %q must be a string", key)
	}
	return s, nil
}

// RunWorkspaceGit implements the read-only `workspace-git` MCP tool
// (`status`, `diff`, `log`) governed by design_docs/sketches/worktreegit.ail.
func (p *daemonWorkspaceGitProvider) RunWorkspaceGit(
	ctx context.Context,
	binding *authority.SessionBinding,
	args map[string]any,
) ([]byte, map[string]int64, error) {
	op, err := parseOptionalGitString(args, "op")
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}
	op = strings.TrimSpace(op)
	opOk := broker.GitOpAllowed(op)

	argsOk := true
	unknownKey := ""
	if opOk {
		for k := range args {
			if !broker.GitArgKeyAllowed(op, k) {
				argsOk = false
				unknownKey = k
				break
			}
		}
	}

	pathFilter, err := parseOptionalGitString(args, "path")
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}
	pathOk := pathFilter == "" || (!strings.ContainsRune(pathFilter, 0) && broker.GitPathOk(pathFilter))

	var rev string
	if op == "diff" {
		rev, err = parseOptionalGitString(args, "base")
	} else if op == "log" {
		rev, err = parseOptionalGitString(args, "rev")
	}
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}
	revOk := rev == "" || (!strings.ContainsAny(rev, "\x00\r\n\t") && broker.GitRevOk(rev))

	limit, hasLimit, err := parseOptionalGitInt(args, "limit")
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}
	limitOk := !hasLimit || broker.GitLimitOk(limit)

	maxChars, hasMaxChars, err := parseOptionalGitInt(args, "max_chars")
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}
	maxCharsOk := !hasMaxChars || broker.GitMaxCharsOk(maxChars)

	statOnly, err := parseOptionalGitBool(args, "stat_only")
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}
	statFlag, err := parseOptionalGitBool(args, "stat")
	if err != nil {
		out, mErr := marshalGitRefusal(err.Error())
		return out, nil, mErr
	}

	if verdict := broker.GitRequestRefusal(opOk, argsOk, pathOk, revOk, limitOk, maxCharsOk); verdict != "allow" {
		detail := verdict
		if verdict == "unknown_arg" && unknownKey != "" {
			detail = fmt.Sprintf("unknown argument %q for workspace-git op %q", unknownKey, op)
		}
		out, mErr := marshalGitRefusal(detail)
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
		out, mErr := marshalGitRefusal(fmt.Sprintf("Workspace.Read not authorized (%s)", dec.Label))
		return out, nil, mErr
	}

	epRoot, ok := p.d.workspace.episodeRoot(binding.EpisodeID)
	if !ok {
		out, mErr := marshalGitRefusal("episode worktree is not available")
		return out, nil, mErr
	}

	var (
		resBytes []byte
		gitErr   error
	)
	switch op {
	case "status":
		var st broker.WorktreeGitStatusResult
		st, gitErr = broker.WorktreeGitStatus(ctx, epRoot, pathFilter)
		if gitErr == nil {
			resBytes, err = json.Marshal(st)
		}
	case "diff":
		var df broker.WorktreeGitDiffResult
		df, gitErr = broker.WorktreeGitDiff(ctx, epRoot, broker.WorktreeGitDiffRequest{
			Base:     rev,
			Path:     pathFilter,
			StatOnly: statOnly,
			MaxChars: maxChars,
		})
		if gitErr == nil {
			resBytes, err = json.Marshal(df)
		}
	case "log":
		var lg broker.WorktreeGitLogResult
		lg, gitErr = broker.WorktreeGitLog(ctx, epRoot, broker.WorktreeGitLogRequest{
			Limit:    limit,
			Rev:      rev,
			Path:     pathFilter,
			Stat:     statFlag,
			MaxChars: maxChars,
		})
		if gitErr == nil {
			resBytes, err = json.Marshal(lg)
		}
	}
	if gitErr != nil {
		out, mErr := marshalGitRefusal(gitErr.Error())
		return out, nil, mErr
	}
	if err != nil {
		return nil, nil, fmt.Errorf("daemon: encode workspace-git result: %w", err)
	}

	reqBody := map[string]any{
		"op":     "workspace-git",
		"git_op": op,
		"path":   pathFilter,
		"rev":    rev,
		"limit":  limit,
	}
	if err := p.d.recordWorkspaceGitMCPEffect(ctx, binding.EpisodeID, reqBody, resBytes, dec.Remaining+1, dec.Remaining, now); err != nil {
		return nil, nil, err
	}
	return resBytes, computeRemainingBudgets(seeded, broker.EffectWorkspaceRead, broker.WorkspaceScope), nil
}

func (d *Daemon) recordWorkspaceGitMCPEffect(
	ctx context.Context,
	episodeID string,
	reqBody map[string]any,
	resPayload []byte,
	budgetBefore, budgetAfter, now int64,
) error {
	reqPayload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("daemon: encode workspace-git request: %w", err)
	}
	reqRef := hashref.SumSHA256(reqPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          reqRef,
		InterfaceHash: hashref.SumSHA256([]byte(workspaceGitRequestV1)),
		SemanticID:    workspaceGitRequestV1,
		Provenance:    "daemon:workspace-git",
		Payload:       reqPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store workspace-git request: %w", err)
	}

	resRef := hashref.SumSHA256(resPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          resRef,
		InterfaceHash: hashref.SumSHA256([]byte(workspaceGitResultV1)),
		SemanticID:    workspaceGitResultV1,
		Provenance:    "daemon:workspace-git",
		Payload:       resPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store workspace-git result: %w", err)
	}

	invID, _, err := d.store.AppendNextEffectIntent(ctx, episodeID, store.EffectIntent{
		EpisodeID:   episodeID,
		Effect:      broker.EffectWorkspaceRead,
		Scope:       broker.WorkspaceScope,
		Cost:        1,
		RequestRef:  reqRef,
		LogicalTime: now,
	})
	if err != nil {
		return fmt.Errorf("daemon: append workspace-git intent: %w", err)
	}

	recPayload := broker.EncodeRecord(broker.EffectRecord{
		Effect:       broker.EffectWorkspaceRead,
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
		Provenance:    "daemon:workspace-git",
		Payload:       recPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store workspace-git record: %w", err)
	}

	if _, _, err := d.store.AppendEffectOutcome(ctx, invID, store.EffectOutcome{
		InvocationID: invID,
		Status:       "succeeded",
		RecordRef:    recRef,
		LogicalTime:  now,
	}); err != nil {
		return fmt.Errorf("daemon: append workspace-git outcome: %w", err)
	}
	return nil
}
