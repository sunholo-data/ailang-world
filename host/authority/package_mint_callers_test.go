package authority

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPackageMintCallerCensus(t *testing.T) {
	const mint, staged = "MintStagedPackageWorker", "runStagedPackageSessionNew"
	const mintFile, stagedFile = "host/authority/package_mint.go", "cmd/ailang-worldd/session_new_package.go"
	const authorityImport = "github.com/sunholo-data/ailang-world/host/authority"
	fset := token.NewFileSet()
	var mintDecls, stagedDecls, allowedRefs int
	err := fs.WalkDir(os.DirFS("../.."), ".", func(rel string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if rel == "." || rel == "cmd" || rel == "host" || rel == "scripts" || rel == "tools" {
				return nil
			}
			if !strings.Contains(rel, "/") || entry.Name() == "testdata" || entry.Name() == "fixtures" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.Contains(rel, "/") || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, filepath.Join("../..", rel), nil, 0)
		if err != nil {
			return err
		}
		aliases := map[string]bool{}
		for _, imp := range f.Imports {
			if imported, _ := strconv.Unquote(imp.Path.Value); imported == authorityImport {
				alias := "authority"
				if imp.Name != nil {
					alias = imp.Name.Name
				}
				if alias == "." {
					t.Errorf("%s: dot import of authority", fset.Position(imp.Pos()))
				}
				aliases[alias] = true
			}
		}
		dir := filepath.Dir(rel)
		for _, decl := range f.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			owner := "<package>"
			if fn != nil {
				owner = fn.Name.Name
				switch {
				case fn.Recv == nil && rel == mintFile && owner == mint:
					mintDecls++
				case fn.Recv == nil && rel == stagedFile && owner == staged:
					stagedDecls++
				}
			}
			ast.PreorderStack(decl, nil, func(node ast.Node, stack []ast.Node) bool {
				id, ok := node.(*ast.Ident)
				if !ok || (id.Name != mint && id.Name != staged) || (fn != nil && id == fn.Name) {
					return true
				}
				sel, _ := stack[len(stack)-1].(*ast.SelectorExpr)
				switch {
				case sel != nil && sel.Sel == id:
					alias, ok := sel.X.(*ast.Ident)
					if id.Name != mint || !ok || alias.Obj != nil || !aliases[alias.Name] {
						return true
					}
				case id.Obj != nil && id.Obj != f.Scope.Lookup(id.Name),
					id.Name == mint && dir != "host/authority", id.Name == staged && dir != "cmd/ailang-worldd":
					return true
				}
				if id.Name == mint && rel == stagedFile && owner == staged && fn.Recv == nil {
					allowedRefs++
				} else {
					t.Errorf("%s in %s: unexpected production reference to %s", fset.Position(id.Pos()), owner, id.Name)
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if mintDecls != 1 || stagedDecls != 1 || allowedRefs != 1 {
		t.Fatalf("mint declarations=%d, staged declarations=%d, allowed references=%d, want 1 each", mintDecls, stagedDecls, allowedRefs)
	}
}
