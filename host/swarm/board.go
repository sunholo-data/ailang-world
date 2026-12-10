package swarm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Shared board message kinds.
const (
	KindCheckout = "checkout"
	KindPost     = "post"
	KindHandoff  = "handoff"
	KindCheckin  = "checkin"
	KindError    = "error"
)

// BoardMessage is a single append-only entry on the World-brokered swarm board.
type BoardMessage struct {
	Seq        int    `json:"seq"`
	Timestamp  string `json:"timestamp"`
	From       string `json:"from"`
	Kind       string `json:"kind"`
	PackageDir string `json:"package_dir,omitempty"`
	Body       string `json:"body"`
}

// Board is a mutex-protected, append-only JSONL message board for coordinating
// swarm workers outside the git worktree.
type Board struct {
	mu       sync.Mutex
	path     string
	now      func() time.Time
	messages []BoardMessage
}

// OpenBoard initializes a Board backed by path (if non-empty). Existing JSONL
// entries at path are loaded so sequence numbers continue monotonically.
func OpenBoard(path string) (*Board, error) {
	return openBoardWithClock(path, time.Now)
}

func openBoardWithClock(path string, now func() time.Time) (*Board, error) {
	if now == nil {
		now = time.Now
	}
	b := &Board{
		path: path,
		now:  now,
	}
	if path == "" {
		return b, nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("swarm: create board dir: %w", err)
	}

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return b, nil
		}
		return nil, fmt.Errorf("swarm: open board %q: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	br := bufio.NewReader(f)
	for {
		line, readErr := br.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var msg BoardMessage
			if err := json.Unmarshal(trimmed, &msg); err != nil {
				return nil, fmt.Errorf("swarm: parse board line: %w", err)
			}
			b.messages = append(b.messages, msg)
		}
		if readErr != nil {
			break
		}
	}
	return b, nil
}

// Post validates msg, assigns the next monotonic sequence number and timestamp,
// appends it to the JSONL file (if configured), and stores it in memory.
func (b *Board) Post(msg BoardMessage) (BoardMessage, error) {
	if !isValidBoardKind(msg.Kind) {
		return BoardMessage{}, fmt.Errorf("swarm: invalid board message kind %q", msg.Kind)
	}
	if msg.From == "" {
		return BoardMessage{}, errors.New("swarm: board message from is required")
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	nextSeq := 1
	if n := len(b.messages); n > 0 {
		nextSeq = b.messages[n-1].Seq + 1
	}
	msg.Seq = nextSeq
	if msg.Timestamp == "" {
		msg.Timestamp = b.now().UTC().Format(time.RFC3339Nano)
	}

	if b.path != "" {
		line, err := json.Marshal(msg)
		if err != nil {
			return BoardMessage{}, fmt.Errorf("swarm: marshal board message: %w", err)
		}
		line = append(line, '\n')
		f, err := os.OpenFile(b.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return BoardMessage{}, fmt.Errorf("swarm: open board for append: %w", err)
		}
		_, writeErr := f.Write(line)
		closeErr := f.Close()
		if writeErr != nil {
			return BoardMessage{}, fmt.Errorf("swarm: append board message: %w", writeErr)
		}
		if closeErr != nil {
			return BoardMessage{}, fmt.Errorf("swarm: close board after append: %w", closeErr)
		}
	}

	b.messages = append(b.messages, msg)
	return msg, nil
}

// Read returns a copy of all board messages with Seq > sinceSeq.
func (b *Board) Read(sinceSeq int) []BoardMessage {
	b.mu.Lock()
	defer b.mu.Unlock()

	var out []BoardMessage
	for _, m := range b.messages {
		if m.Seq > sinceSeq {
			out = append(out, m)
		}
	}
	return out
}

// Snapshot returns a copy of every message currently on the board.
func (b *Board) Snapshot() []BoardMessage {
	return b.Read(0)
}

func isValidBoardKind(kind string) bool {
	switch kind {
	case KindCheckout, KindPost, KindHandoff, KindCheckin, KindError:
		return true
	default:
		return false
	}
}
