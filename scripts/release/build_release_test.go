package release

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGo stands in for the toolchain: it writes "<GOOS>/<GOARCH> <package>" to -o.
const fakeGo = `#!/bin/sh
[ -z "${AILANG_REGISTRY_API_KEY:-}" ] || exit 9
while [ $# -gt 1 ]; do [ "$1" = -o ] && out="$2"; shift; done
echo "$GOOS/$GOARCH $1" > "$out"
`

func write(t *testing.T, path, data string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

// The script, run on a scratch repository with a fake toolchain, writes both
// archives, matching checksums and a complete formula, and refuses a dirty or
// untagged tree and an output directory inside the checkout.
func TestBuildRelease(t *testing.T) {
	repo, tools := t.TempDir(), t.TempDir()
	for _, name := range []string{"build_release.sh", "ailang-world.rb.tmpl"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(repo, "scripts", "release", name), string(b), 0o755)
	}
	write(t, filepath.Join(repo, "LICENSE"), "license\n", 0o644)
	write(t, filepath.Join(repo, "packages", "se-tools", "transitions.json"), "[]\n", 0o644)
	write(t, filepath.Join(repo, "apps", "docparse", "docparse.connector.json"), "{\"name\":\"docparse\"}\n", 0o644)
	write(t, filepath.Join(tools, "go"), fakeGo, 0o755)
	run := func(name string, args ...string) (string, error) {
		cmd := exec.Command(name, args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"), "AILANG_REGISTRY_API_KEY=x", "LC_ALL=C",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	must := func(name string, args ...string) string {
		t.Helper()
		out, err := run(name, args...)
		if err != nil {
			t.Fatalf("%s %q: %v\n%s", name, args, err, out)
		}
		return out
	}
	build := func(args ...string) (string, error) {
		return run("bash", append([]string{"scripts/release/build_release.sh"}, args...)...)
	}
	must("git", "init", "-q")
	must("git", "add", ".")
	must("git", "commit", "-q", "-m", "x")

	const version = "v9.8.7-rc.1"
	refused := func(want string, args ...string) {
		t.Helper()
		if out, err := build(args...); err == nil || !strings.Contains(out, want) {
			t.Errorf("%q: err %v, want a refusal with %q\n%s", args, err, want, out)
		}
	}
	refused("usage:")
	refused("usage:", "--version", "9.8.7")
	refused("not tagged", "--version", version)
	must("git", "tag", version)
	refused("outside the checkout", "--version", version, "--out", filepath.Join(repo, "dist"))
	if err := os.RemoveAll(filepath.Join(repo, "dist")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(repo, "stray"), "x", 0o644)
	refused("dirty", "--version", version)
	if err := os.Remove(filepath.Join(repo, "stray")); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "out")
	if text, err := build("--version", version, "--out", out); err != nil {
		t.Fatalf("build: %v\n%s", err, text)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	sums, formula := read("SHA256SUMS"), read("ailang-world.rb")
	for _, platform := range []string{"darwin/arm64", "linux/amd64"} {
		dir := "ailang-world-9.8.7-rc.1-" + strings.ReplaceAll(platform, "/", "-")
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(read(dir+".tar.gz"))))
		if !strings.Contains(sums, digest+"  "+dir+".tar.gz\n") {
			t.Errorf("SHA256SUMS lacks %s %s:\n%s", digest, dir, sums)
		}
		if !strings.Contains(formula, `sha256 "`+digest+`"`) || !strings.Contains(formula, "/"+version+"/"+dir+".tar.gz") {
			t.Errorf("the formula lacks %s or its digest:\n%s", dir, formula)
		}
		for _, program := range []string{"ailang-worldd", "world-publish"} {
			got := must("tar", "-xzOf", filepath.Join(out, dir+".tar.gz"), dir+"/bin/"+program)
			if got != platform+" ./cmd/"+program+"\n" {
				t.Errorf("%s in %s is %q", program, dir, got)
			}
		}
		if got := must("tar", "-xzOf", filepath.Join(out, dir+".tar.gz"), dir+"/packages/se-tools/transitions.json"); got != "[]\n" {
			t.Errorf("manifest in %s is %q", dir, got)
		}
		if got := must("tar", "-xzOf", filepath.Join(out, dir+".tar.gz"), dir+"/apps/docparse/docparse.connector.json"); got != "{\"name\":\"docparse\"}\n" {
			t.Errorf("docparse connector in %s is %q", dir, got)
		}
	}
	refused("not empty", "--version", version, "--out", out)
}
