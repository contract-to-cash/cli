package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestInitMakefile_Content is a fast, hermetic content check on the generated
// Makefile. A freshly scaffolded project has a minimal go.mod and no go.sum, so a
// bare `go build` (default -mod=readonly) fails with "missing go.sum entry". The
// README advertises `make run` as the quick-start, and `run` depends on `build`,
// so `build` must resolve dependencies (via `tidy`) first or the very first
// documented command fails for every new user.
func TestInitMakefile_Content(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		Port:        "8080",
	}
	out, err := Render("templates/init/Makefile.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := string(out)

	if !strings.Contains(got, "build: tidy") {
		t.Errorf("`build` target must depend on `tidy` so a fresh project resolves deps before building; got:\n%s", got)
	}
	if !strings.Contains(got, "run: build") {
		t.Errorf("expected `run` to depend on `build`; got:\n%s", got)
	}
}

// TestInitMakefileBuildAgainstCore proves the documented quick-start actually
// works: scaffold a project, wire a local replace to a real core checkout, and
// run `make build` (the step `make run` performs before serving). This reproduces
// the regression where `make build`/`make run` failed on a fresh project with
// "missing go.sum entry" because the build target did not resolve deps first.
// Skipped unless C2C_CORE_PATH is set.
func TestInitMakefileBuildAgainstCore(t *testing.T) {
	abs := corePathOrSkip(t)

	dir := t.TempDir()
	data := &InitData{
		ServiceName:   "make-svc",
		ModulePath:    "example.com/makesvc",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "latest",
		Port:          "8080",
		ContractTypes: []string{"subscription"},
		PricingModels: []string{"flat"},
	}
	if err := Init(dir, data); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	// core has no published tags; resolve it locally like the test harness does.
	gomodPath := filepath.Join(dir, "go.mod")
	f, err := os.OpenFile(gomodPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\nreplace github.com/contract-to-cash/core => " + abs + "\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	// Run the documented quick-start's build step exactly as a user would, with no
	// manual `go mod tidy` first. This must succeed on a fresh project.
	build := exec.Command("make", "build")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("`make build` failed on a fresh project:\n%s", out)
	}
}
