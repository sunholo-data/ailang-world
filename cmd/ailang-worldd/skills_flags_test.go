package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillServeFlag(t *testing.T) {
	// Even a user catalogue at the previously proposed location is ignored.
	home := t.TempDir()
	t.Setenv("HOME", home)
	corpus := filepath.Join(home, ".agents", "skills")
	if err := os.MkdirAll(corpus, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := captureServeConfig(t)
	var out, diag bytes.Buffer
	runServe := func(extra ...string) {
		t.Helper()
		args := append([]string{"serve", "--db", filepath.Join(home, "world.db")}, extra...)
		if code := run(args, &out, &diag); code != 0 {
			t.Fatalf("serve: %d %q", code, &diag)
		}
	}
	runServe()
	if cfg.SkillsDir != "" {
		t.Fatalf("serve silently opted in to %q", cfg.SkillsDir)
	}
	runServe("--skills-dir", corpus)
	if cfg.SkillsDir != corpus {
		t.Fatalf("serve config skills-dir = %q", cfg.SkillsDir)
	}
	out.Reset()
	diag.Reset()
	if code := run([]string{"serve", "--help"}, &out, &diag); code != 0 || !strings.Contains(out.String(), "Opt-in operator knowledge skills") {
		t.Fatalf("serve help: %d %q %q", code, out.String(), diag.String())
	}
}

func TestSkillDoctorChecksConfiguredCorpus(t *testing.T) {
	var out bytes.Buffer
	report := &doctorReport{w: &out}
	workspace, corpus := t.TempDir(), t.TempDir()
	doctorSkills(report, "", workspace)
	doctorSkills(report, corpus, workspace)
	doctorSkills(report, workspace, workspace)
	if report.fails != 1 || !strings.Contains(out.String(), "skills corpus is disabled") ||
		!strings.Contains(out.String(), filepath.Base(corpus)) || !strings.Contains(out.String(), "skills corpus is inside") {
		t.Fatalf("skills doctor: %d failures\n%s", report.fails, &out)
	}
	t.Setenv("HOME", t.TempDir())
	var actual, stderr bytes.Buffer
	runDoctor("http://[", []string{"--db", filepath.Join(t.TempDir(), "world.db"),
		"--workspace-root", workspace, "--skills-dir", corpus}, &actual, &stderr)
	if !strings.Contains(actual.String(), filepath.Base(corpus)) {
		t.Fatalf("doctor skills flag was not checked: %s %s", &actual, &stderr)
	}
	actual.Reset()
	stderr.Reset()
	if code := runDoctor("http://[", []string{"--help"}, &actual, &stderr); code != 0 ||
		!strings.Contains(actual.String(), "[--skills-dir <dir>]") {
		t.Fatalf("doctor help lacks skills-dir: %s %s", &actual, &stderr)
	}

}

func TestSkillServiceCarriesCorpus(t *testing.T) {
	f := newServiceFixture(t)
	corpus := t.TempDir()
	if code, diag := f.run(append(f.args, "--skills-dir", corpus)...); code != 0 {
		t.Fatalf("skills service install: %d %s", code, diag)
	}
	raw, err := os.ReadFile(f.env.paths.Plist)
	if err != nil || !strings.Contains(string(raw), "<string>--skills-dir</string>\n<string>"+corpus+"</string>") {
		t.Fatalf("service plist lacks skills-dir: %s (%v)", raw, err)
	}
	g := newServiceFixture(t)
	if code, diag := g.run(append(g.args, "--skills-dir", "relative")...); code != 1 || !strings.Contains(diag, "relative --skills-dir") {
		t.Fatalf("skills service relative path: %d %s", code, diag)
	}
}
