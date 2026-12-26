package daemon

import (
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

const claudeTokenKey = "CLAUDE_CODE_OAUTH_TOKEN"

var claudeTokenRE = regexp.MustCompile("^[A-Za-z0-9._~+/=-]+$")

var claudeOnePasswordReader = func(ref string) ([]byte, error) {
	return connector.ReadOnePasswordSecret(ref, "")
}

func isValidClaudeTokenOrOpRef(v string) bool {
	if strings.HasPrefix(v, "op://") {
		return connector.ValidateOnePasswordRef(v) == nil
	}
	return len(v) <= 4096 && claudeTokenRE.MatchString(v)
}

func parseClaudeToken(raw []byte) (value, state string) {
	state = "absent"
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.Trim(line, " \t")
		if strings.HasPrefix(line, "export ") || strings.HasPrefix(line, "export\t") {
			line = strings.TrimLeft(line[len("export"):], " \t")
		}
		v, ok := strings.CutPrefix(line, claudeTokenKey+"=")
		if !ok {
			continue
		}
		if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		switch {
		case v == "":
			value, state = "", "absent"
		case !isValidClaudeTokenOrOpRef(v):
			value, state = "", "malformed"
		default:
			value, state = v, "file"
		}
	}
	return
}

func readClaudeTokenFile(path string, uid int) (string, string) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if errors.Is(err, os.ErrNotExist) {
		return "", "absent"
	}
	if err != nil {
		return "", "unreadable"
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return "", "unreadable"
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", "unreadable"
	}
	if st.Uid != uint32(uid) || info.Mode().Perm()&0077 != 0 {
		return "", "insecure"
	}
	raw, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil || len(raw) > 65536 {
		return "", "unreadable"
	}
	return parseClaudeToken(raw)
}

func lookupClaudeToken() (string, string) {
	return resolveClaudeToken(func() (string, string) {
		home, err := os.UserHomeDir()
		if err != nil {
			u, err := user.LookupId(strconv.Itoa(os.Geteuid()))
			if err != nil {
				return "", "unreadable"
			}
			home = u.HomeDir
		}
		if !filepath.IsAbs(home) {
			return "", "unreadable"
		}
		return readClaudeTokenFile(filepath.Join(home, ".config/ailang/secrets.env"), os.Geteuid())
	})
}

func resolveClaudeToken(read func() (string, string)) (string, string) {
	var val, state string
	if v := os.Getenv(claudeTokenKey); v != "" {
		if !isValidClaudeTokenOrOpRef(v) {
			return "", "malformed"
		}
		val, state = v, "env"
	} else {
		val, state = read()
	}
	if (state == "env" || state == "file") && strings.HasPrefix(val, "op://") {
		resolved, err := claudeOnePasswordReader(val)
		if err != nil {
			return "", "unreadable"
		}
		tok := strings.TrimSpace(string(resolved))
		for i := range resolved {
			resolved[i] = 0
		}
		if tok == "" || len(tok) > 4096 || !claudeTokenRE.MatchString(tok) {
			return "", "malformed"
		}
		return tok, state
	}
	return val, state
}

var defaultClaudeTokenLookup = lookupClaudeToken

func (d *Daemon) launchEnv(agent string) ([]string, error) {
	if schedule.AgentLaunchAdmitted(agent, "unread") {
		return nil, nil
	}
	lookup := d.claudeTokenLookup
	if lookup == nil {
		lookup = defaultClaudeTokenLookup
	}
	value, state := lookup()
	if schedule.AgentLaunchAdmitted(agent, state) {
		return []string{claudeTokenKey + "=" + value}, nil
	}
	return nil, &claudeTokenError{state, agent != "claude"}
}

type claudeTokenError struct {
	state   string
	unknown bool
}

func (e *claudeTokenError) Error() string {
	msg := "claude needs CLAUDE_CODE_OAUTH_TOKEN and it is " + e.state + ": checked the daemon's environment, then ~/.config/ailang/secrets.env; run \"claude setup-token\", then add the line export CLAUDE_CODE_OAUTH_TOKEN='<token>'"
	if e.state == "insecure" {
		msg += "; chmod 600 ~/.config/ailang/secrets.env"
	}
	if e.unknown {
		msg += " (the preset's agent could not be read)"
	}
	return msg
}
