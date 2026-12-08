package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/sunholo-data/ailang-world/host/store"
)

// packageScopeTool stages one trusted package binding and its private policy and
// cache paths. Only the handler is cached; each operation gets a fresh preflight.
type packageScopeTool struct {
	binding packageScopePreflightInput
	config  AilangToolConfig
	mu      sync.Mutex
	handler *AilangToolHandler
	prepare func() error
}

// StagedPackageFileTool caches verified child configuration for one package.
type StagedPackageFileTool struct {
	Config  AilangToolConfig
	Prepare func() error
	mu      sync.Mutex
	handler *AilangToolHandler
}

// Execute preflights an admitted mutation using the current durable reservation.
func (s *StagedPackageFileTool) Execute(ctx context.Context, req EffectRequest, body []byte, worktree, moduleRoot string,
	row store.PackageReservation, subroots, protected []string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tool := packageScopeTool{config: s.Config, prepare: s.Prepare, handler: s.handler, binding: packageScopePreflightInput{
		worktree: worktree, moduleRoot: moduleRoot, scope: row.Scope, reservedSubroots: subroots, protected: protected,
		parentIdentity: packageFileIdentity{row.ParentDev, row.ParentIno}, rootIdentity: packageFileIdentity{row.RootDev, row.RootIno},
	}}
	out, err := tool.Execute(ctx, req, body)
	s.handler = tool.handler
	return out, err
}

var packageFileKeys = map[string][]string{
	"write":  {"op", "path", "content"},
	"edit":   {"op", "path", "old_text", "new_text"},
	"delete": {"op", "path"},
}

// scopedRemainderKey carries a per-dispatch evidence slot across Handler.Execute.
type scopedRemainderKey struct{}

// selectorTarget reads the original target for a successful worktree handler.
func selectorTarget(payload []byte) string {
	fields, err := decodeExecLongObject(payload)
	var path string
	if err != nil || json.Unmarshal(fields["path"], &path) != nil {
		return ""
	}
	return path
}

// Execute gives the staged adapter the broker's bounded failure line.
func (s *packageScopeTool) Execute(ctx context.Context, req EffectRequest, payload []byte) ([]byte, error) {
	raw, err := s.execute(ctx, req.Effect, payload)
	if reason, ok := err.(packageScopeRefusal); ok {
		return nil, &HandlerFailure{Class: FailPackageScopeDenied, Detail: string(reason), Err: err}
	}
	if err != nil {
		return nil, err
	}
	reply, err := decodeExecLongObject(raw)
	var ok *bool
	if err != nil || json.Unmarshal(reply["ok"], &ok) != nil || ok == nil {
		return nil, fmt.Errorf("broker: malformed scoped policy-tool reply")
	}
	if *ok && reply["refused"] == nil {
		return raw, nil
	}
	var refused string
	if *ok || len(reply) != 2 || json.Unmarshal(reply["refused"], &refused) != nil || strings.TrimSpace(refused) == "" {
		return nil, fmt.Errorf("broker: malformed scoped policy-tool reply")
	}
	return nil, &HandlerFailure{Class: FailPackageScopeDenied, Detail: "child-refused"}
}

func (s *packageScopeTool) execute(ctx context.Context, effect string, payload []byte) ([]byte, error) {
	fields, err := decodeExecLongObject(payload) // Rejects duplicate keys and trailing data.
	if err != nil {
		return nil, err
	}
	var op string
	if err := json.Unmarshal(fields["op"], &op); err != nil || packageFileKeys[op] == nil || !slices.Contains(fixedToolOps[effect], op) {
		return nil, fmt.Errorf("broker: invalid package file operation for %q", effect)
	}
	in := s.binding
	keys := packageFileKeys[op]
	if len(fields) != len(keys) || json.Unmarshal(fields["path"], &in.requestPath) != nil {
		return nil, fmt.Errorf("broker: unexpected fields for package %s", op)
	}
	for _, key := range keys {
		if raw := fields[key]; len(raw) == 0 || raw[0] != '"' {
			return nil, fmt.Errorf("broker: package %s requires string field %q", op, key)
		}
	}
	remainder, err := preflightPackageScope(in, op)
	if err != nil {
		return nil, err
	}
	fields["path"], _ = json.Marshal(remainder)
	body, _ := json.Marshal(fields) // All fields contain validated JSON.
	h, err := s.scopedHandler(ctx)
	if err != nil {
		return nil, err
	}
	raw, err := h.policyTool(ctx, body)
	if resolved, ok := ctx.Value(scopedRemainderKey{}).(*string); ok && err == nil {
		// Record a completed child's frame before classifying its reply.
		*resolved = remainder
	}
	return raw, err
}

func (s *packageScopeTool) scopedHandler(ctx context.Context) (*AilangToolHandler, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := strings.TrimPrefix(s.binding.scope, "package:")
	cfg := s.config
	cfg.Root = filepath.Join(s.binding.worktree, filepath.FromSlash(dir))
	cfg.Protected = RebaseProtectedForSandbox(s.binding.protected, dir)
	for _, path := range []string{cfg.PolicyPath, cfg.CacheDir} {
		if err := CheckPolicyOutsideRoot(path, s.binding.worktree); err != nil {
			return nil, err
		}
	}
	if s.prepare != nil {
		if err := s.prepare(); err != nil {
			return nil, err
		}
	}
	if s.handler != nil && s.handler.root == cfg.Root && slices.Equal(s.handler.protected, cfg.Protected) {
		return s.handler, nil
	}
	policy, err := RenderEpisodePolicy(cfg.Root, cfg.Protected)
	if err != nil {
		return nil, err
	}
	if err := writeFileAtomic(cfg.PolicyPath, policy); err != nil {
		return nil, err
	}
	s.handler, err = NewAilangToolHandler(ctx, cfg)
	return s.handler, err
}
