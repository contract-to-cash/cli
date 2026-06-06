package scaffold

import (
	"go/ast"
	"go/format"
	"os"
	"path/filepath"
	"testing"
)

// TestPluginStub_NoReceiverParamCollision ensures no generated method has a
// parameter whose name equals the method receiver. The OnPaymentProcessed hook
// names its parameter "p", which collided with the template's "p" receiver and
// produced "p redeclared in this block".
func TestPluginStub_NoReceiverParamCollision(t *testing.T) {
	_, file := parsePluginFile(t, "allhooks", HookNames())
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || fn.Type.Params == nil {
			continue
		}
		var recv string
		if len(fn.Recv.List[0].Names) > 0 {
			recv = fn.Recv.List[0].Names[0].Name
		}
		if recv == "" || recv == "_" {
			continue
		}
		for _, p := range fn.Type.Params.List {
			for _, n := range p.Names {
				if n.Name == recv {
					t.Errorf("method %s: parameter %q shadows receiver %q (redeclared in block)",
						fn.Name.Name, n.Name, recv)
				}
			}
		}
	}
}

// TestAddPlugin_DeduplicatesHooks ensures repeating a hook in --hooks does not
// emit the same method (or interface assertion) twice, which would fail to
// compile with "method already declared".
func TestAddPlugin_DeduplicatesHooks(t *testing.T) {
	_, file := parsePluginFile(t, "dupe", []string{"tax", "tax", "discount", "tax"})

	methods := map[string]int{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil {
			continue
		}
		methods[fn.Name.Name]++
	}
	for name, n := range methods {
		if n > 1 {
			t.Errorf("method %s generated %d times (duplicate hooks not de-duplicated)", name, n)
		}
	}
}

// TestPluginStub_IsGofmtClean ensures generated plugin files are canonical gofmt
// output.
func TestPluginStub_IsGofmtClean(t *testing.T) {
	dir := t.TempDir()
	if err := AddPlugin(dir, "allhooks", HookNames()); err != nil {
		t.Fatalf("AddPlugin: %v", err)
	}
	for _, name := range []string{"allhooks.go", "allhooks_test.go"} {
		path := filepath.Join(dir, "internal", "plugin", name)
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want, err := format.Source(src)
		if err != nil {
			t.Fatalf("format.Source(%s): %v", name, err)
		}
		if string(src) != string(want) {
			t.Errorf("%s is not gofmt-clean; diff:\n--- got ---\n%s\n--- want ---\n%s", name, src, want)
		}
	}
}
