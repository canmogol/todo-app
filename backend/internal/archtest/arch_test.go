// Package archtest holds the architecture test: each kind of side effect is reached from one package only.
package archtest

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

// rule: uses of these imported names are allowed only in files under owner (relative to the module root).
type rule struct {
	importPath string
	names      map[string]bool // empty: any use of the package
	owner      string
	why        string
}

var rules = []rule{
	{"os/exec", nil, "internal/process", "processes start in one package, with argument lists"},
	{"os", set("Getenv", "LookupEnv", "Environ"), "internal/config", "the environment is read in one package"},
	{"net/http", set("Get", "Head", "Post", "PostForm", "NewRequest", "NewRequestWithContext", "Client",
		"DefaultClient", "Transport", "DefaultTransport"), "internal/outbound", "outbound HTTP has one owner"},
	{"net", set("Dial", "DialTimeout", "Dialer"), "internal/outbound", "outbound connections have one owner"},
}

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

func TestSideEffectsStayInTheirPackages(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("no go.mod at %s", root)
	}
	checked := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		checked++
		for _, problem := range check(t, path, filepath.ToSlash(rel)) {
			t.Error(problem)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no Go files checked")
	}
}

func check(t *testing.T, path, rel string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var problems []string
	for _, r := range rules {
		if strings.HasPrefix(rel, r.owner+"/") {
			continue
		}
		local := ""
		for _, imp := range file.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == r.importPath {
				local = r.importPath[strings.LastIndex(r.importPath, "/")+1:]
				if imp.Name != nil {
					local = imp.Name.Name
				}
			}
		}
		if local == "" {
			continue
		}
		if r.names == nil {
			problems = append(problems, rel+": imports "+r.importPath+"; "+r.why+" ("+r.owner+")")
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == local && r.names[sel.Sel.Name] {
				problems = append(problems, rel+": uses "+r.importPath+"."+sel.Sel.Name+"; "+r.why+" ("+r.owner+")")
			}
			return true
		})
	}
	return problems
}

func TestTheRulesCatchAViolation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.go")
	src := "package bad\n\nimport (\n\tx \"os/exec\"\n\t\"os\"\n)\n\nvar _ = x.Command\nvar _ = os.Getenv(\"HOME\")\n"
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := check(t, path, "internal/api/bad.go"); len(got) != 2 {
		t.Fatalf("want 2 problems, got %v", got)
	}
	if got := check(t, path, "internal/config/bad.go"); len(got) != 1 {
		t.Fatalf("want only the os/exec problem in internal/config, got %v", got)
	}
}
