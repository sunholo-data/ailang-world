package broker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProtectedMatcherParity(t *testing.T) {
	bin := toolBinary(t)
	const policyRefusal = "matches fs_deny_write"

	check := func(t *testing.T, deny []string, scope, target, refusal string) {
		t.Helper()
		wantProtected := refusal != ""
		if got := matchProtected(deny, target); got != wantProtected {
			t.Errorf("matchProtected(%q, %q) = %v; want %v", deny, target, got, wantProtected)
		}

		root, sandbox := pinnedSandbox(t, scope, target)
		reply, err := policyWriteOnce(boundedTestContext(t), bin, t.TempDir(), root, sandbox, deny, target)
		if err != nil {
			t.Fatal(err)
		}
		if reply.Ok != !wantProtected || !strings.Contains(reply.Refused, refusal) {
			t.Fatalf("policy-tool write %q under %q: reply %+v; want ok=%v and refusal containing %q",
				target, deny, reply, !wantProtected, refusal)
		}
		file := filepath.Join(sandbox, target)
		if wantProtected {
			if _, err := os.Lstat(file); !os.IsNotExist(err) {
				t.Errorf("denied write to %q: stat error %v; want absent target", target, err)
			}
		} else if got := string(mustRead(t, file)); got != "X\n" {
			t.Errorf("successful write to %q: contents %q; want %q", target, got, "X\n")
		}
	}

	t.Run("matched-and-control", func(t *testing.T) {
		for _, row := range []struct{ name, pattern, target string }{
			{"nfc-pattern-nfd-path", "café.ext", "cafe\u0301.ext"},
			{"nfd-pattern-nfc-path", "cafe\u0301.ext", "café.ext"},
			{"ascii-case", "README.ext", "sub/readme.ext"},
			{"simplefold-long-s", "tests/**", "teſts/x.ext"},
			{"dir-depth-0", "dir/**", "dir"},
			{"dir-depth-1", "dir/**", "dir/x.ext"},
			{"basename-glob", "*.ext", "nested/x.ext"},
		} {
			t.Run(row.name, func(t *testing.T) {
				deny, err := ParseProtectedPatterns([]string{row.pattern})
				if err != nil {
					t.Fatal(err)
				}
				check(t, deny, "", row.target, policyRefusal)
			})
			t.Run(row.name+"-control", func(t *testing.T) {
				check(t, nil, "", row.target, "")
			})
		}

		// The restricted child protects .git before checking fs_deny_write.
		// Include its directory rule alongside the episode's rendered deny list.
		episodeDeny := append([]string{trustedHostGitDeny}, episodeDenyWrite...)
		t.Run("episode-git", func(t *testing.T) {
			check(t, episodeDeny, "", ".git/config", ".git/ is read-only")
		})
		t.Run("episode-git-control", func(t *testing.T) {
			check(t, episodeDeny, "", ".git-neighbor/config", "")
		})
	})

	t.Run("invalid-grammar", func(t *testing.T) {
		wantProtectedRefusal(t, []string{"dir/*.ext"}, 0, protTagSlash)
		wantProtectedRefusal(t, []string{".git/**"}, 0, protTagDenied)
	})

	t.Run("scoped-rebase", func(t *testing.T) {
		const scope = "packages/san"
		for _, row := range []struct{ name, pattern, target, refusal string }{
			{"ancestor", "packages/**", "sub/x.ext", policyRefusal},
			{"disjoint", "other/**", "other/x.ext", ""},
			{"in-scope", "packages/san/sub/**", "sub/x.ext", policyRefusal},
		} {
			t.Run(row.name, func(t *testing.T) {
				deny, err := ParseProtectedPatterns([]string{row.pattern})
				if err != nil {
					t.Fatal(err)
				}
				check(t, RebaseProtectedForSandbox(deny, scope), scope, row.target, row.refusal)
			})
		}
	})
}
