package lawratchet

import (
	"strings"
	"testing"
)

const (
	root      = "../.."
	inventory = "design_docs/semantic-laws.json"
)

func load(t *testing.T) Inventory {
	t.Helper()
	inv, err := LoadInventory(root, inventory)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Ratchet.Scope) == 0 {
		t.Fatal("inventory has no ratchet.scope: the ratchet would scan nothing")
	}
	return inv
}

func check(t *testing.T, inv Inventory, extra map[string][]byte) []string {
	t.Helper()
	p, err := Check(root, inv, extra)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func hasProblem(problems []string, fragment string) bool {
	for _, p := range problems {
		if strings.Contains(p, fragment) {
			return true
		}
	}
	return false
}

// TestLawRatchetHoldsAtHEAD is the ratchet (row 275, D-WORLD-127): every exported pure function
// in a policy file is named by a bound drift test or carries a written exemption, and no
// exemption is stale.
func TestLawRatchetHoldsAtHEAD(t *testing.T) {
	inv := load(t)
	problems := check(t, inv, nil)
	for _, p := range problems {
		t.Error(p)
	}
	files, err := ScopeFiles(root, inv.Ratchet.Scope)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ratchet: %d policy files, %d exemptions, %d problems", len(files), len(inv.Ratchet.Exempt), len(problems))
}

// The arms: each proves one rule of the ratchet is load-bearing.

// R1: a new exported pure function in host/approval with no drift test and no exemption reds.
func TestLawRatchetRefusesNewUnlistedPureFunction(t *testing.T) {
	src := []byte("package approval\n\n// RatchetArmLaw is a new decision nobody bound.\nfunc RatchetArmLaw(n int64, limit int64) bool { return n <= limit }\n")
	problems := check(t, load(t), map[string][]byte{"host/approval/zz_ratchet_arm.go": src})
	if !hasProblem(problems, "host/approval/zz_ratchet_arm.go:RatchetArmLaw is an exported pure function") {
		t.Fatalf("a new unlisted pure function was not refused; problems: %v", problems)
	}
}

// R2: removing an exemption reds its function (AllowanceDigest is a real, exempt crypto function).
func TestLawRatchetRefusesRemovedExemption(t *testing.T) {
	inv := load(t)
	kept := inv.Ratchet.Exempt[:0:0]
	for _, e := range inv.Ratchet.Exempt {
		if e.Func != "AllowanceDigest" {
			kept = append(kept, e)
		}
	}
	if len(kept) != len(inv.Ratchet.Exempt)-1 {
		t.Fatal("the arm's exemption host/approval/allowance.go:AllowanceDigest is not in the inventory")
	}
	inv.Ratchet.Exempt = kept
	if p := check(t, inv, nil); !hasProblem(p, "host/approval/allowance.go:AllowanceDigest is an exported pure function") {
		t.Fatalf("an unexempted AllowanceDigest was not refused; problems: %v", p)
	}
}

// R3: a stale exemption (naming nothing in scope) and one without a reason both red.
func TestLawRatchetRefusesStaleOrUnreasonedExemption(t *testing.T) {
	inv := load(t)
	inv.Ratchet.Exempt = append(inv.Ratchet.Exempt, Exemption{Go: "host/approval/admit.go", Func: "NoSuchFunc", Why: "x"})
	inv.Ratchet.Exempt[0].Why = " "
	p := check(t, inv, nil)
	if !hasProblem(p, "exemption host/approval/admit.go:NoSuchFunc names no exported pure function in scope") {
		t.Errorf("a stale exemption was not refused; problems: %v", p)
	}
	if !hasProblem(p, "has no why") {
		t.Errorf("an exemption without a reason was not refused; problems: %v", p)
	}
}

// R4: the purity filter is non-vacuous both ways. Effectful functions, pointer-receiver methods,
// unexported and value-less functions are not candidates; a pure value-receiver method is.
func TestLawRatchetPurityFilter(t *testing.T) {
	src := []byte(`package approval

import (
	"context"
	"os"
	"time"
)

type Thing struct{ n int }

func PureFn(a, b int) int            { return a + b }
func (t Thing) PureMethod() bool     { return t.n > 0 }
func (t *Thing) PointerMethod() bool { return t.n > 0 }
func Clock() int64                   { return time.Now().Unix() }
func ReadsFile() string              { b, _ := os.ReadFile("x"); return string(b) }
func TakesCtx(ctx context.Context) int { return 1 }
func unexported(a int) int           { return a }
func NoResult(a int)                 {}
`)
	cands, err := Candidates("host/approval/zz.go", src)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cands {
		got = append(got, c.Key())
	}
	want := "host/approval/zz.go:PureFn,host/approval/zz.go:Thing.PureMethod"
	if strings.Join(got, ",") != want {
		t.Fatalf("candidates = %v, want %s", got, want)
	}
}

// R5: coverage by a drift test is real: approval.Admit is a candidate, and it is not reported
// because TestApprovalLawSketchRows names it.
func TestLawRatchetCountsDriftTestCoverage(t *testing.T) {
	inv := load(t)
	files, err := ScopeFiles(root, inv.Ratchet.Scope)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range files {
		if f == "host/approval/admit.go" {
			found = true
		}
	}
	if !found {
		t.Fatal("host/approval/admit.go is not in the ratchet scope")
	}
	for _, e := range inv.Ratchet.Exempt {
		if e.Go == "host/approval/admit.go" && e.Func == "Admit" {
			t.Fatal("Admit must be covered by its drift test, not exempted")
		}
	}
	src := []byte("package approval\n\nfunc Admit(in AdmitInput) Verdict { return Admitted }\n")
	cands, err := Candidates("host/approval/admit.go", src)
	if err != nil || len(cands) != 1 {
		t.Fatalf("Admit is not a candidate: %v %v", cands, err)
	}
	if p := check(t, inv, nil); hasProblem(p, "host/approval/admit.go:Admit ") {
		t.Fatalf("Admit is reported though its drift test names it: %v", p)
	}
}
