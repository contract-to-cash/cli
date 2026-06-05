package scaffold

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// resultCount returns the number of result values a function signature declares.
func resultCount(ft *ast.FuncType) int {
	if ft.Results == nil {
		return 0
	}
	n := 0
	for _, f := range ft.Results.List {
		if len(f.Names) == 0 {
			n++
		} else {
			n += len(f.Names)
		}
	}
	return n
}

// parsePluginFile generates a plugin implementing every known hook and parses
// the resulting <name>.go file (not the _test.go) into an AST.
func parsePluginFile(t *testing.T, name string, hooks []string) (*token.FileSet, *ast.File) {
	t.Helper()
	dir := t.TempDir()
	if err := AddPlugin(dir, name, hooks); err != nil {
		t.Fatalf("AddPlugin(%q) returned error: %v", name, err)
	}
	path := filepath.Join(dir, "internal", "plugin", name+".go")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.AllErrors)
	if err != nil {
		t.Fatalf("parsing generated %s: %v", path, err)
	}
	return fset, file
}

// TestPluginStub_ReturnArityMatchesSignature ensures every generated stub method
// returns exactly as many values as its signature declares. This guards against
// emitting `return money, nil` from an `error`-only hook such as BeforeCharge or
// OnRefund (which take a shared.Money argument but return only error).
func TestPluginStub_ReturnArityMatchesSignature(t *testing.T) {
	_, file := parsePluginFile(t, "allhooks", HookNames())

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil {
			continue
		}
		want := resultCount(fn.Type)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			ret, ok := n.(*ast.ReturnStmt)
			if !ok || len(ret.Results) == 0 {
				return true // naked return is valid for any signature
			}
			if got := len(ret.Results); got != want {
				t.Errorf("method %s: return has %d value(s) but signature declares %d result(s)",
					fn.Name.Name, got, want)
			}
			return true
		})
	}
}

// TestPluginStub_MoneyHooksReturnValidZero ensures money-returning hooks emit a
// compilable zero value. The previous template emitted shared.NewMoney(0, "JPY"),
// but NewMoney's first argument is *big.Rat, so an untyped 0 does not compile.
func TestPluginStub_MoneyHooksReturnValidZero(t *testing.T) {
	dir := t.TempDir()
	if err := AddPlugin(dir, "money", []string{"discount", "tax"}); err != nil {
		t.Fatalf("AddPlugin returned error: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "internal", "plugin", "money.go"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(src)

	if strings.Contains(got, "NewMoney(0") {
		t.Errorf("generated plugin uses shared.NewMoney(0, ...), which does not compile "+
			"(NewMoney wants *big.Rat); source:\n%s", got)
	}
	if !strings.Contains(got, "shared.Zero(") {
		t.Errorf("money-returning hooks should return shared.Zero(...); source:\n%s", got)
	}
}
