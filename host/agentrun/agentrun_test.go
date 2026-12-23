package agentrun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

func TestStartWorkerEnvironmentAndFiles(t *testing.T) {
	const probe = "WORLD_AGENTRUN_WORKER_PROBE"
	const binding = "WORLD_OPERATOR_CONFIG_SHA256"
	const digest = "test-config-digest"
	messages := []string{"fd 3", "fd 4"}
	if os.Getenv(probe) == "1" {
		for _, name := range childenv.RegistryVariables {
			if _, ok := os.LookupEnv(name); ok {
				fmt.Fprintln(os.Stderr, "worker inherited", name)
				t.Fail()
			}
		}
		if os.Getenv(binding) != digest || syscall.Getpgrp() != os.Getpid() {
			fmt.Fprintln(os.Stderr, "worker lost config binding or did not lead its process group")
			t.Fail()
		}
		for i, message := range messages {
			f := os.NewFile(uintptr(3+i), message)
			if _, err := f.WriteString(message); err != nil {
				fmt.Fprintln(os.Stderr, err)
				t.Fail()
			}
			f.Close()
		}
		if _, err := io.Copy(os.Stderr, os.Stdin); err != nil {
			t.Error(err)
		}
		return
	}
	for _, name := range childenv.RegistryVariables {
		t.Setenv(name, "registry-canary")
	}
	t.Setenv(probe, "1")
	t.Setenv(binding, digest)
	dir := t.TempDir()
	files := []*os.File{testOutputFile(t, dir), testOutputFile(t, dir)}
	stderr := testOutputFile(t, dir)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd, err := StartWorker(bin, []string{"-test.run=^TestStartWorkerEnvironmentAndFiles$"}, strings.NewReader("handoff"), stderr, files)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		body, readErr := os.ReadFile(stderr.Name())
		if err != nil || readErr != nil || string(body) != "handoff" {
			t.Fatalf("worker exit = %v, stderr = %q (%v)", err, body, readErr)
		}
	case <-time.After(time.Minute):
		_ = cmd.Process.Kill()
		t.Fatal("worker did not exit")
	}
	for i, f := range files {
		if body, err := os.ReadFile(f.Name()); err != nil || string(body) != messages[i] {
			t.Errorf("worker fd %d wrote %q (%v)", 3+i, body, err)
		}
	}
}

func TestRunObservedBeforeRefusalPreventsStart(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	stream := testOutputFile(t, dir)
	refused := errors.New("dispatch refused")
	started := false
	hooks := LaunchHooks{
		Before:  func() error { return refused },
		Started: func(int) error { started = true; return nil },
	}
	argv := []string{"/bin/sh", "-c", `printf ran > "$1"`, "worker", marker}
	_, err := RunObserved(t.Context(), argv, dir, []string{}, stream, stream, time.Minute, hooks)
	if !errors.Is(err, refused) || started {
		t.Errorf("RunObserved error = %v, Started called = %v", err, started)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("refused child wrote a marker: %v", err)
	}
}

func TestRunObservedStartedRefusalKillsGroup(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	stream := testOutputFile(t, dir)
	ready, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer ready.Close()
	defer write.Close()
	if err := ready.SetReadDeadline(time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	refused := errors.New("process receipt refused")
	var signal [1]byte
	hooks := LaunchHooks{Files: []*os.File{write}, Started: func(int) error {
		defer write.Close()
		if _, err := io.ReadFull(ready, signal[:]); err != nil {
			return err
		}
		return refused
	}}
	// The descendant signals readiness and keeps fd 3 open until it exits.
	argv := []string{"/bin/sh", "-c", `(printf x >&3; /bin/sleep 30 && printf ran > "$1") & wait`, "worker", marker}
	result, err := RunObserved(t.Context(), argv, dir, []string{}, stream, stream, 2*time.Minute, hooks)
	if !errors.Is(err, refused) {
		t.Fatalf("RunObserved did not return the Started error: %v", err)
	}
	if result.Reason != "signal" || result.ExitCode != -1 {
		t.Errorf("process was not killed: %+v", result)
	}
	if _, err := ready.Read(signal[:]); !errors.Is(err, io.EOF) {
		t.Errorf("group still holds the readiness pipe: %v", err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("descendant wrote a marker after refusal: %v", err)
	}
}

func testOutputFile(t *testing.T, dir string) *os.File {
	t.Helper()
	f, err := os.CreateTemp(dir, "stream")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestAgentrunWallCapKillsDescendants(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	home := filepath.Join(dir, "home")
	void := filepath.Join(dir, "void")
	for _, path := range []string{bin, home, void} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	heartbeat := filepath.Join(dir, "heartbeat")
	agent := filepath.Join(bin, "codex")
	// The descendant holds inherited descriptors and writes repeatedly; killing
	// only the direct child leaves the heartbeat growing after Run returns.
	// It writes once before forking, so a slow start under load can't look like
	// a child that never ran; the 3 s cap leaves room for that start.
	script := "#!/bin/sh\n[ -n \"$WORLD_TEST_WARM\" ] && exit 0\nprintf x >> \"$HEARTBEAT\"\n(while :; do printf x >> \"$HEARTBEAT\"; /bin/sleep 0.05; done) &\nwait\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(dir, "out")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	errout, err := os.CreateTemp(dir, "err")
	if err != nil {
		t.Fatal(err)
	}
	defer errout.Close()
	env := []string{}
	for _, kv := range childenv.Scrubbed(os.Environ()) {
		if !strings.HasPrefix(kv, "WORLD_SESSION=") {
			env = append(env, kv)
		}
	}
	env = append(env, "HEARTBEAT="+heartbeat)
	warmAgent(t, agent, void, env)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	before := time.Now()
	r, err := Run(ctx, []string{agent}, void, env, out, errout, 3*time.Second)
	if err != nil || r.Reason != "timeout" || time.Since(before) > 6*time.Second {
		t.Fatalf("%+v %v", r, err)
	}
	first, err := os.ReadFile(heartbeat)
	if err != nil || len(first) == 0 {
		t.Fatal("child never ran", err)
	}
	time.Sleep(200 * time.Millisecond)
	second, _ := os.ReadFile(heartbeat)
	if string(first) != string(second) {
		t.Fatal("descendant survived wall cap")
	}
}

func TestAgentrunForwardsSIGTERM(t *testing.T) {
	root := t.TempDir()
	bin, void := filepath.Join(root, "bin"), filepath.Join(root, "void")
	for _, dir := range []string{bin, void} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	ready := filepath.Join(root, "ready")
	agent := filepath.Join(bin, "claude")
	script := "#!/bin/sh\n[ -n \"$WORLD_TEST_WARM\" ] && exit 0\ntrap 'printf received; exit 0' TERM\nprintf ready > \"$READY\"\nwhile :; do /bin/sleep 1; done\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(root, "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	errout, err := os.CreateTemp(root, "stderr")
	if err != nil {
		t.Fatal(err)
	}
	defer errout.Close()
	env := append(childenv.Scrubbed([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}), "READY="+ready)
	warmAgent(t, agent, void, env)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	type outcome struct {
		result Result
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		r, err := Run(ctx, []string{agent}, void, env, out, errout, 3*time.Second)
		done <- outcome{r, err}
	}()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fake agent did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Notify is installed before Start, so the ready file proves this signal
	// reaches Run's handler and can be forwarded safely to the child's group.
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	got := <-done
	if got.err != nil || got.result.Reason != "signal" || got.result.ExitCode != 0 {
		t.Fatalf("%+v %v", got.result, got.err)
	}
	_, _ = out.Seek(0, 0)
	data, err := os.ReadFile(out.Name())
	if err != nil || string(data) != "received" {
		t.Fatal("signal did not reach child", string(data), err)
	}
}

// warmAgent runs a freshly written fake agent once in its no-op mode. On macOS
// the first exec of a new executable waits for the system's first-execution
// check (1.7 s measured on an idle-ish host, more under load; repeat execs take
// none), which would otherwise eat these tests' 2-3 s caps.
func warmAgent(t *testing.T, agent, dir string, env []string) {
	t.Helper()
	sink, err := os.CreateTemp(t.TempDir(), "warm")
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if r, err := Run(ctx, []string{agent}, dir, append(env, "WORLD_TEST_WARM=1"), sink, sink, time.Minute); err != nil || r.ExitCode != 0 {
		t.Fatalf("warm-up run: %+v %v", r, err)
	}
}

func TestEnrichDetachedPath(t *testing.T) {
	home := "/Users/example"
	in := []string{
		"HOME=" + home,
		"PATH=/usr/bin:/bin:/usr/sbin:/sbin",
		"OTHER=1",
	}
	got := enrichDetachedPath(in)
	var gotPath string
	for _, kv := range got {
		if v, ok := strings.CutPrefix(kv, "PATH="); ok {
			gotPath = v
		}
	}
	wantParts := []string{
		"/usr/bin",
		"/bin",
		"/usr/sbin",
		"/sbin",
		"/opt/homebrew/bin",
		"/usr/local/bin",
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, "go", "bin"),
	}
	want := strings.Join(wantParts, string(os.PathListSeparator))
	if gotPath != want {
		t.Fatalf("PATH = %q, want %q", gotPath, want)
	}

	// Existing dirs keep precedence and are not duplicated.
	inDup := []string{
		"HOME=" + home,
		"PATH=/opt/homebrew/bin:/custom/bin:/usr/bin",
	}
	gotDup := enrichDetachedPath(inDup)
	var dupPath string
	for _, kv := range gotDup {
		if v, ok := strings.CutPrefix(kv, "PATH="); ok {
			dupPath = v
		}
	}
	if !strings.HasPrefix(dupPath, "/opt/homebrew/bin:/custom/bin:/usr/bin:") {
		t.Fatalf("existing PATH precedence lost: %q", dupPath)
	}
	if strings.Count(dupPath, "/opt/homebrew/bin") != 1 {
		t.Fatalf("duplicate /opt/homebrew/bin in %q", dupPath)
	}

	// Missing PATH gets populated with system + extra dirs.
	gotMissing := enrichDetachedPath([]string{"HOME=" + home})
	var missingPath string
	for _, kv := range gotMissing {
		if v, ok := strings.CutPrefix(kv, "PATH="); ok {
			missingPath = v
		}
	}
	if missingPath != want {
		t.Fatalf("missing PATH = %q, want %q", missingPath, want)
	}
}

func TestStartDetachedEnrichesPathAndScrubsRegistryVars(t *testing.T) {
	for _, name := range childenv.RegistryVariables {
		t.Setenv(name, "canary-secret")
	}
	t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin")
	t.Setenv("HOME", "/Users/detached-test")

	logFile := testOutputFile(t, t.TempDir())
	cmd, err := StartDetached("/bin/sh", []string{"-c", "printf '%s' \"$PATH\"; env"}, logFile)
	if err != nil {
		t.Fatalf("StartDetached: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("cmd.Wait: %v", err)
	}
	outBytes, err := os.ReadFile(logFile.Name())
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	out := string(outBytes)
	for _, want := range []string{"/opt/homebrew/bin", "/Users/detached-test/.local/bin", "/Users/detached-test/go/bin"} {
		if !strings.Contains(out, want) {
			t.Fatalf("detached env missing %q in output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "canary-secret") {
		t.Fatalf("detached env leaked registry credential:\n%s", out)
	}
}

func TestStartDetachedExtraEnv(t *testing.T) {
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "fake-parent")
	var extra []string
	extra = append(extra, "CLAUDE_CODE_OAUTH_TOKEN=fake-child")
	script := `test "$CLAUDE_CODE_OAUTH_TOKEN" = fake-child || exit 1
`
	for _, name := range childenv.RegistryVariables {
		t.Setenv(name, "fake-registry")
		extra = append(extra, name+"=fake-extra")
		script += "test \"${" + name + "+x}\" = '' || exit 1\n"
	}
	logFile := testOutputFile(t, t.TempDir())
	cmd, err := StartDetached("/bin/sh", []string{"-c", script + "printf success"}, logFile, extra...)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal("child did not see scrubbed extra environment")
	}
	raw, err := os.ReadFile(logFile.Name())
	if err != nil || string(raw) != "success" || os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "fake-parent" {
		t.Fatal("child or parent environment mismatch")
	}
}
