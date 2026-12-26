package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func init() {
	defaultClaudeTokenLookup = func() (string, string) { panic("missing Claude token fixture") }
}

func fixtureClaudeToken() (string, string) { return "fake-token.fixture", "file" }

const absentClaudeRemedy = "claude needs CLAUDE_CODE_OAUTH_TOKEN and it is absent: checked the daemon's environment, then ~/.config/ailang/secrets.env; run \"claude setup-token\", then add the line export CLAUDE_CODE_OAUTH_TOKEN='<token>'"

func TestParseClaudeToken(t *testing.T) {
	key := claudeTokenKey + "="
	for _, prefix := range []string{"", "export ", "\t export\t "} {
		for _, quote := range []string{"", "'", "\""} {
			raw := "OTHER=ignore\n# " + key + "ignore\n" + prefix + key + quote + "fake=token" + quote + " \t"
			if v, s := parseClaudeToken([]byte(raw)); v != "fake=token" || s != "file" {
				t.Fatal("valid form refused")
			}
		}
	}
	for i, tc := range []struct{ raw, value, state string }{
		{"OTHER=unused", "", "absent"}, {key + "a", "a", "file"},
		{key + strings.Repeat("x", 4096), strings.Repeat("x", 4096), "file"},
		{key + strings.Repeat("x", 4097), "", "malformed"},
		{key + "$x", "", "malformed"}, {key + "`x`", "", "malformed"}, {key + "a\\b", "", "malformed"},
		{key + "'a b'", "", "malformed"}, {key + "'a", "", "malformed"}, {key + "'a' tail", "", "malformed"},
		{key + " a", "", "malformed"}, {key + "old\n" + key + "new", "new", "file"},
		{key + "old\n" + key + "$bad", "", "malformed"}, {key + "old\n" + key, "", "absent"},
		{key + "a\r\n", "", "malformed"}, {"export" + key + "a", "", "absent"},
		{key + "old\n" + key + "''", "", "absent"}, {key + "old\n" + key + "\"\"", "", "absent"},
	} {
		if v, s := parseClaudeToken([]byte(tc.raw)); v != tc.value || s != tc.state {
			t.Fatalf("case %d: unexpected parser result", i)
		}
	}
}

func TestClaudeTokenFileRules(t *testing.T) {
	for _, tc := range []struct {
		name            string
		mode            os.FileMode
		size, uidOffset int
		link            bool
		state           string
	}{
		{"missing", 0, 0, 0, false, "absent"}, {"readonly", 0400, 0, 0, false, "file"},
		{"private", 0600, 0, 0, false, "file"}, {"linked", 0600, 0, 0, true, "file"},
		{"limit", 0600, 65536, 0, false, "file"}, {"group", 0640, 0, 0, false, "insecure"},
		{"writable", 0620, 0, 0, false, "insecure"}, {"other-writable", 0602, 0, 0, false, "insecure"},
		{"linked-public", 0644, 0, 0, true, "insecure"}, {"owner", 0600, 0, 1, false, "insecure"},
		{"directory", 0, 0, 0, false, "unreadable"}, {"fifo", 0, 0, 0, false, "unreadable"},
		{"oversize", 0600, 65537, 0, false, "unreadable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "token")
			switch tc.name {
			case "missing":
			case "directory":
				scheduleTestOK(t, os.Mkdir(p, 0700))
			case "fifo":
				scheduleTestOK(t, syscall.Mkfifo(p, 0600))
			default:
				raw := claudeTokenKey + "=fake-token\n"
				if tc.size > 0 {
					raw += strings.Repeat(" ", tc.size-len(raw))
				}
				scheduleTestOK(t, os.WriteFile(p, []byte(raw), tc.mode))
				scheduleTestOK(t, os.Chmod(p, tc.mode))
			}
			if tc.link {
				scheduleTestOK(t, os.Symlink(p, p+".link"))
				p += ".link"
			}
			done := make(chan bool, 1)
			go func() {
				v, s := readClaudeTokenFile(p, os.Geteuid()+tc.uidOffset)
				want := ""
				if tc.state == "file" {
					want = "fake-token"
				}
				done <- s == tc.state && v == want
			}()
			select {
			case ok := <-done:
				if !ok {
					t.Fatal("unexpected file result")
				}
			case <-time.After(30 * time.Second):
				t.Fatal("file read blocked")
			}
		})
	}
}

func TestClaudeTokenLookupOrder(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, tc := range []struct{ value, want, state string }{{"fake-env", "fake-env", "env"}, {"$bad", "", "malformed"}, {strings.Repeat("x", 4097), "", "malformed"}} {
		t.Setenv(claudeTokenKey, tc.value)
		v, s := resolveClaudeToken(func() (string, string) { t.Fatal("environment must decide"); return "", "" })
		if v != tc.want || s != tc.state {
			t.Fatal("unexpected environment result")
		}
	}
	t.Setenv(claudeTokenKey, "")
	p := filepath.Join(os.Getenv("HOME"), ".config/ailang/secrets.env")
	scheduleTestOK(t, os.MkdirAll(filepath.Dir(p), 0700))
	if v, s := lookupClaudeToken(); v != "" || s != "absent" {
		t.Fatal("missing file must be absent")
	}
	for _, want := range []string{"fake-one", "fake-two", "$bad"} {
		scheduleTestOK(t, os.WriteFile(p, []byte(claudeTokenKey+"="+want), 0600))
		v, s := lookupClaudeToken()
		if want == "$bad" {
			if v != "" || s != "malformed" {
				t.Fatal("malformed rewrite")
			}
		} else if v != want || s != "file" {
			t.Fatal("fresh file required")
		}
	}
	d := Daemon{claudeTokenLookup: func() (string, string) { return "", "insecure" }}
	env, err := d.launchEnv("")
	want := strings.Replace(absentClaudeRemedy, "is absent", "is insecure", 1) + "; chmod 600 ~/.config/ailang/secrets.env (the preset's agent could not be read)"
	if _, ok := err.(*claudeTokenError); !ok || err.Error() != want || env != nil {
		t.Fatal("typed remedy mismatch")
	}
}

func TestClaudeTokenForgottenSeam(t *testing.T) {
	defer func() {
		if recover() != "missing Claude token fixture" {
			t.Fatal("missing sentinel panic")
		}
	}()
	_, _ = (&Daemon{}).launchEnv("claude")
}

func TestClaudeTokenOnePasswordRef(t *testing.T) {
	prev := claudeOnePasswordReader
	t.Cleanup(func() { claudeOnePasswordReader = prev })

	var gotRef string
	claudeOnePasswordReader = func(ref string) ([]byte, error) {
		gotRef = ref
		return []byte("sk-ant-oat01-resolved-from-1password"), nil
	}

	t.Setenv("HOME", t.TempDir())
	t.Setenv(claudeTokenKey, "")
	p := filepath.Join(os.Getenv("HOME"), ".config/ailang/secrets.env")
	scheduleTestOK(t, os.MkdirAll(filepath.Dir(p), 0700))
	scheduleTestOK(t, os.WriteFile(p, []byte("export CLAUDE_CODE_OAUTH_TOKEN='op://Private/Claude/oauth_token'\n"), 0600))

	val, state := lookupClaudeToken()
	if gotRef != "op://Private/Claude/oauth_token" {
		t.Fatalf("op reader ref = %q, want op://Private/Claude/oauth_token", gotRef)
	}
	if val != "sk-ant-oat01-resolved-from-1password" || state != "file" {
		t.Fatalf("lookupClaudeToken() = (%q, %q), want resolved token with state=file", val, state)
	}

	// Malformed op:// ref (missing field segment) must be rejected without calling op.
	gotRef = ""
	scheduleTestOK(t, os.WriteFile(p, []byte("export CLAUDE_CODE_OAUTH_TOKEN='op://Private/OnlyItem'\n"), 0600))
	val, state = lookupClaudeToken()
	if gotRef != "" || val != "" || state != "malformed" {
		t.Fatalf("bad op:// ref = (%q, %q, gotRef=%q), want malformed without op call", val, state, gotRef)
	}
}
