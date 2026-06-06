package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestInitDockerfile_Content does fast, hermetic content checks on the generated
// Dockerfile. It is a lint, not a buildability proof — the real build is verified
// by TestInitDockerCompilesAgainstCore. These checks guard the specific
// regressions seen before: a base image older than the module's go directive, a
// COPY of a go.sum that fresh projects do not have, and a missing dependency
// resolution step (without `go mod tidy` the default -mod=readonly build fails
// with "missing go.sum entry").
func TestInitDockerfile_Content(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		Port:        "8080",
		WithDocker:  true,
	}
	out, err := Render("templates/init/Dockerfile.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := string(out)

	if strings.Contains(got, "golang:1.24") {
		t.Errorf("base image golang:1.24 is older than the generated go.mod (go 1.25.x); got:\n%s", got)
	}
	if !strings.Contains(got, "golang:1.25") {
		t.Errorf("expected golang:1.25 base image; got:\n%s", got)
	}
	if strings.Contains(got, "COPY go.mod go.sum ") {
		t.Errorf("Dockerfile COPYs a non-existent go.sum in a fresh project; got:\n%s", got)
	}
	if !strings.Contains(got, "go mod tidy") {
		t.Errorf("Dockerfile must run `go mod tidy` so the readonly build resolves deps; got:\n%s", got)
	}
}

// TestInitDockerCompilesAgainstCore proves the Dockerfile's builder approach
// actually produces a buildable project: scaffold with Docker, then reproduce the
// builder steps (go mod tidy -> default/readonly go build) against a real core
// checkout. Skipped unless C2C_CORE_PATH is set.
func TestInitDockerCompilesAgainstCore(t *testing.T) {
	abs := corePathOrSkip(t)

	dir := t.TempDir()
	data := &InitData{
		ServiceName:   "docker-svc",
		ModulePath:    "example.com/dockersvc",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "latest",
		Port:          "8080",
		ContractTypes: []string{"subscription"},
		PricingModels: []string{"flat"},
		WithDocker:    true,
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

	// Mirror the Dockerfile builder: `go mod tidy` then a default (-mod=readonly)
	// `go build`. No GOFLAGS=-mod=mod here — that is the point of the test.
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Fatalf("go mod tidy failed:\n%s", out)
	}
	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("readonly build (Dockerfile flow) failed:\n%s", out)
	}
}
