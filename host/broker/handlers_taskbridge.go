package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/taskbridge"
)

// EffectTaskHTTP is the effect name of the task-http tool for brokering
// Expert-Authored Archipelago MCP HTTP calls across PLE's taskbridge
// (w-ple-competition-container-and-workers §4 M2).
const EffectTaskHTTP = "Task.HTTP"

// NoTaskHTTPRefusal is the Task.HTTP answer when no taskbridge HTTP ports are configured.
const NoTaskHTTPRefusal = "no taskbridge HTTP configured: start ailang-worldd serve with --ephemeral-container --taskbridge-ws ENDPOINT --taskbridge-mcp-ports PORTS"

// TaskBridgeClient is the broker's narrow surface onto *taskbridge.Client.
type TaskBridgeClient interface {
	Exec(ctx context.Context, argv []string, timeoutMS int) (taskbridge.ExecResult, error)
	HTTP(ctx context.Context, port int, method, reqPath string, headers map[string]string, body string) (taskbridge.HTTPResult, error)
}

var _ TaskBridgeClient = (*taskbridge.Client)(nil)

// TaskHTTPUnconfiguredHandler serves Task.HTTP when taskbridge HTTP is not configured.
type TaskHTTPUnconfiguredHandler struct {
	Why string
}

func (h TaskHTTPUnconfiguredHandler) Execute(_ context.Context, req EffectRequest, _ []byte) ([]byte, error) {
	if req.Effect != EffectTaskHTTP {
		return nil, fmt.Errorf("broker: task-http handler does not implement %q", req.Effect)
	}
	if req.Scope != WorkspaceScope {
		return nil, fmt.Errorf("broker: task-http handler: scope %q is not %q", req.Scope, WorkspaceScope)
	}
	why := h.Why
	if why == "" {
		why = NoTaskHTTPRefusal
	}
	return execRefusal(why)
}

// TaskHTTPHandlerConfig configures a TaskHTTPHandler.
type TaskHTTPHandlerConfig struct {
	Bridge               TaskBridgeClient
	AllowedPorts         []int
	EphemeralContainer   bool
	MaxRequestBodyBytes  int
	MaxResponseBodyBytes int
}

// TaskHTTPHandler brokers Task.HTTP calls through TaskBridge.HTTP, strictly
// enforcing --ephemeral-container, an explicit localhost port allowlist,
// method allowlist, path validation, and request/response body caps.
type TaskHTTPHandler struct {
	bridge               TaskBridgeClient
	allowedPorts         map[int]bool
	maxRequestBodyBytes  int
	maxResponseBodyBytes int
}

// NewTaskHTTPHandler constructs a TaskHTTPHandler. Refused outside --ephemeral-container.
func NewTaskHTTPHandler(cfg TaskHTTPHandlerConfig) (*TaskHTTPHandler, error) {
	if !cfg.EphemeralContainer {
		return nil, fmt.Errorf("broker: task-http handler is only admitted with --ephemeral-container")
	}
	if cfg.Bridge == nil {
		return nil, fmt.Errorf("broker: task-http handler requires a taskbridge client")
	}
	if len(cfg.AllowedPorts) == 0 {
		return nil, fmt.Errorf("broker: task-http handler requires at least one allowed port")
	}
	ports := make(map[int]bool, len(cfg.AllowedPorts))
	for _, p := range cfg.AllowedPorts {
		if p < 1 || p > 65535 {
			return nil, fmt.Errorf("broker: task-http handler: invalid port %d", p)
		}
		ports[p] = true
	}
	maxReq := cfg.MaxRequestBodyBytes
	if maxReq <= 0 {
		maxReq = taskbridge.DefaultMaxHTTPBodyBytes
	}
	maxResp := cfg.MaxResponseBodyBytes
	if maxResp <= 0 {
		maxResp = taskbridge.DefaultMaxHTTPBodyBytes
	}
	return &TaskHTTPHandler{
		bridge:               cfg.Bridge,
		allowedPorts:         ports,
		maxRequestBodyBytes:  maxReq,
		maxResponseBodyBytes: maxResp,
	}, nil
}

type taskHTTPRequest struct {
	port    int
	method  string
	path    string
	headers map[string]string
	body    string
}

type taskHTTPResult struct {
	OK            bool              `json:"ok"`
	Status        int               `json:"status"`
	Headers       map[string]string `json:"headers,omitempty"`
	Body          string            `json:"body"`
	BodyBytes     int64             `json:"body_bytes"`
	BodyTruncated bool              `json:"body_truncated"`
	BodySHA256    string            `json:"body_sha256"`
	DurationMS    int64             `json:"duration_ms"`
	Port          int               `json:"port"`
	Method        string            `json:"method"`
	Path          string            `json:"path"`
}

var taskHTTPPayloadKeys = []string{"port", "method", "path", "headers", "body"}

func parseTaskHTTPPayload(payload []byte) (taskHTTPRequest, string) {
	fields, err := decodePayloadObject(payload)
	if err != nil {
		return taskHTTPRequest{}, err.Error()
	}
	var req taskHTTPRequest
	var hasPort bool
	for key, value := range fields {
		switch key {
		case "port":
			if err := json.Unmarshal(value, &req.port); err != nil || req.port < 1 || req.port > 65535 {
				return taskHTTPRequest{}, "port must be an integer between 1 and 65535"
			}
			hasPort = true
		case "method":
			if err := json.Unmarshal(value, &req.method); err != nil || req.method == "" {
				return taskHTTPRequest{}, "method must be a non-empty string"
			}
		case "path":
			if err := json.Unmarshal(value, &req.path); err != nil || req.path == "" {
				return taskHTTPRequest{}, "path must be a non-empty string"
			}
		case "headers":
			if err := json.Unmarshal(value, &req.headers); err != nil {
				return taskHTTPRequest{}, "headers must be an object of string values"
			}
		case "body":
			if err := json.Unmarshal(value, &req.body); err != nil {
				return taskHTTPRequest{}, "body must be a string"
			}
		default:
			for _, name := range taskHTTPPayloadKeys {
				if strings.EqualFold(key, name) {
					return taskHTTPRequest{}, fmt.Sprintf("key %q aliases %q", key, name)
				}
			}
			return taskHTTPRequest{}, fmt.Sprintf("unknown payload key %q", key)
		}
	}
	if !hasPort {
		return taskHTTPRequest{}, "port is required"
	}
	if req.method == "" {
		return taskHTTPRequest{}, "method is required"
	}
	if req.path == "" {
		return taskHTTPRequest{}, "path is required"
	}
	return req, ""
}

// Execute answers one Task.HTTP call.
func (h *TaskHTTPHandler) Execute(ctx context.Context, req EffectRequest, payload []byte) ([]byte, error) {
	if req.Effect != EffectTaskHTTP {
		return nil, &HandlerFailure{Class: FailExecMisrouted, Detail: "misrouted task-http effect", Err: fmt.Errorf("broker: task-http handler does not implement %q", req.Effect)}
	}
	if req.Scope != WorkspaceScope {
		return nil, &HandlerFailure{Class: FailExecMisrouted, Detail: "invalid task-http scope", Err: fmt.Errorf("broker: task-http handler: scope %q is not %q", req.Scope, WorkspaceScope)}
	}
	parsed, why := parseTaskHTTPPayload(payload)
	if why != "" {
		return execRefusal(why)
	}
	if !h.allowedPorts[parsed.port] {
		return execRefusal(fmt.Sprintf("port %d is not in allowed taskbridge MCP ports", parsed.port))
	}
	if !taskbridge.AllowedHTTPMethod(parsed.method) {
		return execRefusal(fmt.Sprintf("method %q is not allowed (allowed: GET, POST, PUT, PATCH, DELETE)", parsed.method))
	}
	if err := taskbridge.ValidateHTTPPath(parsed.path); err != nil {
		return execRefusal(err.Error())
	}
	if len(parsed.body) > h.maxRequestBodyBytes {
		return execRefusal(fmt.Sprintf("request body size %d exceeds cap %d", len(parsed.body), h.maxRequestBodyBytes))
	}
	if len(parsed.headers) > 64 {
		return execRefusal("too many headers (max 64)")
	}
	for k, v := range parsed.headers {
		if k == "" || len(k) > 256 || len(v) > 8192 || strings.ContainsAny(k, "\r\n\x00:") || strings.ContainsAny(v, "\r\n\x00") {
			return execRefusal(fmt.Sprintf("invalid header %q", k))
		}
	}

	res, err := h.bridge.HTTP(ctx, parsed.port, parsed.method, parsed.path, parsed.headers, parsed.body)
	if err != nil {
		return nil, &HandlerFailure{Class: FailSandboxStart, Detail: "remote taskbridge http failed", Err: err}
	}
	bodyText := res.Body
	bodyTrunc := res.BodyTruncated
	if len(bodyText) > h.maxResponseBodyBytes {
		bodyText = bodyText[:h.maxResponseBodyBytes]
		bodyTrunc = true
	}
	return json.Marshal(taskHTTPResult{
		OK:            true,
		Status:        res.Status,
		Headers:       res.Headers,
		Body:          bodyText,
		BodyBytes:     res.BodyBytes,
		BodyTruncated: bodyTrunc,
		BodySHA256:    res.BodySHA256,
		DurationMS:    res.DurationMS,
		Port:          parsed.port,
		Method:        parsed.method,
		Path:          parsed.path,
	})
}

func (h *ExecHandler) executeTaskBridge(ctx context.Context, id string, cmd ExecProfileCommand, emitted []string, seen execDisclosed) ([]byte, error) {
	deadline, hasDeadline := ctx.Deadline()
	budget := execChildBudget(time.Duration(h.profile.TimeoutMS)*time.Millisecond, deadline, hasDeadline, time.Now(), 0)
	if budget <= 0 {
		return nil, execFailure(FailTimeBudgetSpent, fmt.Sprintf("the call's time was spent before %q could start", id),
			fmt.Errorf("broker: exec handler: the call's budget is spent before %q could start", id), seen)
	}
	fullArgv := append(append([]string(nil), cmd.Argv...), emitted...)
	tbRes, err := h.taskBridge.Exec(ctx, fullArgv, int(budget.Milliseconds()))
	if err != nil {
		return nil, execFailure(FailSandboxStart, "remote taskbridge exec failed", err, seen)
	}
	configuredArgv0 := cmd.ConfiguredArgv0
	if configuredArgv0 == "" {
		configuredArgv0 = cmd.Argv0
	}
	res := execResult{
		ExitCode:        tbRes.ExitCode,
		TimedOut:        tbRes.TimedOut,
		DurationMS:      tbRes.DurationMS,
		Stdout:          tbRes.Stdout,
		StdoutBytes:     tbRes.StdoutBytes,
		StdoutTruncated: tbRes.StdoutTruncated,
		StdoutSHA256:    tbRes.StdoutSHA256,
		Stderr:          tbRes.Stderr,
		StderrBytes:     tbRes.StderrBytes,
		StderrTruncated: tbRes.StderrTruncated,
		StderrSHA256:    tbRes.StderrSHA256,
		Argv:            fullArgv,
		Profile: execResultProfile{
			Project:     h.profile.Project,
			Digest:      h.profile.Digest,
			Command:     id,
			Argv0:       configuredArgv0,
			Argv0Target: cmd.Argv0,
			Argv0SHA256: cmd.Argv0SHA256,
		},
		Sandbox: execResultSandbox{
			Runtime:   ExecSandboxTaskBridge,
			ReadFence: false,
			Network:   ExecSandboxTaskBridge,
		},
		WorktreeDelta: convertRemoteDelta(tbRes.WorktreeDelta),
	}
	return json.Marshal(res)
}

func convertRemoteDelta(d *taskbridge.RemoteDelta) *WorktreeDelta {
	if d == nil {
		return nil
	}
	basis := d.Basis
	if basis == "" {
		basis = ExecSandboxTaskBridge
	}
	changes := make([]WorktreeChange, 0, len(d.Changes))
	for _, c := range d.Changes {
		changes = append(changes, WorktreeChange{
			Path:   c.Path,
			Op:     c.Op,
			Size:   c.Size,
			SHA256: c.SHA256,
		})
	}
	return &WorktreeDelta{
		Changes:   changes,
		Truncated: d.Truncated,
		Total:     d.Total,
		Basis:     basis,
	}
}
