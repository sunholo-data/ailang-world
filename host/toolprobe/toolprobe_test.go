package toolprobe

import (
	"context"
	"errors"
	"os/exec"
	"reflect"
	"testing"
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
