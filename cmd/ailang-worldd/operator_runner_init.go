package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const runnerInitUsage = "ailang-worldd service runner init [--out FILE] [--presets-dir DIR] [--install-gh] [--replace]"
const runnerInitGHFix = "brew install gh && gh auth login; then ailang-worldd service runner init"
const runnerSystemGit = "/usr/bin/git"

// maxRunnerPresets is checkRunnerConfig's bound on preset_names.
const maxRunnerPresets = 16

type runnerInitRefusal struct{ why, next string }

func (r runnerInitRefusal) Error() string { return r.why }

// initRunner writes a proposed runner configuration from what this machine already has. It asks
// nothing and installs nothing: the file has no authority until the attended
// `service runner install --config` shows it and gets a typed y.
func (e serviceEnv) initRunner(args []string, out, errOut io.Writer) int {
	refuse := func(err error) int {
		next := "fix the cause, then run " + runnerInitUsage
		var r runnerInitRefusal
		if errors.As(err, &r) {
			next = r.next
		}
		return serviceMessage(errOut, "runner init refused", err.Error(), next, 1)
	}
	root := filepath.Dir(e.paths.Record)
	defaultPresets := filepath.Join(root, "presets")
	fs := flag.NewFlagSet("service runner init", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	outFile := fs.String("out", filepath.Join(root, "runner.json"), "")
	presetsDir := fs.String("presets-dir", defaultPresets, "")
	installGH := fs.Bool("install-gh", false, "")
	replace := fs.Bool("replace", false, "")
	if err := fs.Parse(args); err != nil {
		return refuse(err)
	}
	if fs.NArg() != 0 {
		return refuse(fmt.Errorf("unexpected argument %q", fs.Arg(0)))
	}

	login := e.runnerLogin
	if login == nil {
		login = actualRunnerLogin
	}
	uid, home, err := login()
	if err != nil || uid == 0 || home != e.paths.Home {
		return refuse(errors.New("runner requires the non-root login user, with HOME set to the login home"))
	}
	r, err := readServiceRecord(e.paths)
	if err != nil || r.Uninstalled {
		return refuse(runnerInitRefusal{"the World service is not installed", "ailang-worldd service install"})
	}
	c := runnerConfig{Home: home, UID: uid, Address: r.Address, Backend: "headless",
		Executables: map[string]string{r.Binary: r.BinarySHA256}}
	if c.World, err = store.CanonicalPath(r.Store); err != nil {
		return refuse(err)
	}
	if c.Credentials, err = store.CanonicalPath(r.Credentials); err != nil {
		return refuse(err)
	}
	ghCopy := filepath.Join(filepath.Dir(e.paths.Binary), "gh")
	file, err := e.runnerInitOut(*outFile, *replace, c, ghCopy)
	if err != nil {
		return refuse(err)
	}
	dir, err := filepath.Abs(*presetsDir)
	if err != nil {
		return refuse(err)
	}

	// Everything that can refuse without a write runs before gh is copied.
	notes := []string{}
	note := func(format string, a ...any) { notes = append(notes, fmt.Sprintf(format, a...)) }
	git, err := filepath.EvalSymlinks(runnerSystemGit)
	if err == nil {
		err = runnerPath(home, git, uid, false, 0)
	}
	if err != nil {
		return refuse(runnerInitRefusal{fmt.Sprintf("%s is not usable: %v", runnerSystemGit, err), "xcode-select --install; then ailang-worldd service runner init"})
	}
	c.Executables[git] = serviceFileHash(git)
	runnerInitPresets(&c, dir, r.Workspace, git, note)
	if len(c.PresetNames) == 0 {
		return refuse(runnerInitRefusal{strings.Join(append([]string{"no usable launch preset in " + dir}, notes...), "; "),
			"ailang-worldd preset init --help; create a preset, then run service runner init again"})
	}
	gh, copied, err := e.runnerInitGH(home, uid, ghCopy, *installGH)
	if err != nil {
		return refuse(err)
	}
	c.Executables[gh] = serviceFileHash(gh)
	c.ToolDirs = []string{filepath.Dir(gh)}

	if err := e.checkRunnerConfig(c); err != nil {
		return refuse(err)
	}
	for _, remote := range c.FinishRemotes {
		if _, err := planOperatorFinishAuth(c, remote); err != nil {
			return refuse(err)
		}
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return refuse(err)
	}
	if len(b) >= 16384 {
		return refuse(errors.New("the configuration is over the runner's 16 KiB bound"))
	}
	e.note(file)
	if err := writeFinishBody(file, string(b)+"\n"); err != nil { // CreateTemp's 0600, then rename
		return refuse(err)
	}

	fmt.Fprintf(out, "wrote %s\n  service: %s at %s\n  presets: %s\n  gh: %s\n", file, r.Binary, r.Address, strings.Join(c.PresetNames, ", "), gh)
	if len(c.FinishRemotes) != 0 {
		fmt.Fprintf(out, "  finish remotes: %s\n", strings.Join(c.FinishRemotes, ", "))
	} else {
		note("no preset has a github.com remote, so browser finish stays blocked")
	}
	if copied {
		note("gh was copied to %s; after upgrading gh, run service runner init --install-gh --replace, then uninstall and install the runner", gh)
	}
	if dir != defaultPresets {
		note("the runner itself reads presets from %s, not %s", defaultPresets, dir)
	}
	if slices.ContainsFunc(c.FinishRemotes, func(s string) bool { return !strings.HasPrefix(s, "https://") }) {
		note("an SSH remote needs a key ssh can use without a prompt; set finish_ssh_socket to use a login agent")
	}
	note("starting episodes from the browser also needs codex pinned in executables, with its directory in tool_dirs")
	for _, n := range notes {
		fmt.Fprintf(out, "note: %s\n", n)
	}
	fmt.Fprintf(out, "next: ailang-worldd service runner install --config %s\n", shellQuote(file))
	return exitOK
}

// runnerInitOut resolves --out. It never replaces a file World itself reads, and replaces an
// earlier proposal only with --replace.
func (e serviceEnv) runnerInitOut(path string, replace bool, c runnerConfig, ghCopy string) (string, error) {
	file, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(file))
	if err != nil {
		return "", err
	}
	file = filepath.Join(dir, filepath.Base(file))
	existing, statErr := os.Lstat(file)
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return "", statErr
	}
	p, q := e.paths, e.runnerPaths()
	for _, used := range []string{p.Plist, p.Binary, p.Record, p.Lock, p.Log, q.Plist, q.Record, q.Log, c.World, c.Credentials, ghCopy} {
		st, err := os.Lstat(used)
		if used == file || statErr == nil && err == nil && os.SameFile(existing, st) {
			return "", fmt.Errorf("--out %s is a file World uses", file)
		}
	}
	if statErr != nil {
		return file, nil
	}
	if !existing.Mode().IsRegular() {
		return "", fmt.Errorf("--out %s is not a regular file", file)
	}
	if !replace {
		return "", runnerInitRefusal{file + " already exists", "review it and install it, or run again with --replace (or another --out)"}
	}
	return file, nil
}

// runnerInitPresets fills preset_names and finish_remotes from the presets directory. A skipped
// remote URL is never printed: it can carry a credential.
func runnerInitPresets(c *runnerConfig, dir, workspace, git string, note func(string, ...any)) {
	for _, name := range presetNames(dir) {
		if name == "se-tools" {
			continue // reserved: a grant set, not a launch preset
		}
		path := filepath.Join(dir, name+".json")
		var p launchPreset
		err := presetLayout(path, workspace)
		if err == nil {
			var b []byte
			if b, err = os.ReadFile(path); err == nil {
				err = strictPresetJSON(b, &p)
			}
		}
		if err != nil {
			why, _, _ := strings.Cut(err.Error(), "\n")
			note("preset %s skipped: %s", name, why)
			continue
		}
		if p.Schema != "world/preset/v1" || p.Name != name || len(name) > verbs.MaxPresetName || !verbs.EpisodeIDPattern.MatchString(name) {
			note("preset %s skipped: its schema or name is invalid", name)
			continue
		}
		if len(c.PresetNames) == maxRunnerPresets {
			note("only the first %d presets are included; edit preset_names to choose others", maxRunnerPresets)
			return
		}
		c.PresetNames = append(c.PresetNames, name)

		repo, err := expandPresetPath(p.Repo)
		var remote string
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			remote, err = worktree.Output(ctx, git, []string{"-C", repo, "remote", "get-url", p.Remote})
			cancel()
		}
		if err != nil {
			note("preset %s: cannot read remote %q of its repository, so it is not in finish_remotes", name, p.Remote)
			continue
		}
		remote = strings.TrimSpace(remote)
		if _, err := finishRepository(remote); err != nil || len(remote) > 512 {
			note("preset %s: remote %q is not a plain github.com URL, so it is not in finish_remotes", name, p.Remote)
			continue
		}
		if !slices.Contains(c.FinishRemotes, remote) {
			c.FinishRemotes = append(c.FinishRemotes, remote)
		}
	}
	if len(c.FinishRemotes) != 0 {
		c.FinishHTTPSHelper = "gh"
	}
}

// runnerInitGH returns a gh the runner can pin, and whether it is World's own copy. Homebrew
// keeps gh below group-writable directories, which runnerPath refuses, so by default such a gh is
// copied beside the installed World binary. An existing good copy is kept, because an installed
// runner may pin its digest; --install-gh refreshes it.
func (e serviceEnv) runnerInitGH(home string, uid int, ghCopy string, install bool) (string, bool, error) {
	usable := func(path string) bool {
		st, err := os.Lstat(path)
		if err != nil || st.Mode().Perm()&0100 == 0 || filepath.Base(path) != "gh" || strings.ContainsAny(path, ":\n") {
			return false
		}
		// Its directory leads the runner's PATH, so it must not bring another git with it.
		_, gitErr := os.Lstat(filepath.Join(filepath.Dir(path), "git"))
		return errors.Is(gitErr, os.ErrNotExist) && runnerPath(home, path, uid, false, 0) == nil
	}
	found, err := exec.LookPath("gh")
	if err == nil {
		found, err = filepath.EvalSymlinks(found)
	}
	if err != nil {
		if !install && usable(ghCopy) {
			return ghCopy, true, nil
		}
		return "", false, runnerInitRefusal{"gh is not on PATH", runnerInitGHFix}
	}
	if !install && usable(found) {
		return found, found == ghCopy, nil
	}
	if !install && usable(ghCopy) {
		return ghCopy, true, nil
	}
	if filepath.Base(found) != "gh" {
		return "", false, runnerInitRefusal{"gh on PATH is a link to " + found + ", not the GitHub CLI binary", runnerInitGHFix}
	}
	if found != ghCopy {
		if err := serviceSafePath(home, ghCopy); err != nil {
			return "", false, err
		}
		b, err := os.ReadFile(found)
		if err != nil {
			return "", false, err
		}
		if err := e.atomic(ghCopy, b, 0755); err != nil {
			return "", false, err
		}
	}
	if !usable(ghCopy) {
		return "", false, runnerInitRefusal{ghCopy + " is not usable by the runner (ownership, permissions, or a git beside it)",
			"make " + filepath.Dir(ghCopy) + " writable only by you (chmod go-w) and remove any git from it, then run service runner init --install-gh"}
	}
	return ghCopy, true, nil
}
