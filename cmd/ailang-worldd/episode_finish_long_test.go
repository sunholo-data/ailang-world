package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/store"
)

func TestFinishSandboxLongCheckStartPollAndComplete(t *testing.T) {
	const runID = "0123456789abcdef0123456789abcdef"
	var mu sync.Mutex
	var calls []string
	var startArgs map[string]any
	collectCount := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rpc struct {
			ID     any `json:"id"`
			Method string
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&rpc); err != nil {
			t.Errorf("decode rpc: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		calls = append(calls, rpc.Params.Name)
		var payload map[string]any
		switch rpc.Params.Name {
		case "workspace-exec-start":
			startArgs = rpc.Params.Arguments
			payload = map[string]any{"ok": true, "run_id": runID, "status": "running"}
		case "workspace-exec-collect":
			collectCount++
			if collectCount == 1 {
				payload = map[string]any{"ok": true, "run_id": runID, "status": "running", "elapsed_ms": 200}
			} else {
				payload = map[string]any{
					"ok": true, "run_id": runID, "status": "finished", "elapsed_ms": 1200,
					"result": map[string]any{"exit_code": 0, "stdout": "ok all packages\n", "stderr": "", "timed_out": false},
				}
			}
		default:
			t.Errorf("unexpected MCP tool %q", rpc.Params.Name)
		}
		mu.Unlock()
		text, _ := json.Marshal(payload)
		frame, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      rpc.ID,
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(text)}},
				"isError": false,
			},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write(append(append([]byte("data: "), frame...), '\n', '\n'))
	}))
	defer srv.Close()

	check := store.StartCheck{
		Name:     "suite",
		Argv:     []string{"go", "test", "-count=1", "./..."},
		Cwd:      ".",
		TimeoutS: 600,
		Exec:     "go-test",
		ExecLong: true,
		Args:     []string{"./..."},
	}
	res, err := finishSandboxCheck(context.Background(), newClient(srv.URL), "tok", check)
	if err != nil {
		t.Fatalf("finishSandboxCheck(ExecLong): %v", err)
	}
	if res.ExitCode != 0 || res.Stdout != "ok all packages\n" {
		t.Fatalf("result = %+v, want exit 0 and stdout", res)
	}
	wantCalls := []string{"workspace-exec-start", "workspace-exec-collect", "workspace-exec-collect"}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("calls = %v, want %v", calls, wantCalls)
	}
	if startArgs["command"] != "go-test" {
		t.Fatalf("start command = %v, want go-test", startArgs["command"])
	}
}

func TestFinishSandboxLongCheckCancelsOnTimeout(t *testing.T) {
	const runID = "abcdef0123456789abcdef0123456789"
	var mu sync.Mutex
	var sawCancel bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rpc struct {
			ID     any `json:"id"`
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&rpc)
		mu.Lock()
		var payload map[string]any
		switch rpc.Params.Name {
		case "workspace-exec-start":
			payload = map[string]any{"ok": true, "run_id": runID, "status": "running"}
		case "workspace-exec-collect":
			if cancel, _ := rpc.Params.Arguments["cancel"].(bool); cancel {
				sawCancel = true
				payload = map[string]any{"ok": true, "run_id": runID, "status": "cancelled"}
			} else {
				time.Sleep(40 * time.Millisecond)
				payload = map[string]any{"ok": true, "run_id": runID, "status": "running"}
			}
		}
		mu.Unlock()
		text, _ := json.Marshal(payload)
		frame, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      rpc.ID,
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(text)}},
				"isError": false,
			},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write(append(append([]byte("data: "), frame...), '\n', '\n'))
	}))
	defer srv.Close()

	check := store.StartCheck{
		Name:     "suite",
		Argv:     []string{"go", "test", "-count=1", "./..."},
		Cwd:      ".",
		TimeoutS: 0.05,
		Exec:     "go-test",
		ExecLong: true,
		Args:     []string{"./..."},
	}
	_, err := finishSandboxCheck(context.Background(), newClient(srv.URL), "tok", check)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("err = %v, want timeout error", err)
	}
	mu.Lock()
	cancelled := sawCancel
	mu.Unlock()
	if !cancelled {
		t.Fatal("timeout did not issue workspace-exec-collect cancel=true")
	}
}
