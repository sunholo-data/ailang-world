package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type selfTransport func(*http.Request) (*http.Response, error)

func (f selfTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWhoami(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	token := strings.Repeat("a", 64)
	t.Setenv("WORLD_SESSION", token)
	old := whoamiTransport
	t.Cleanup(func() { whoamiTransport = old })
	for _, tc := range []struct {
		name   string
		args   []string
		status int
		code   int
		body   string
	}{
		{"argv", []string{token}, 0, 1, ""},
		{"down", nil, 0, 10, ""},
		{"expired", nil, 401, 11, ""},
		{"json", []string{"--json"}, 200, 0, `{"episode":"mine","secondsLeft":61,"grants":[],"git":{"base":"abcdef0123","behind":3,"ahead":0,"dirty":false}}`},
		{"base", nil, 200, 0, `{"episode":"mine","grants":[],"git":{"base":"abcdef0123","base_date":"date","base_subject":"subject","behind":3}}`},
		{"git-error", nil, 200, 0, `{"episode":"mine","grants":[],"git":{"error":"timed out"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			whoamiTransport = selfTransport(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("Authorization") != "Bearer "+token || r.URL.Path != "/v1/session/self" {
					t.Fatal("incorrect authenticated route")
				}
				if tc.status == 0 {
					return nil, errors.New("unavailable")
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: http.Header{}}, nil
			})
			var out, err bytes.Buffer
			code := runWhoami("http://127.0.0.1:1", tc.args, &out, &err)
			if code != tc.code {
				t.Fatalf("code %d: %s", code, err.String())
			}
			all := out.String() + err.String()
			if strings.Contains(all, token) {
				t.Fatal("credential leaked")
			}
			if code == 10 || code == 11 {
				for _, part := range []string{"what:", "why:", "next:"} {
					if !strings.Contains(all, part) {
						t.Fatal("missing three-part diagnostic")
					}
				}
			}
			if tc.name == "base" && !strings.Contains(out.String(), "Base abcdef0 (date, \"subject\") · dev is 3 commits ahead of it") {
				t.Fatal(out.String())
			}
			if tc.name == "git-error" && !strings.Contains(out.String(), "Base unknown: timed out") {
				t.Fatal(out.String())
			}
			if tc.name == "json" && (!strings.Contains(out.String(), `"episode":"mine"`) || !strings.Contains(out.String(), `"behind":3`) || !strings.Contains(out.String(), `"ahead":0`)) {
				t.Fatal(out.String())
			}
		})
	}

	const jsonPrefix = `{"episode":"mine","worktree":"","expiresAt":0,"secondsLeft":0,"grants":[],"addr":"","surface":""`
	const textPrefix = "World · mine\nworktree: \nsession: 0h0m left\ndaemon: \nsurface: \n"
	const public = `,"review":"https://one.ts.net/surface#review/mine"`
	const local = `,"review":"http://localhost:7123/surface#review/mine","review_local":true`
	for _, tc := range []struct{ name, input, tail, line string }{
		{"public", public, public, "Review: https://one.ts.net/surface#review/mine"},
		{"public false", public + `,"review_local":false`, public, "Review: https://one.ts.net/surface#review/mine"},
		{"local", local, local, "Review: http://localhost:7123/surface#review/mine (opens on the World machine only; no public --surface-origin is configured)"},
		{"missing", "", "", "Review: unavailable (this daemon does not supply a review link)"},
		{"null", `,"review":null`, "", "Review: unavailable (this daemon does not supply a review link)"},
		{"empty", `,"review":""`, "", "Review: unavailable (this daemon does not supply a review link)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			whoamiTransport = selfTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != "/v1/session/self" || r.Header.Get("Authorization") != "Bearer "+token {
					t.Fatal("incorrect authenticated route")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(jsonPrefix + tc.input + "}"))}, nil
			})
			for _, asJSON := range []bool{true, false} {
				var out, err bytes.Buffer
				var args []string
				want := textPrefix + tc.line + "\n"
				if asJSON {
					args = []string{"--json"}
					want = jsonPrefix + tc.tail + "}\n"
				}
				if code := runWhoami("http://127.0.0.1:1", args, &out, &err); code != 0 || err.Len() != 0 || out.String() != want || strings.Contains(out.String(), token) {
					t.Fatalf("JSON=%t: code or bytes differ", asJSON)
				}
			}
		})
	}
	var out, errw bytes.Buffer
	if runWhoami("", []string{"--help"}, &out, &errw) != 0 || !strings.Contains(out.String(), "Review links open the episode. JSON adds review and review_local when available.\n") {
		t.Fatal("whoami help differs")
	}
	guide, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	var commands []string
	for _, line := range strings.Split(string(guide), "\n") {
		if strings.HasPrefix(line, "/tmp/ailang-worldd --addr") && strings.Contains(line, "whoami") {
			commands = append(commands, line)
		}
	}
	if len(commands) != 1 || commands[0] != "/tmp/ailang-worldd --addr http://127.0.0.1:7644 whoami" {
		t.Fatal("quickstart whoami command differs")
	}
	whoamiTransport = selfTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "http://127.0.0.1:7644/v1/session/self" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Fatal("incorrect quickstart request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(jsonPrefix + local + "}"))}, nil
	})
	out.Reset()
	errw.Reset()
	if code := run(strings.Fields(commands[0])[1:], &out, &errw); code != 0 || errw.Len() != 0 || out.String() != textPrefix+"Review: http://localhost:7123/surface#review/mine (opens on the World machine only; no public --surface-origin is configured)\n" {
		t.Fatal("quickstart whoami bytes differ")
	}
}
