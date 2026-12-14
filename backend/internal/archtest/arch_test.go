// Package archtest holds the architecture test: each kind of side effect is reached from one package only, the
// handlers reach the to-dos only through store.Store, and the store knows nothing of HTTP.
package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
	{"backend/internal/store", set("Memory", "NewMemory", "NewSaved"), "cmd/server",
		"the handlers reach the to-dos only through the store.Store interface; main picks the implementation"},
	{"backend/internal/filestore", nil, "cmd/server", "main opens the data file; the handlers see only store.Store"},
}

// ban: files under in must not import any of these packages.
type ban struct {
	in      string
	imports []string
	why     string
}

var bans = []ban{
	{"internal/store", []string{"net", "net/http", "encoding/json", "os", "backend/internal/api",
		"backend/internal/filestore"}, "the store knows nothing of HTTP, JSON or files, so another store can replace it"},
	{"internal/filestore", []string{"net", "net/http", "backend/internal/api"},
		"the data file knows nothing of HTTP"},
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
	for _, b := range bans {
		if !strings.HasPrefix(rel, b.in+"/") {
			continue
		}
		for _, imp := range file.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); slices.Contains(b.imports, p) {
				problems = append(problems, rel+": imports "+p+"; "+b.why)
			}
		}
	}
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

func TestTheStoreRulesCatchAViolation(t *testing.T) {
	dir := t.TempDir()
	handler := filepath.Join(dir, "handler.go")
	src := "package api\n\nimport \"backend/internal/store\"\n\nvar _ = store.NewMemory\nvar _ store.Store\n"
	if err := os.WriteFile(handler, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := check(t, handler, "internal/api/handler.go"); len(got) != 1 {
		t.Fatalf("want 1 problem (NewMemory outside cmd/server), got %v", got)
	}
	if got := check(t, handler, "cmd/server/main.go"); len(got) != 0 {
		t.Fatalf("cmd/server may pick the store: %v", got)
	}
	opener := filepath.Join(dir, "open.go")
	src = "package api\n\nimport \"backend/internal/filestore\"\n\nvar _ = filestore.Open\n"
	if err := os.WriteFile(opener, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := check(t, opener, "internal/api/open.go"); len(got) != 1 {
		t.Fatalf("want 1 problem (filestore outside cmd/server), got %v", got)
	}
	inFilestore := filepath.Join(dir, "file.go")
	if err := os.WriteFile(inFilestore, []byte("package filestore\n\nimport _ \"net/http\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := check(t, inFilestore, "internal/filestore/file.go"); len(got) != 1 {
		t.Fatalf("want the net/http problem in internal/filestore, got %v", got)
	}
	inStore := filepath.Join(dir, "store.go")
	if err := os.WriteFile(inStore, []byte("package store\n\nimport _ \"net/http\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := check(t, inStore, "internal/store/store.go"); len(got) != 1 {
		t.Fatalf("want the net/http problem in internal/store, got %v", got)
	}
}
