package approval

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestNarrowSketchDrift replays every inline test row from
// design_docs/sketches/narrow.ail through the Go mirrors in narrow.go.
func TestNarrowSketchDrift(t *testing.T) {
	path := filepath.Join("..", "..", "design_docs", "sketches", "narrow.ail")
	rows := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/narrow"),
		"narrowExpiryAllowed", "narrowProfileMatches", "narrowScopeAttenuated",
		"narrowPackageDirsDisjoint", "narrowBudgetConserved",
		"narrowParentRemainingAfterDebit", "narrowReclaimUnused", "narrowParentAfterReclaim")

	count := sketchtest.Replay(t, rows, map[string]sketchtest.Mirror{
		"narrowExpiryAllowed": func(tb testing.TB, a []any) any {
			return NarrowExpiryAllowed(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1), sketchtest.Int(tb, a, 2))
		},
		"narrowProfileMatches": func(tb testing.TB, a []any) any {
			return NarrowProfileMatches(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1), sketchtest.Str(tb, a, 2), sketchtest.Str(tb, a, 3))
		},
		"narrowScopeAttenuated": func(tb testing.TB, a []any) any {
			return NarrowScopeAttenuated(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1), sketchtest.Str(tb, a, 2), sketchtest.Bool(tb, a, 3))
		},
		"narrowPackageDirsDisjoint": func(tb testing.TB, a []any) any {
			return NarrowPackageDirsDisjoint(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"narrowBudgetConserved": func(tb testing.TB, a []any) any {
			return NarrowBudgetConserved(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
		},
		"narrowParentRemainingAfterDebit": func(tb testing.TB, a []any) any {
			return NarrowParentRemainingAfterDebit(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
		},
		"narrowReclaimUnused": func(tb testing.TB, a []any) any {
			return NarrowReclaimUnused(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
		},
		"narrowParentAfterReclaim": func(tb testing.TB, a []any) any {
			return NarrowParentAfterReclaim(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1), sketchtest.Int(tb, a, 2))
		},
	}, 54)
	t.Logf("replayed %d inline rows across %d laws", count, len(rows))
}

func TestValidateNarrowRequest(t *testing.T) {
	const now = int64(1000)
	const parentExp = int64(2000)
	parentGrants := []NarrowParentGrant{
		{Effect: "Workspace.Write", Scope: "worktree", Budget: 100, Remaining: 80},
		{Effect: "Workspace.Delete", Scope: "worktree", Budget: 20, Remaining: 20},
		{Effect: "Workspace.Read", Scope: "worktree", Budget: 200, Remaining: 150},
		{Effect: "Ailang.Check", Scope: "worktree", Budget: 50, Remaining: 50},
	}

	t.Run("valid package attenuation", func(t *testing.T) {
		dir, carved, err := ValidateNarrowRequest(
			now, parentExp, 1800,
			"ple", "sha256:abc", "ple", "sha256:abc",
			parentGrants,
			[]NarrowGrantSpec{
				{Effect: "Workspace.Write", Scope: "package:work/packages/p1", Budget: 30},
				{Effect: "Workspace.Delete", Scope: "package:work/packages/p1", Budget: 5},
				{Effect: "Workspace.Read", Scope: "worktree", Budget: 40},
				{Effect: "Ailang.Check", Scope: "worktree", Budget: 10},
			},
			[]string{"work/packages/p2", "work/packages/p1-extra"},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dir != "work/packages/p1" {
			t.Fatalf("dir = %q, want work/packages/p1", dir)
		}
		if len(carved) != 4 {
			t.Fatalf("len(carved) = %d, want 4", len(carved))
		}
		if carved[0].ParentScope != "worktree" || carved[0].ChildScope != "package:work/packages/p1" || carved[0].Budget != 30 {
			t.Fatalf("carved[0] = %+v", carved[0])
		}
	})

	t.Run("expiry out of bounds refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, parentExp+1,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:p1", Budget: 10}},
			nil,
		)
		if !errors.Is(err, ErrNarrowExpiry) {
			t.Fatalf("err = %v, want ErrNarrowExpiry", err)
		}
	})

	t.Run("profile mismatch refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"ple", "sha256:abc", "ple", "sha256:other",
			parentGrants,
			[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:p1", Budget: 10}},
			nil,
		)
		if !errors.Is(err, ErrNarrowProfileMismatch) {
			t.Fatalf("err = %v, want ErrNarrowProfileMismatch", err)
		}
	})

	t.Run("empty grants refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(now, parentExp, 1500, "", "", "", "", parentGrants, nil, nil)
		if !errors.Is(err, ErrNarrowEmptyGrants) {
			t.Fatalf("err = %v, want ErrNarrowEmptyGrants", err)
		}
	})

	t.Run("worktree write amplification refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "worktree", Budget: 10}},
			nil,
		)
		if !errors.Is(err, ErrNarrowScopeRefused) {
			t.Fatalf("err = %v, want ErrNarrowScopeRefused", err)
		}
	})

	t.Run("effect not held by parent refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{{Effect: "Workspace.Exec", Scope: "worktree", Budget: 1}},
			nil,
		)
		if !errors.Is(err, ErrNarrowScopeRefused) {
			t.Fatalf("err = %v, want ErrNarrowScopeRefused", err)
		}
	})

	t.Run("invalid package dir refused", func(t *testing.T) {
		for _, bad := range []string{"package:../escape", "package:Upper", "package:a//b", "package:", "worktree-file"} {
			_, _, err := ValidateNarrowRequest(
				now, parentExp, 1500,
				"", "", "", "",
				parentGrants,
				[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: bad, Budget: 1}},
				nil,
			)
			if !errors.Is(err, ErrNarrowScopeRefused) {
				t.Errorf("scope %q: err = %v, want ErrNarrowScopeRefused", bad, err)
			}
		}
	})

	t.Run("multiple package dirs in one child refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{
				{Effect: "Workspace.Write", Scope: "package:p1", Budget: 5},
				{Effect: "Workspace.Delete", Scope: "package:p2", Budget: 5},
			},
			nil,
		)
		if !errors.Is(err, ErrNarrowMultiplePackages) {
			t.Fatalf("err = %v, want ErrNarrowMultiplePackages", err)
		}
	})

	t.Run("duplicate grant refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{
				{Effect: "Workspace.Write", Scope: "package:p1", Budget: 5},
				{Effect: "Workspace.Write", Scope: "package:p1", Budget: 5},
			},
			nil,
		)
		if !errors.Is(err, ErrNarrowDuplicateGrant) {
			t.Fatalf("err = %v, want ErrNarrowDuplicateGrant", err)
		}
	})

	t.Run("ancestor and descendant package overlap refused", func(t *testing.T) {
		for _, tc := range []struct {
			req     string
			sibling string
		}{
			{"package:a", "a"},
			{"package:a", "a/b"},
			{"package:a/b", "a"},
			{"package:work/packages/p1/sub", "work/packages/p1"},
		} {
			_, _, err := ValidateNarrowRequest(
				now, parentExp, 1500,
				"", "", "", "",
				parentGrants,
				[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: tc.req, Budget: 5}},
				[]string{tc.sibling},
			)
			if !errors.Is(err, ErrNarrowPackageOverlap) {
				t.Errorf("req=%q sibling=%q: err = %v, want ErrNarrowPackageOverlap", tc.req, tc.sibling, err)
			}
		}
	})

	t.Run("insufficient budget refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:p1", Budget: 81}},
			nil,
		)
		if !errors.Is(err, ErrNarrowInsufficientBudget) {
			t.Fatalf("err = %v, want ErrNarrowInsufficientBudget", err)
		}
	})

	t.Run("zero budget refused", func(t *testing.T) {
		_, _, err := ValidateNarrowRequest(
			now, parentExp, 1500,
			"", "", "", "",
			parentGrants,
			[]NarrowGrantSpec{{Effect: "Workspace.Write", Scope: "package:p1", Budget: 0}},
			nil,
		)
		if !errors.Is(err, ErrNarrowInsufficientBudget) {
			t.Fatalf("err = %v, want ErrNarrowInsufficientBudget", err)
		}
	})
}
