package toolprobe

import (
	"context"
	"errors"
	"os/exec"
	"reflect"
	"testing"
	"time"
)

func TestBoundedOutputWriter(t *testing.T) {
	cancels := 0
	out := cappedOutput{left: 4, overflow: func() { cancels++ }}
	for _, step := range []struct {
		chunk, retained string
		cancels         int
	}{
		{"ab", "ab", 0}, {" cd", "ab c", 1}, {"ef", "ab c", 1},
	} {
		n, err := out.Write([]byte(step.chunk))
		if n != len(step.chunk) || err != nil || out.buf.String() != step.retained ||
			out.exceeded != (step.cancels > 0) || cancels != step.cancels {
			t.Fatalf("write %q: n=%d err=%v retained=%q overflow=%v cancels=%d", step.chunk, n, err, out.buf.String(), out.exceeded, cancels)
		}
	}
}

func TestOutputEnvBoundedOmitsOverflow(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		out, stderr  []byte
	}{
		{"exact", "printf 1234; printf 1234 >&2; exit 1", []byte("1234"), []byte("1234")},
		{"stderr", "printf 1234; printf 12345 >&2", []byte("1234"), nil},
		{"stdout", "printf 1234 >&2; printf 12345", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, stderr, err := OutputEnvBounded(context.Background(), "/bin/sh", t.TempDir(), nil, 4, 4, "-c", tc.script)
			var exit *exec.ExitError
			errOK := err == nil
			switch tc.name {
			case "exact":
				errOK = errors.As(err, &exit) && exit.ExitCode() == 1
			case "stdout":
				errOK = errors.Is(err, ErrOutputTooLarge)
			}
			if !errOK || !reflect.DeepEqual(out, tc.out) || !reflect.DeepEqual(stderr, tc.stderr) {
				t.Fatalf("stdout=%q stderr=%q err=%v, want stdout=%q stderr=%q", out, stderr, err, tc.out, tc.stderr)
			}
		})
	}
}

func TestStreamEnvBoundedTimeoutDeliversChunksBeforeExit(t *testing.T) {
	var chunks []string
	var first time.Time
	out, _, err := StreamEnvBoundedTimeout(context.Background(), 10*time.Second, "/bin/sh", t.TempDir(), nil, 8, 1024, func(p []byte) {
		if first.IsZero() {
			first = time.Now()
		}
		chunks = append(chunks, string(p))
	}, "-c", "printf one; sleep 0.5; printf two")
	exited := time.Now()
	if err != nil || string(out) != "onetwo" || !reflect.DeepEqual(chunks, []string{"one", "two"}) {
		t.Fatalf("out=%q chunks=%q err=%v", out, chunks, err)
	}
	if lead := exited.Sub(first); lead < 300*time.Millisecond {
		t.Fatalf("first chunk arrived %v before exit; output was held until the process ended", lead)
	}

	streamed := ""
	_, _, err = StreamEnvBoundedTimeout(context.Background(), 10*time.Second, "/bin/sh", t.TempDir(), nil, 4, 1024, func(p []byte) {
		streamed += string(p)
	}, "-c", "printf 123456")
	if !errors.Is(err, ErrOutputTooLarge) || streamed != "1234" {
		t.Fatalf("overflow streamed=%q err=%v", streamed, err)
	}
}

func TestOutputEnvBoundedTimeout(t *testing.T) {
	t.Run("explicit_timeout_cancels_slow_command", func(t *testing.T) {
		start := time.Now()
		_, _, err := OutputEnvBoundedTimeout(context.Background(), 150*time.Millisecond, "/bin/sh", t.TempDir(), nil, 1024, 1024, "-c", "sleep 5")
		elapsed := time.Since(start)
		if err == nil {
			t.Fatal("expected timeout error from slow command, got nil")
		}
		if elapsed > 3*time.Second {
			t.Fatalf("slow command took %v, expected cancellation near 150ms", elapsed)
		}
	})

	t.Run("non_positive_timeout_falls_back_to_default", func(t *testing.T) {
		out, stderr, err := OutputEnvBoundedTimeout(context.Background(), 0, "/bin/sh", t.TempDir(), nil, 1024, 1024, "-c", "printf ok")
		if err != nil || string(out) != "ok" || len(stderr) != 0 {
			t.Fatalf("stdout=%q stderr=%q err=%v, want stdout=%q stderr=\"\" err=nil", out, stderr, err, "ok")
		}
	})
}
