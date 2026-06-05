package scaffold

import (
	"strings"
	"testing"
)

// TestInitDockerfile_Buildable guards the two breaks that stopped a freshly
// scaffolded project's `docker build`: a base image older than the module's go
// directive, and COPYing a go.sum that a fresh project does not have.
func TestInitDockerfile_Buildable(t *testing.T) {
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
	// A fresh `c2c init` project has no go.sum, so a literal `COPY go.mod go.sum`
	// makes docker build fail. Require an optional (globbed) or go.mod-only copy.
	if strings.Contains(got, "COPY go.mod go.sum ") {
		t.Errorf("Dockerfile COPYs a non-existent go.sum in a fresh project; got:\n%s", got)
	}
}
