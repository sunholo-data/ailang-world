package main

// S11m M3 (judge-470 carry): what keeps the shared Chrome driver (testdata/passkey_cdp.mjs,
// startPasskeyBrowser) away from the HOME it inherits, and that a forced budget expiry reaps the
// whole Chrome process tree. Gated like every passkey browser test.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"golang.org/x/sys/unix"
)

// chromeTree is pid and every live descendant, from one kernel process table read, and the
// members outside pid's process group.
func chromeTree(t *testing.T, pid int) (tree, outside []int) {
	t.Helper()
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		t.Fatal(err)
	}
	tree = []int{pid}
	for grew := true; grew; {
		grew = false
		for _, p := range procs {
			child, parent := int(p.Proc.P_pid), int(p.Eproc.Ppid)
			if slices.Contains(tree, parent) && !slices.Contains(tree, child) {
				tree, grew = append(tree, child), true
			}
		}
	}
	for _, p := range procs {
		if slices.Contains(tree, int(p.Proc.P_pid)) && int(p.Eproc.Pgid) != pid {
			outside = append(outside, int(p.Proc.P_pid))
		}
	}
	return tree, outside
}

func TestPasskeyBrowserConfinement(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "fixture", Value: "1", MaxAge: 600})
		_, _ = w.Write([]byte("<!doctype html><title>confine</title><input type=password>"))
	}))
	t.Cleanup(page.Close)
	t.Run("inherited-home-untouched", func(t *testing.T) {
		inherited := t.TempDir()
		t.Setenv("HOME", inherited) // before the driver starts: the HOME Chrome would inherit
		drove := false
		t.Run("session", func(t *testing.T) {
			b := startPasskeyBrowser(t)
			drove = true
			b.do(t, nil, "tab", map[string]any{})
			b.do(t, nil, "openCard", map[string]any{"url": page.URL + "/", "raw": true})
			// Storage and cookies are what Chrome encrypts with a keychain key.
			var stored bool
			b.do(t, &stored, "waitFor", map[string]any{"ms": 10000, "expression": `(() => { localStorage.setItem('k', 'v');
 sessionStorage.setItem('s', 't'); return localStorage.getItem('k') === 'v' && sessionStorage.getItem('s') === 't' &&
 document.cookie.includes('fixture=1'); })()`})
			if !stored {
				t.Fatal("page storage unavailable")
			}
		})
		if !drove {
			t.Skip("SKIP COUNTED: the driver did not start (startPasskeyBrowser)")
		}
		entries, err := os.ReadDir(inherited)
		if err != nil || len(entries) != 0 {
			t.Fatalf("the driver wrote into the inherited HOME: %d entries %v", len(entries), err)
		}
	})
	t.Run("forced-expiry-reaps-tree", func(t *testing.T) {
		ctx, expire := context.WithCancel(context.Background())
		defer expire()
		var tree []int
		t.Run("driver", func(t *testing.T) {
			b := startPasskeyBrowserFrom(t, ctx)
			b.do(t, nil, "tab", map[string]any{})
			b.do(t, nil, "openCard", map[string]any{"url": page.URL + "/", "raw": true})
			var outside []int
			if tree, outside = chromeTree(t, b.pid); b.pid <= 0 || len(tree) < 2 || len(outside) != 0 {
				t.Fatalf("Chrome %d: helpers %v, outside its process group %v", b.pid, tree, outside)
			}
			expire() // the budget's expiry path: the driver is killed, not asked to stop
			if err := b.call(nil, "waitFor", map[string]any{"expression": "true"}); err == nil {
				t.Fatal("the driver answered after its budget was forced to expire")
			}
		})
		if tree == nil {
			t.Skip("SKIP COUNTED: the driver did not start (startPasskeyBrowser)")
		}
		// The driver's cleanup has returned: nothing it started may still run.
		var alive []int
		for _, pid := range tree {
			if err := unix.Kill(pid, 0); !errors.Is(err, unix.ESRCH) {
				alive = append(alive, pid)
			}
		}
		if len(tree) == 0 || len(alive) != 0 {
			t.Fatalf("forced expiry left %d of %d Chrome processes running: %v", len(alive), len(tree), alive)
		}
	})
}
