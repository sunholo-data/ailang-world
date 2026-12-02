package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const herdrAction = "oa-0123456789abcdef0123456789abcdef"

func herdrCapture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "herdr-e4", name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// The fake accepts the measured CLI argv only. A successful metadata write or
// pane run emits nothing, matching meta.json and run.json in the E4 captures.
func fakeOperatorHerdr(t *testing.T, home string) *operatorHerdrConfig {
	t.Helper()
	for _, kv := range os.Environ() {
		if key, _, _ := strings.Cut(kv, "="); strings.HasPrefix(key, "HERDR_") {
			t.Setenv(key, "")
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, name := range []string{"empty.json", "metadata.json", "restart.json", "missing.out"} {
		if err := os.WriteFile(filepath.Join(home, name), herdrCapture(t, name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	body := `#!/bin/sh
set -eu
[ "$0" = "$HOME/fake-herdr" ] || exit 41
if /usr/bin/env | /usr/bin/grep -E '^(HERDR_|AILANG_REGISTRY_API_KEY=)' >/dev/null; then exit 42; fi
printf '%s\n' "$*" >>"$HOME/herdr.calls"
[ "$1/$2" = "--session/w472e4" ] || exit 43
shift 2
case "$*" in
  'api snapshot')
    [ "$#" = 2 ] || exit 46
    [ ! -f "$HOME/snapshot-fail" ] || exit 1
    if [ -f "$HOME/snapshot" ]; then
      /bin/cat "$HOME/snapshot"
    else
      /usr/bin/sed "s/abc123/$(/bin/cat "$HOME/run-token")/" "$HOME/metadata.json"
    fi;;
  'pane report-metadata w1:p1 --source ailang-world --token run=oa-0123456789abcdef0123456789abcdef')
    [ "$#" = 7 ] || exit 46
    if [ -f "$HOME/herdr-store" ]; then
      [ "$(/usr/bin/sqlite3 -readonly "$(/bin/cat "$HOME/herdr-store")" "SELECT count(*) FROM operator_action_steps WHERE kind IN ('launch','herdr-handoff') AND phase='reserved'")" = 2 ] || exit 47
    fi
    printf '%s\n' 'oa-0123456789abcdef0123456789abcdef' >"$HOME/run-token";;
  "pane run w1:p1 $HOME/ailang-worldd operator-herdr-worker oa-0123456789abcdef0123456789abcdef"|"pane run w1:p1 $HOME/.ailang-world/bin/ailang-worldd operator-herdr-worker oa-0123456789abcdef0123456789abcdef")
    [ "$#" = 4 ] || exit 46
    case "$(/bin/cat "$HOME/run-mode" 2>/dev/null || :)" in
      missing) printf 'missing\n' >"$HOME/run-observed"; /bin/cat "$HOME/missing.out" >&2; exit 1;;
      lost) printf 'lost\n' >"$HOME/run-observed"; exit 1;;
      '') printf 'empty\n' >"$HOME/run-observed";;
      *) exit 44;;
    esac;;
  *) exit 45;;
esac
`
	path := filepath.Join(home, "fake-herdr")
	if err := os.WriteFile(path, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "run-token"), []byte("ready\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return &operatorHerdrConfig{Binary: path, Digest: serviceFileHash(path), Session: "w472e4", Workspace: "w1", Pane: "w1:p1", Terminal: "term_661a55834f43d1"}
}

func TestOperatorHerdrUnavailable(t *testing.T) {
	home := t.TempDir()
	c := runnerConfig{Home: home, UID: os.Getuid(), Herdr: fakeOperatorHerdr(t, home)}
	e := serviceEnv{}
	ctx := activationTestContext(t)
	t.Run("executable", func(t *testing.T) {
		missing := c
		missing.Herdr = &operatorHerdrConfig{Binary: filepath.Join(home, "absent")}
		if got := e.herdrReview(ctx, missing, "ready"); got.Block != "executable" {
			t.Fatalf("want executable blocker, got %+v", got)
		}
	})
	t.Run("socket", func(t *testing.T) {
		if got := e.herdrReview(ctx, c, "ready"); got.Block != "socket" {
			t.Fatalf("want socket blocker, got %+v", got)
		}
	})
	for _, row := range []struct{ name, capture, edit, want string }{
		{"version", "metadata.json", "0.9.4", "version"},
		{"workspace", "empty.json", "", "workspace or pane metadata"},
		{"ready", "metadata.json", "ready", ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			raw := string(herdrCapture(t, row.capture))
			if row.name == "version" {
				raw = strings.ReplaceAll(raw, "0.9.3", row.edit)
			} else if row.edit != "" {
				raw = strings.ReplaceAll(raw, "abc123", row.edit)
			}
			path := filepath.Join(home, "snapshot")
			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}
			err := c.Herdr.snapshot(ctx, c.Herdr.command(c), "ready")
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != row.want {
				t.Fatalf("snapshot: %q, want %q", got, row.want)
			}
		})
	}
	t.Run("confinement", func(t *testing.T) {
		if wrapper, err := e.herdrWrapper(c); err == nil || wrapper != "" {
			t.Fatalf("unconfined launcher accepted: %q %v", wrapper, err)
		}
	})
	raw, err := os.ReadFile(filepath.Join(home, "herdr.calls"))
	if err != nil || string(raw) != strings.Repeat("--session w472e4 api snapshot\n", 3) {
		t.Fatalf("expected the fake binary with read-only argv: %q %v", raw, err)
	}
}

func TestOperatorHerdrHandoffAdapter(t *testing.T) {
	t.Run("empty-success", func(t *testing.T) { testOperatorHerdrAdapter(t, "", "empty") })
	t.Run("missing-pane", func(t *testing.T) { testOperatorHerdrAdapter(t, "missing", "missing") })
}

func testOperatorHerdrAdapter(t *testing.T, mode, observed string) {
	home := t.TempDir()
	seedStartFixtureFile(t, filepath.Join(home, "run-mode"), []byte(mode))
	c := runnerConfig{Home: home, UID: os.Getuid(), Herdr: fakeOperatorHerdr(t, home)}
	e := serviceEnv{paths: servicePaths{Home: home, Record: filepath.Join(home, "service.json"), Binary: filepath.Join(home, "ailang-worldd")}}
	if err := os.WriteFile(e.paths.Binary, []byte("fixture, never executed by this fake"), 0700); err != nil {
		t.Fatal(err)
	}
	c.Executables = map[string]string{e.paths.Binary: serviceFileHash(e.paths.Binary)}
	if err := os.Mkdir(filepath.Dir(e.runnerPaths().Log), 0700); err != nil {
		t.Fatal(err)
	}
	job := operatorLaunchJob{config: c, secret: [32]byte{31, 5}}
	job.row.ID = herdrAction
	ctx := activationTestContext(t)
	call := c.Herdr.command(c)
	if err := e.dispatchOperatorHerdr(ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
		t.Fatalf("empty run output cannot confirm hand-off: %v", err)
	}
	path := e.herdrTicket(herdrAction)
	st, err := os.Lstat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("ticket mode: %v %v", st, err)
	}
	ticket, err := os.ReadFile(path)
	if err != nil || !reflect.DeepEqual(ticket, job.secret[:]) {
		t.Fatalf("ticket did not contain exact one-time grant: %v", err)
	}
	if err := e.dispatchOperatorHerdr(ctx, job, call); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second dispatch must stop on the existing ticket: %v", err)
	}
	log, err := os.ReadFile(filepath.Join(home, "herdr.calls"))
	want := "--session w472e4 pane report-metadata w1:p1 --source ailang-world --token run=" + herdrAction + "\n" +
		"--session w472e4 api snapshot\n--session w472e4 pane run w1:p1 " + shellQuote(e.paths.Binary) + " operator-herdr-worker " + herdrAction + "\n--session w472e4 api snapshot\n"
	if err != nil || string(log) != want {
		t.Fatalf("fixed fake herdr argv = %q, want %q: %v", log, want, err)
	}
	run, err := os.ReadFile(filepath.Join(home, "run-observed"))
	if err != nil || string(run) != observed+"\n" {
		t.Fatalf("fake must exercise its requested run arm: %q %v", run, err)
	}
	puts := func(context.Context, ...string) ([]byte, error) {
		t.Fatal("invalid id reached herdr")
		return nil, io.EOF
	}
	job.row.ID += "; false"
	if err := e.dispatchOperatorHerdr(ctx, job, puts); err == nil {
		t.Fatal("invalid opaque id accepted")
	}
}
