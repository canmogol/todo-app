package cli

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

// The module's boundaries. The commands get their effects only through what Run is given and through
// internal/client; internal/client is the one package that reaches the network (plan 004); only main.go exits the
// process. Moving such a call elsewhere is a design change, and this test makes it a visible one.
const (
	moduleRoot    = "../.."
	clientPackage = "internal/client"
)

// forbidden lists, per package folder, the imports it must not have. Every folder but the module root (main.go)
// gets the "*" list; the folders named here get theirs as well.
var forbidden = map[string]map[string]string{
	"*": {
		"os/exec": "start processes", "syscall": "call the system directly", "unsafe": "use unsafe memory",
		"log": "log to stderr behind Run's back",
	},
	clientPackage: {"os": "read the environment or files: it is given what it needs"},
}

// check returns the rule violations in one non-test Go file; dir is its folder relative to the module root.
func check(fset *token.FileSet, dir, name string, src any) ([]string, error) {
	file, err := parser.ParseFile(fset, filepath.Join(dir, name), src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var problems []string
	for _, imp := range file.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		where := fset.Position(imp.Pos()).String()
		if (path == "net" || strings.HasPrefix(path, "net/")) && dir != clientPackage {
			problems = append(problems, where+" imports "+path+": only "+clientPackage+" reaches the network")
		}
		if dir == "." {
			continue
		}
		for _, list := range []map[string]string{forbidden["*"], forbidden[dir]} {
			if why, bad := list[path]; bad {
				problems = append(problems, where+" imports "+path+": "+dir+" doesn't "+why)
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "os" && sel.Sel.Name == "Exit" &&
				!(dir == "." && name == "main.go") {
				problems = append(problems, fset.Position(sel.Pos()).String()+
					" calls os.Exit: only main.go exits; return an exit code from Run instead")
			}
		}
		return true
	})
	return problems, nil
}

func TestTheModuleKeepsToItsBoundaries(t *testing.T) {
	fset := token.NewFileSet()
	files := 0
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || d.Name() == "dist" || strings.HasPrefix(d.Name(), ".")) &&
			path != moduleRoot {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(moduleRoot, filepath.Dir(path))
		if err != nil {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		problems, err := check(fset, filepath.ToSlash(rel), d.Name(), src)
		if err != nil {
			return err
		}
		for _, p := range problems {
			t.Error(p)
		}
		files++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 3 {
		t.Fatalf("checked %d files; the walk missed the module", files)
	}
}

// TestTheRulesCatchViolations: each rule fires on a file that breaks it, and stays quiet where the rule allows it.
func TestTheRulesCatchViolations(t *testing.T) {
	for _, c := range []struct {
		dir, name, src string
		want           string // "" means no problem
	}{
		{"internal/cli", "x.go", `package cli; import "net/http"; var _ = http.Get`, "only internal/client reaches the network"},
		{"internal/cli", "x.go", `package cli; import "net/url"; var _ url.URL`, "only internal/client reaches the network"},
		{"internal/cli", "x.go", `package cli; import "net"; var _ net.IP`, "only internal/client reaches the network"},
		{".", "main.go", `package main; import "net/http"; var _ = http.Get`, "only internal/client reaches the network"},
		{"internal/other", "x.go", `package other; import "net/netip"; var _ netip.Addr`, "only internal/client"},
		{"internal/cli", "x.go", `package cli; import "os/exec"; var _ = exec.Command`, "doesn't start processes"},
		{"internal/cli", "x.go", `package cli; import "log"; var _ = log.Print`, "doesn't log"},
		{"internal/client", "x.go", `package client; import "unsafe"; var _ unsafe.Pointer`, "doesn't use unsafe"},
		{"internal/client", "x.go", `package client; import "os"; var _ = os.Getenv`, "doesn't read the environment"},
		{"internal/client", "x.go", `package client; import "syscall"; var _ = syscall.Getpid`, "doesn't call the system"},
		{"internal/cli", "x.go", `package cli; import "os"; func f() { os.Exit(1) }`, "calls os.Exit"},
		{".", "other.go", `package main; import "os"; func f() { os.Exit(1) }`, "calls os.Exit"},
		{"internal/client", "x.go", `package client; import ("net/http"; "net/url"); var _ = http.Get; var _ url.URL`, ""},
		{".", "main.go", `package main; import "os"; func main() { os.Exit(0) }`, ""},
		{"internal/cli", "x.go", `package cli; import "os"; var _ = os.Stdout`, ""},
	} {
		problems, err := check(token.NewFileSet(), c.dir, c.name, c.src)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(problems, "; ")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s/%s %q: got %q, want %q", c.dir, c.name, c.src, got, c.want)
		}
	}
}
