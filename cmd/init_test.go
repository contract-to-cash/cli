package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitCmd_NonInteractive(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "init", "my-svc", "--no-interactive"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}

	for _, f := range []string{
		"go.mod",
		"main.go",
		"cmd/root.go",
		"cmd/serve.go",
		"internal/config/config.go",
		"internal/handler/handler.go",
		"internal/infrastructure/setup.go",
		"Makefile",
		"Dockerfile",
		".gitignore",
		"README.md",
	} {
		if _, err := os.Stat(filepath.Join("my-svc", f)); err != nil {
			t.Errorf("expected generated file %s: %v", f, err)
		}
	}

	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, "module github.com/my-svc") {
		t.Errorf("go.mod should default the module path to github.com/<name>; got:\n%s", gomod)
	}
	if !strings.Contains(gomod, "github.com/contract-to-cash/core v0.1.0") {
		t.Errorf("go.mod should pin core to the compatible version; got:\n%s", gomod)
	}
	if strings.Contains(gomod, "replace ") {
		t.Errorf("go.mod should not contain a replace directive without --core-path; got:\n%s", gomod)
	}

	// Without --core-path the README must be honest about the untagged core.
	readme := mustReadFile(t, filepath.Join("my-svc", "README.md"))
	if !strings.Contains(readme, "--core-path") || !strings.Contains(readme, "replace github.com/contract-to-cash/core") {
		t.Errorf("README should explain the required replace directive; got:\n%s", readme)
	}
}

func TestInitCmd_ModuleFlag(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "init", "my-svc", "--no-interactive", "--module", "example.com/acme/billing"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, "module example.com/acme/billing") {
		t.Errorf("go.mod should use the --module flag; got:\n%s", gomod)
	}
}

func TestInitCmd_CorePathFlag(t *testing.T) {
	core := fakeCoreCheckout(t)
	t.Chdir(t.TempDir())

	if err := runCLI(t, "init", "my-svc", "--no-interactive", "--core-path", core); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, "replace github.com/contract-to-cash/core => "+core) {
		t.Errorf("go.mod should contain a replace directive to %s; got:\n%s", core, gomod)
	}
}

func TestInitCmd_CorePathFromEnv(t *testing.T) {
	core := fakeCoreCheckout(t)
	t.Setenv("C2C_CORE_PATH", core)
	t.Chdir(t.TempDir())

	if err := runCLI(t, "init", "my-svc", "--no-interactive"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, "replace github.com/contract-to-cash/core => "+core) {
		t.Errorf("go.mod should contain a replace directive from C2C_CORE_PATH; got:\n%s", gomod)
	}
}

func TestInitCmd_CorePathMissingDir(t *testing.T) {
	t.Chdir(t.TempDir())

	err := runCLI(t, "init", "my-svc", "--no-interactive", "--core-path", "/nonexistent/core")
	if err == nil {
		t.Fatal("expected error for nonexistent --core-path")
	}
	if _, statErr := os.Stat("my-svc"); !os.IsNotExist(statErr) {
		t.Error("no project directory should be created when --core-path is invalid")
	}
}

func TestInitCmd_CorePathWithoutGoMod(t *testing.T) {
	notACheckout := t.TempDir() // exists but has no go.mod
	t.Chdir(t.TempDir())

	err := runCLI(t, "init", "my-svc", "--no-interactive", "--core-path", notACheckout)
	if err == nil {
		t.Fatal("expected error for --core-path without go.mod")
	}
	if !strings.Contains(err.Error(), "go.mod") {
		t.Errorf("error should mention the missing go.mod; got: %v", err)
	}
}

func TestInitCmd_InvalidServiceName(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, name := range []string{"My-Svc", "1svc", "-svc", "svc-", "svc_x"} {
		if err := runCLI(t, "init", name, "--no-interactive"); err == nil {
			t.Errorf("expected error for invalid service name %q", name)
		}
	}
}

func TestInitCmd_InvalidPort(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, port := range []string{"0", "65536", "-1", "abc"} {
		if err := runCLI(t, "init", "my-svc", "--no-interactive", "--port", port); err == nil {
			t.Errorf("expected error for invalid port %q", port)
		}
	}
}

func TestInitCmd_InvalidCurrency(t *testing.T) {
	t.Chdir(t.TempDir())

	err := runCLI(t, "init", "my-svc", "--no-interactive", "--currency", "GBP")
	if err == nil {
		t.Fatal("expected error for unsupported currency")
	}
	if !strings.Contains(err.Error(), "GBP") {
		t.Errorf("error should mention the rejected currency; got: %v", err)
	}
}

func TestInitCmd_ExistingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("my-svc", 0o755); err != nil {
		t.Fatal(err)
	}

	if err := runCLI(t, "init", "my-svc", "--no-interactive"); err == nil {
		t.Fatal("expected error when the target directory already exists")
	}
}
