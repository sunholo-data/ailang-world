package worktree

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestWithCommandTimeoutClampsGitCap(t *testing.T) {
	for _, tc := range []struct{ requested, want time.Duration }{
		{time.Hour, 30 * time.Second},
		{2 * time.Second, 2 * time.Second},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		ctx = WithCommandTimeout(ctx, tc.requested)
		_, err := Output(ctx, "/usr/bin/false", []string{"noop"})
		if err == nil || !strings.Contains(err.Error(), "timed out after "+tc.want.String()+":") {
			t.Fatalf("git cap for %v: %v", tc.requested, err)
		}
	}
}

func TestWithNetworkTimeoutClampsNetworkCap(t *testing.T) {
	for _, tc := range []struct{ requested, want time.Duration }{
		{time.Hour, MaxNetworkTimeout},
		{90 * time.Second, 90 * time.Second},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		ctx = WithNetworkTimeout(ctx, tc.requested)
		_, err := Output(ctx, "/usr/bin/false", []string{"noop"})
		if err == nil || !strings.Contains(err.Error(), "timed out after "+tc.want.String()+":") {
			t.Fatalf("network cap for %v: %v", tc.requested, err)
		}
	}
}

func TestAddUsesCheckoutTimeoutAndRespectsOverride(t *testing.T) {
	// Default Add uses CheckoutTimeout (2m).
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := Add(ctx, "/usr/bin/false", "/repo", "/dir", "", "")
	if err == nil || !strings.Contains(err.Error(), "timed out after "+CheckoutTimeout.String()+":") {
		t.Fatalf("Add default timeout = %v, want %v", err, CheckoutTimeout)
	}

	// Explicit WithCommandTimeout override still applies to Add.
	ctx2, cancel2 := context.WithCancel(t.Context())
	cancel2()
	ctx2 = WithCommandTimeout(ctx2, 5*time.Second)
	err = Add(ctx2, "/usr/bin/false", "/repo", "/dir", "", "")
	if err == nil || !strings.Contains(err.Error(), "timed out after 5s:") {
		t.Fatalf("Add overridden timeout = %v, want 5s", err)
	}

	// Default AddExisting also uses CheckoutTimeout (2m).
	ctx3, cancel3 := context.WithCancel(t.Context())
	cancel3()
	err = AddExisting(ctx3, "/usr/bin/false", "/repo", "/dir", "main")
	if err == nil || !strings.Contains(err.Error(), "timed out after "+CheckoutTimeout.String()+":") {
		t.Fatalf("AddExisting default timeout = %v, want %v", err, CheckoutTimeout)
	}
}
