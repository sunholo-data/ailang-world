package acp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sunholo-data/ailang-world/host/agentrun"
)

// ErrClientClosed is returned when a call is attempted on or interrupted by a
// closed ACP client transport.
var ErrClientClosed = errors.New("acp: client closed")

// PermissionPolicy decides how the client answers an agent-to-client
// session/request_permission request.
type PermissionPolicy func(ctx context.Context, req RequestPermissionParams) RequestPermissionResult

// Options configures an ACP Client.
type Options struct {
	OmitEnv []string
	// ClientInfo identifies this client in initialize. Defaults to ailang-world.
	ClientInfo *Implementation

	// OnUpdate is invoked synchronously for each session/update notification in
	// arrival order.
	OnUpdate func(SessionUpdateParams)

	// TranscriptWriter, if non-nil, receives one canonical acp.session_update
	// JSONL line per session/update notification.
	TranscriptWriter io.Writer

	// PermissionPolicy evaluates agent-to-client session/request_permission
	// calls. When nil, WorldOnlyPermissionPolicy is used (fail-closed).
	PermissionPolicy PermissionPolicy

	// Now provides the clock for TranscriptEvent timestamps. Defaults to time.Now.
	Now func() time.Time
}

// Client is a pure-stdlib ACP JSON-RPC 2.0 client over a bidirectional stdio
// stream.
type Client struct {
	r io.Reader
	w io.Writer

	clientInfo       *Implementation
	onUpdate         func(SessionUpdateParams)
	transcriptWriter io.Writer
	transcriptMu     sync.Mutex
	permissionPolicy PermissionPolicy
	now              func() time.Time

	writeMu sync.Mutex
	nextID  atomic.Int64

	pendingMu sync.Mutex
	pending   map[int64]chan rpcMessage

	closed    chan struct{}
	done      chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup

	readErrMu sync.Mutex
	readErr   error
}

// NewClient creates an ACP client over r (agent stdout) and w (agent stdin) and
// starts the background JSON-RPC reader loop. Call Close to release resources.
func NewClient(r io.Reader, w io.Writer, opts Options) *Client {
	info := opts.ClientInfo
	if info == nil {
		info = &Implementation{Name: "ailang-world", Version: "dev"}
	}
	policy := opts.PermissionPolicy
	if policy == nil {
		policy = WorldOnlyPermissionPolicy
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	c := &Client{
		r:                r,
		w:                w,
		clientInfo:       info,
		onUpdate:         opts.OnUpdate,
		transcriptWriter: opts.TranscriptWriter,
		permissionPolicy: policy,
		now:              nowFn,
		pending:          make(map[int64]chan rpcMessage),
		closed:           make(chan struct{}),
		done:             make(chan struct{}),
	}
	go c.readLoop()
	return c
}

// StartStdio launches an ACP agent subprocess via host/agentrun.StartWorkerStdio
// (scrubbed environment, dedicated process group) and returns a connected Client
// and the started *exec.Cmd. The caller owns cmd supervision (e.g. cmd.Wait).
func StartStdio(bin string, args []string, stderr io.Writer, opts Options) (*Client, *exec.Cmd, error) {
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		return nil, nil, fmt.Errorf("acp: create stdin pipe: %w", err)
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		_ = stdinR.Close()
		_ = stdinW.Close()
		return nil, nil, fmt.Errorf("acp: create stdout pipe: %w", err)
	}

	cmd, err := agentrun.StartWorkerStdio(bin, args, stdinR, stdoutW, stderr, nil, opts.OmitEnv...)
	if err != nil {
		_ = stdinR.Close()
		_ = stdinW.Close()
		_ = stdoutR.Close()
		_ = stdoutW.Close()
		return nil, nil, fmt.Errorf("acp: start %s: %w", bin, err)
	}

	// Close the child ends in the parent so EOF propagates cleanly on exit.
	_ = stdinR.Close()
	_ = stdoutW.Close()

	return NewClient(stdoutR, stdinW, opts), cmd, nil
}

// Initialize performs the ACP initialize handshake, unconditionally advertising
// fs.readTextFile=false, fs.writeTextFile=false, and terminal=false.
func (c *Client) Initialize(ctx context.Context) (InitializeResult, error) {
	params := InitializeParams{
		ProtocolVersion: ProtocolVersion,
		ClientCapabilities: ClientCapabilities{
			FS: FileSystemCapability{
				ReadTextFile:  false,
				WriteTextFile: false,
			},
			Terminal: false,
		},
		ClientInfo: c.clientInfo,
	}
	var res InitializeResult
	if err := c.call(ctx, MethodInitialize, params, &res); err != nil {
		return InitializeResult{}, err
	}
	return res, nil
}

// NewSession synchronously creates an ACP session in cwd with the given
// mcpServers attached before any prompt is sent.
func (c *Client) NewSession(ctx context.Context, cwd string, mcpServers []MCPServerConfig) (SessionNewResult, error) {
	normalized := make([]MCPServerConfig, len(mcpServers))
	for i, srv := range mcpServers {
		args := srv.Args
		if args == nil {
			args = []string{}
		}
		env := srv.Env
		if env == nil {
			env = []EnvVariable{}
		}
		normalized[i] = MCPServerConfig{
			Name:    srv.Name,
			Command: srv.Command,
			Args:    args,
			Env:     env,
		}
	}
	params := SessionNewParams{
		Cwd:        cwd,
		MCPServers: normalized,
	}
	var res SessionNewResult
	if err := c.call(ctx, MethodSessionNew, params, &res); err != nil {
		return SessionNewResult{}, err
	}
	return res, nil
}

// Prompt sends a text prompt turn on sessionID and waits for the agent's
// completion result (or ctx cancellation).
func (c *Client) Prompt(ctx context.Context, sessionID, text string) (SessionPromptResult, error) {
	params := SessionPromptParams{
		SessionID: sessionID,
		Prompt: []ContentBlock{
			{Type: "text", Text: text},
		},
	}
	var res SessionPromptResult
	if err := c.call(ctx, MethodSessionPrompt, params, &res); err != nil {
		return SessionPromptResult{}, err
	}
	return res, nil
}

// Cancel sends a session/cancel notification for sessionID.
func (c *Client) Cancel(ctx context.Context, sessionID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-c.done:
		return c.closedErr()
	default:
	}
	return c.notify(MethodSessionCancel, SessionCancelParams{SessionID: sessionID})
}

// Close shuts down the client, closes underlying streams if they implement
// io.Closer, and waits for the reader loop and in-flight handlers to finish.
func (c *Client) Close() error {
	var closeErr error
	c.closeOnce.Do(func() {
		close(c.closed)
		if closer, ok := c.w.(io.Closer); ok {
			if err := closer.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
				closeErr = err
			}
		}
		if closer, ok := c.r.(io.Closer); ok {
			if err := closer.Close(); err != nil && !errors.Is(err, os.ErrClosed) && closeErr == nil {
				closeErr = err
			}
		}
		<-c.done
		c.wg.Wait()
	})
	return closeErr
}

// IsWorldMCPTool reports whether toolName refers strictly to a World MCP tool.
// Accepted forms:
//   - mcp(world/<tool>)
//   - mcp(ailang-world_world/<tool>)
//   - world/<tool>
//   - ailang-world_world/<tool>
//   - world__<tool>
//   - ailang-world_world__<tool>
//
// All native host tools (run_command, write_file, read_file, etc.) and
// non-World MCP tools return false.
func IsWorldMCPTool(toolName string) bool {
	name := strings.TrimSpace(toolName)
	if name == "" {
		return false
	}

	if strings.HasPrefix(name, "mcp(") && strings.HasSuffix(name, ")") {
		inner := name[len("mcp(") : len(name)-1]
		for _, prefix := range []string{"world/", "ailang-world_world/"} {
			if rest, ok := strings.CutPrefix(inner, prefix); ok {
				return validToolSuffix(rest)
			}
		}
		return false
	}

	for _, prefix := range []string{
		"world/",
		"ailang-world_world/",
		"world__",
		"ailang-world_world__",
	} {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			return validToolSuffix(rest)
		}
	}
	return false
}

func validToolSuffix(s string) bool {
	if s == "" {
		return false
	}
	if strings.ContainsAny(s, " \t\r\n/\\()") || strings.Contains(s, "..") {
		return false
	}
	return true
}

// isWorldMCPToolCall checks whether a PermissionToolCall targets strictly a
// World MCP tool, supporting both title/name conventions (mcp(world/<tool>),
// world/<tool>, world__<tool>) and agy acp's structured wrapper
// (name="call_mcp_tool" with args.ServerName in {"world","ailang-world_world"}).
func isWorldMCPToolCall(tc PermissionToolCall) bool {
	if IsWorldMCPTool(tc.Title) || IsWorldMCPTool(tc.Name) {
		return true
	}
	if strings.TrimSpace(tc.Name) != "call_mcp_tool" {
		return false
	}
	raw := tc.Args
	if len(raw) == 0 {
		raw = tc.RawInput
	}
	if len(raw) == 0 {
		return false
	}
	var payload struct {
		ServerName      string `json:"ServerName"`
		ServerNameLower string `json:"serverName"`
		ToolName        string `json:"ToolName"`
		ToolNameLower   string `json:"toolName"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	server := strings.TrimSpace(payload.ServerName)
	if server == "" {
		server = strings.TrimSpace(payload.ServerNameLower)
	}
	tool := strings.TrimSpace(payload.ToolName)
	if tool == "" {
		tool = strings.TrimSpace(payload.ToolNameLower)
	}
	if server != "world" && server != "ailang-world_world" {
		return false
	}
	return validToolSuffix(tool)
}

// WorldOnlyPermissionPolicy is the default fail-closed PermissionPolicy.
// It allows ONLY World MCP tools (matched by isWorldMCPToolCall) and hard-denies
// every native host filesystem, shell, network, or non-World tool.
func WorldOnlyPermissionPolicy(_ context.Context, req RequestPermissionParams) RequestPermissionResult {
	if isWorldMCPToolCall(req.ToolCall) {
		if optID, ok := selectOptionByKinds(req.Options, PermissionAllowOnce, PermissionAllowAlways); ok {
			return RequestPermissionResult{
				Outcome: PermissionOutcome{Outcome: OutcomeSelected, OptionID: optID},
			}
		}
		return RequestPermissionResult{
			Outcome: PermissionOutcome{Outcome: OutcomeCancelled},
		}
	}

	if optID, ok := selectOptionByKinds(req.Options, PermissionRejectOnce, PermissionRejectAlways); ok {
		return RequestPermissionResult{
			Outcome: PermissionOutcome{Outcome: OutcomeSelected, OptionID: optID},
		}
	}
	return RequestPermissionResult{
		Outcome: PermissionOutcome{Outcome: OutcomeCancelled},
	}
}

func selectOptionByKinds(options []PermissionOption, preferredKinds ...string) (string, bool) {
	for _, want := range preferredKinds {
		for _, opt := range options {
			if opt.Kind == want && opt.OptionID != "" {
				return opt.OptionID, true
			}
		}
	}
	return "", false
}

func (c *Client) call(ctx context.Context, method string, params any, out any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	rawParams, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("acp: marshal %s params: %w", method, err)
	}

	id := c.nextID.Add(1)
	ch := make(chan rpcMessage, 1)

	c.pendingMu.Lock()
	select {
	case <-c.done:
		c.pendingMu.Unlock()
		return c.closedErr()
	default:
		c.pending[id] = ch
	}
	c.pendingMu.Unlock()

	defer func() {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
	}()

	msg := rpcMessage{
		JSONRPC: JSONRPCVersion,
		ID:      json.RawMessage(strconv.FormatInt(id, 10)),
		Method:  method,
		Params:  rawParams,
	}
	if err := c.writeMessage(msg); err != nil {
		return fmt.Errorf("acp: send %s: %w", method, err)
	}

	select {
	case resp, ok := <-ch:
		if !ok {
			return c.closedErr()
		}
		if resp.Error != nil {
			return resp.Error
		}
		if out != nil && len(resp.Result) > 0 {
			if err := json.Unmarshal(resp.Result, out); err != nil {
				return fmt.Errorf("acp: decode %s result: %w", method, err)
			}
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return c.closedErr()
	}
}

func (c *Client) notify(method string, params any) error {
	rawParams, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("acp: marshal %s params: %w", method, err)
	}
	return c.writeMessage(rpcMessage{
		JSONRPC: JSONRPCVersion,
		Method:  method,
		Params:  rawParams,
	})
}

func (c *Client) writeMessage(msg rpcMessage) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_, err = c.w.Write(payload)
	return err
}

func (c *Client) readLoop() {
	defer func() {
		close(c.done)
		c.pendingMu.Lock()
		for id, ch := range c.pending {
			close(ch)
			delete(c.pending, id)
		}
		c.pendingMu.Unlock()
	}()

	br := bufio.NewReader(c.r)
	for {
		line, err := br.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			c.handleLine(trimmed)
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				c.readErrMu.Lock()
				c.readErr = err
				c.readErrMu.Unlock()
			}
			return
		}
	}
}

func (c *Client) handleLine(line []byte) {
	var msg rpcMessage
	if err := json.Unmarshal(line, &msg); err != nil {
		return
	}

	if msg.Method != "" {
		if len(msg.ID) == 0 || bytes.Equal(msg.ID, []byte("null")) {
			c.handleNotification(msg)
			return
		}
		c.wg.Add(1)
		go func(req rpcMessage) {
			defer c.wg.Done()
			c.handleAgentRequest(req)
		}(msg)
		return
	}

	if len(msg.ID) == 0 {
		return
	}
	id, err := parseNumericID(msg.ID)
	if err != nil {
		return
	}
	c.pendingMu.Lock()
	ch, ok := c.pending[id]
	if ok {
		delete(c.pending, id)
	}
	c.pendingMu.Unlock()
	if ok {
		ch <- msg
	}
}

func (c *Client) handleNotification(msg rpcMessage) {
	if msg.Method != MethodSessionUpdate {
		return
	}
	var params SessionUpdateParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return
	}
	if c.transcriptWriter != nil {
		evt := TranscriptEvent{
			Type:      TranscriptEventType,
			Timestamp: c.now().UTC().Format(time.RFC3339Nano),
			SessionID: params.SessionID,
			Update:    params.Update,
		}
		if b, err := json.Marshal(evt); err == nil {
			b = append(b, '\n')
			c.transcriptMu.Lock()
			_, _ = c.transcriptWriter.Write(b)
			c.transcriptMu.Unlock()
		}
	}
	if c.onUpdate != nil {
		c.onUpdate(params)
	}
}

func (c *Client) handleAgentRequest(req rpcMessage) {
	switch req.Method {
	case MethodSessionRequestPermission:
		var params RequestPermissionParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			_ = c.writeMessage(rpcMessage{
				JSONRPC: JSONRPCVersion,
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeInvalidArgs, Message: err.Error()},
			})
			return
		}
		res := c.permissionPolicy(closedContext{done: c.closed}, params)
		rawRes, err := json.Marshal(res)
		if err != nil {
			_ = c.writeMessage(rpcMessage{
				JSONRPC: JSONRPCVersion,
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeInternal, Message: err.Error()},
			})
			return
		}
		_ = c.writeMessage(rpcMessage{
			JSONRPC: JSONRPCVersion,
			ID:      req.ID,
			Result:  rawRes,
		})
	default:
		_ = c.writeMessage(rpcMessage{
			JSONRPC: JSONRPCVersion,
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeMethodFound, Message: fmt.Sprintf("unsupported client method %q", req.Method)},
		})
	}
}

func (c *Client) closedErr() error {
	c.readErrMu.Lock()
	err := c.readErr
	c.readErrMu.Unlock()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrClientClosed, err)
	}
	return ErrClientClosed
}

func parseNumericID(raw json.RawMessage) (int64, error) {
	var id int64
	if err := json.Unmarshal(raw, &id); err == nil {
		return id, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strconv.ParseInt(s, 10, 64)
	}
	return 0, fmt.Errorf("non-numeric rpc id %s", string(raw))
}

// closedContext is a context.Context whose Done channel closes when Client.Close
// is called, without introducing a context.Background() root.
type closedContext struct {
	done <-chan struct{}
}

func (closedContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (c closedContext) Done() <-chan struct{}     { return c.done }
func (c closedContext) Err() error {
	select {
	case <-c.done:
		return context.Canceled
	default:
		return nil
	}
}
func (closedContext) Value(any) any { return nil }
