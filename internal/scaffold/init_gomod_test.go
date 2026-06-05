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

// TestInitGoMod_NoLatestVersion guards that the core require line never contains
// the literal "latest", which is not a valid module version and makes every go
// command fail to parse the generated go.mod.
func TestInitGoMod_NoLatestVersion(t *testing.T) {
	for _, ver := range []string{"latest", ""} {
		data := &InitData{
			ServiceName: "svc",
			ModulePath:  "github.com/example/svc",
			CoreModule:  "github.com/contract-to-cash/core",
			CoreVersion: ver,
		}
		out, err := Render("templates/init/go.mod.tmpl", data)
		if err != nil {
			t.Fatalf("Render(%q) failed: %v", ver, err)
		}
		got := string(out)
		if strings.Contains(got, "core latest") {
			t.Errorf("CoreVersion=%q: go.mod contains invalid version 'latest':\n%s", ver, got)
		}
		if !strings.Contains(got, "core "+CompatibleCoreVersion) {
			t.Errorf("CoreVersion=%q: expected fallback to %s; got:\n%s", ver, CompatibleCoreVersion, got)
		}
	}
}
