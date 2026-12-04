package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type execLongOperations interface {
	Start(context.Context, ExecLongStartRequest) (*ExecLongStartResponse, error)
	Collect(context.Context, string, string, int, bool) (*ExecLongCollectResponse, error)
}

// ExecLongHandler binds one episode's exec settings to the long-run pool.
type ExecLongHandler struct {
	manager execLongOperations
	exec    *ExecHandler
}

func NewExecLongHandler(manager *ExecLongManager, exec *ExecHandler) *ExecLongHandler {
	return &ExecLongHandler{manager: manager, exec: exec}
}

func execLongRoute(req EffectRequest) error {
	if req.Effect != EffectWorkspaceExecLong || req.Scope != WorkspaceScope {
		return execFailure(FailExecMisrouted, req.Effect+"@"+req.Scope, nil, execDisclosed{})
	}
	return nil
}

// ExecLongUnconfiguredHandler provides the same typed refusal shape as exec.
type ExecLongUnconfiguredHandler struct{ Why string }

func (h ExecLongUnconfiguredHandler) Execute(_ context.Context, req EffectRequest, _ []byte) ([]byte, error) {
	if err := execLongRoute(req); err != nil {
		return nil, err
	}
	if h.Why != "" {
		return execRefusal(h.Why)
	}
	return execRefusal(NoExecProfileRefusal)
}

func (h *ExecLongHandler) Execute(ctx context.Context, req EffectRequest, payload []byte) ([]byte, error) {
	if err := execLongRoute(req); err != nil {
		return nil, err
	}
	fields, err := decodeExecLongObject(payload)
	if err != nil {
		return execRefusal(err.Error())
	}
	var op string
	if err := json.Unmarshal(fields["op"], &op); err != nil {
		return execRefusal("op must be start or collect")
	}
	delete(fields, "op")
	var result any
	switch op {
	case "start":
		if req.Cost != 1 {
			return execRefusal("start requires effect cost 1")
		}
		input, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		command, args, why := parseExecPayload(input)
		if why != "" {
			return execRefusal(why)
		}
		result, err = h.manager.Start(ctx, h.exec.LongStartRequest(command, args))
		return execLongResult(result, err)
	case "collect":
		if req.Cost != 0 {
			return execRefusal("collect requires effect cost 0")
		}
		var id string
		var wait int
		var cancel bool
		for key, value := range fields {
			switch key {
			case "run_id":
				if json.Unmarshal(value, &id) != nil || id == "" {
					return execRefusal("run_id must be a non-empty string")
				}
			case "wait_ms":
				if bytes.Equal(value, []byte("null")) || json.Unmarshal(value, &wait) != nil || wait < 0 || wait > ExecLongMaxWaitMS {
					return execRefusal("wait_ms must be an integer from 0 to 8000")
				}
			case "cancel":
				if bytes.Equal(value, []byte("null")) || json.Unmarshal(value, &cancel) != nil {
					return execRefusal("cancel must be a boolean")
				}
			default:
				return execRefusal(fmt.Sprintf("unknown payload key %q", key))
			}
		}
		if id == "" {
			return execRefusal("run_id is required")
		}
		result, err = h.manager.Collect(ctx, h.exec.episode, id, wait, cancel)
		return execLongResult(result, err)
	default:
		return execRefusal("op must be start or collect")
	}
}

func execLongResult(result any, err error) ([]byte, error) {
	var refusal *ExecLongRefusalError
	if errors.As(err, &refusal) {
		return execRefusal(refusal.Why)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(result)
}

func decodeExecLongObject(payload []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(payload))
	open, err := dec.Token()
	if err != nil || open != json.Delim('{') {
		return nil, errors.New("payload is not a JSON object")
	}
	fields := make(map[string]json.RawMessage)
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key := token.(string)
		if _, exists := fields[key]; exists {
			return nil, fmt.Errorf("duplicate payload key %q", key)
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("payload has trailing data after the JSON object")
	}
	return fields, nil
}
