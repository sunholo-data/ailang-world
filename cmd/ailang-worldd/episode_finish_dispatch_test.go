package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFinishProductionGHIdentity(t *testing.T) {
	dir := t.TempDir()
	gitHub := filepath.Join(dir, "pinned-gh")
	script := `#!/bin/sh
[ "$HOME" = "${0%/*}" ] && [ "$PATH" = /usr/bin:/bin ] || exit 90
[ "$GH_PROMPT_DISABLED:$GIT_TERMINAL_PROMPT" = 1:0 ] || exit 91
[ -z "${GH_TOKEN+x}${GH_CONFIG_DIR+x}" ] || exit 92
printf '%s\n' "$@" > "${0}.args"
/bin/cat "${0}.reply"
`
	if err := os.WriteFile(gitHub, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_TOKEN", "fixture-only")
	t.Setenv("GH_CONFIG_DIR", filepath.Join(dir, "ambient-config"))
	p := (operatorFinishAuth{GH: gitHub, Home: dir, Path: "/usr/bin:/bin"}).dispatch()
	const repo, branch, base = "fixture/repo", "world/ep1", "dev"
	const sha = "0123456789012345678901234567890123456789"
	body := strings.Repeat("body\n", 300)
	intent := finishPRIntent{Base: base, SHA: sha, TitleSHA: finishSHA([]byte("title")), BodySHA: finishSHA([]byte(body)), Draft: true}
	// CLI JSON exported by the shared ViewPR query. The terminal's four
	// fields retain their shape inside each element.
	candidate := map[string]any{"url": "https://github.com/fixture/repo/pull/7", "number": 7,
		"isDraft": true, "state": "OPEN", "id": "PR_fixture", "headRepository": map[string]string{"name": "repo"},
		"headRepositoryOwner": map[string]string{"login": "fixture"}, "headRefName": branch, "headRefOid": sha,
		"baseRefName": base, "title": "title", "body": body, "labels": []map[string]string{{"name": "ailang-world"}}}
	for _, tc := range []struct {
		name, field string
		value       any
		want        bool
	}{
		{"open", "state", "OPEN", true},
		{"closed", "state", "CLOSED", true},
		{"ready", "isDraft", false, true},
		{"missing-ready", "isDraft", nil, false},
		{"merged", "state", "MERGED", true},
		{"wrong-state", "state", "UNKNOWN", false},
		{"no-id", "id", "", false},
		{"canonical-case", "url", "https://github.com/Fixture/Repo/pull/7", true},
		{"foreign-url", "url", "https://github.com/other/repo/pull/7", false},
		{"foreign-host", "url", "https://other.example/fixture/repo/pull/7", false},
		{"wrong-case-host", "url", "https://GitHub.com/fixture/repo/pull/7", false},
		{"http-url", "url", "http://github.com/fixture/repo/pull/7", false},
		{"suffix-url", "url", "https://github.com/fixture/repo/extra/pull/7", false},
		{"pulls-plural", "url", "https://github.com/fixture/repo/pulls/7", false},
		{"wrong-path-case", "url", "https://github.com/fixture/repo/Pull/7", false},
		{"leading-zero", "url", "https://github.com/fixture/repo/pull/07", false},
		{"overflow-url", "url", "https://github.com/fixture/repo/pull/99999999999999999999999999", false},
		{"wrong-number", "number", 8, false},
		{"missing-url", "url", "", false},
		{"invalid-number", "number", 0, false},
		{"foreign-repo", "headRepository", map[string]string{"name": "fork"}, false},
		{"foreign-owner", "headRepositoryOwner", map[string]string{"login": "fork"}, false},
		{"wrong-ref", "headRefName", "world/ep2", false},
		{"wrong-oid", "headRefOid", strings.Repeat("f", 40), false},
		{"wrong-base", "baseRefName", "main", false},
		{"wrong-title", "title", "edited", false},
		{"wrong-body", "body", "body", false},
		{"wrong-draft", "isDraft", false, false},
		{"wrong-label", "labels", []map[string]string{{"name": "other"}}, false},
		{"duplicate", "", nil, false},
		{"empty", "", nil, false},
		{"malformed", "", nil, false},
		{"null", "", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := candidate
			if tc.field != "" {
				result = make(map[string]any, len(candidate))
				for k, v := range candidate {
					result[k] = v
				}
				result[tc.field] = tc.value
			}
			matches := []map[string]any{result}
			switch tc.name {
			case "duplicate":
				matches = append(matches, result)
			case "empty":
				matches = matches[:0]
			case "null":
				matches = nil
			}
			reply, err := json.Marshal(matches)
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "malformed" {
				reply = []byte("{")
			}
			if err := os.WriteFile(gitHub+".reply", reply, 0o600); err != nil {
				t.Fatal(err)
			}
			approved := intent
			approved.Draft = tc.name != "ready" && tc.name != "missing-ready"
			got, found, err := p.ViewPR(boundedTestContext(t), dir, repo, branch, &approved)
			if found != tc.want || (err != nil) != (!tc.want && tc.name != "empty") {
				t.Fatalf("PR identity %s: found=%v err=%v", tc.name, found, err)
			}
			if found && (got.ID != "PR_fixture" || got.URL != result["url"] || got.State != result["state"] || got.Number != 7 || got.Draft != result["isDraft"]) {
				t.Fatalf("PR identity %s: unexpected verified result %+v", tc.name, got)
			}
			log, err := os.ReadFile(gitHub + ".args")
			const want = "pr\nlist\n-R\nfixture/repo\n--head\nworld/ep1\n--state\nall\n--limit\n2\n--json\n" +
				"url,number,isDraft,state,id,headRepository,headRepositoryOwner,headRefName,headRefOid,baseRefName,title,body,labels\n"
			if err != nil || string(log) != want {
				t.Fatalf("PR query argv: %q %v", log, err)
			}
		})
	}
	for _, tc := range []struct {
		name, url string
		want      int
	}{
		{"canonical-case", "https://github.com/Fixture/Repo/pull/7", 7},
		{"foreign-repo", "https://github.com/other/repo/pull/7", 0},
		{"foreign-host", "https://other.example/fixture/repo/pull/7", 0},
		{"http", "http://github.com/fixture/repo/pull/7", 0},
		{"suffix-only", "https://github.com/fixture/repo/extra/pull/7", 0},
		{"wrong-path-case", "https://github.com/fixture/repo/Pull/7", 0},
		{"pulls-plural", "https://github.com/fixture/repo/pulls/7", 0},
		{"overflow", "https://github.com/fixture/repo/pull/99999999999999999999999999", 0},
	} {
		t.Run("create/"+tc.name, func(t *testing.T) {
			if err := os.WriteFile(gitHub+".reply", []byte(tc.url+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			pr, err := p.CreatePR(boundedTestContext(t), dir, repo, base, branch, "title", "body-file", false)
			log, readErr := os.ReadFile(gitHub + ".args")
			const argv = "pr\ncreate\n-R\nfixture/repo\n--base\ndev\n--head\nworld/ep1\n--title\ntitle\n--body-file\nbody-file\n--label\nailang-world\n"
			if pr.Number != tc.want || tc.want > 0 && (err != nil || pr.URL != tc.url || pr.Draft) ||
				tc.want == 0 && (err == nil || err.Error() != "invalid PR create result" || pr.URL != "") ||
				readErr != nil || string(log) != argv {
				t.Fatalf("create URL %s: %+v %v, argv %q %v", tc.name, pr, err, log, readErr)
			}
		})
	}

}
