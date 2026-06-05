package scaffold

import (
	"strings"
	"testing"
)

// TestInitGoMod_GoDirectiveMatchesCore guards that scaffolded projects declare a
// Go version new enough for contract-to-cash/core. core requires go >= 1.25.x, so
// a generated `go 1.24` directive makes `go build`/`go mod tidy` fail under
// GOTOOLCHAIN=local.
func TestInitGoMod_GoDirectiveMatchesCore(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		CoreModule:  "github.com/contract-to-cash/core",
		CoreVersion: "v0.1.0",
	}
	out, err := Render("templates/init/go.mod.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := string(out)
	if strings.Contains(got, "go 1.24") {
		t.Errorf("generated go.mod declares go 1.24, which is older than core's requirement; got:\n%s", got)
	}
	if !strings.Contains(got, "go 1.25") {
		t.Errorf("generated go.mod should declare go 1.25; got:\n%s", got)
	}
}
