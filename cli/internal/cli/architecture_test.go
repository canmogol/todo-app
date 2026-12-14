package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The commands get their effects only through what Run is given: no process exits, no child processes, no network,
// no unsafe code. Moving such a call here is a design change, and this test makes it a visible one.
var forbidden = map[string]string{
	"os/exec": "start processes", "net": "open connections", "net/http": "open connections",
	"syscall": "call the system directly", "unsafe": "use unsafe memory", "log": "log to stderr behind Run's back",
}

func TestThePackageKeepsToItsBoundaries(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, e.Name(), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range file.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if why, bad := forbidden[path]; bad {
				t.Errorf("%s imports %s: the commands don't %s", fset.Position(imp.Pos()), path, why)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "os" && sel.Sel.Name == "Exit" {
					t.Errorf("%s calls os.Exit: return an exit code from Run instead", fset.Position(sel.Pos()))
				}
			}
			return true
		})
	}
}
