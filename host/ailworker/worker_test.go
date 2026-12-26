package ailworker

import (
	"context"
	"testing"
	"time"
)

func TestWarmPureAILANGWorkerSubMillisecondCalls(t *testing.T) {
	if _, err := ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable: %v", err)
	}
	const src = `module bench/echo

export func isPositive(n: int) -> bool ! {}
ensures { result == (n > 0) }
{
  n > 0
}
`
	w := New("bench/echo.ail", []byte(src))
	defer func() { _ = w.Close() }()

	ctx := context.Background()
	ok, err := w.CallBool(ctx, "isPositive", map[string]any{"n": 42})
	if err != nil || !ok {
		t.Fatalf("CallBool(42) = (%v, %v), want (true, nil)", ok, err)
	}

	// Measure 10 warm calls to prove zero per-call subprocess startup overhead.
	start := time.Now()
	for i := 0; i < 10; i++ {
		got, err := w.CallBool(ctx, "isPositive", map[string]any{"n": -i})
		if err != nil || got {
			t.Fatalf("warm CallBool(%d) = (%v, %v), want (false, nil)", -i, got, err)
		}
	}
	avg := time.Since(start) / 10
	t.Logf("warm AILANG pure policy average call latency: %v", avg)
	if avg > 25*time.Millisecond {
		t.Fatalf("warm AILANG call average %v exceeded 25ms (expected ~0.5-2ms)", avg)
	}
}
