package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/contract-to-cash/cli/internal/scaffold"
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

	// Without --core-path the project resolves the published core module, so
	// the README must not carry the local-checkout replace note.
	readme := mustReadFile(t, filepath.Join("my-svc", "README.md"))
	if strings.Contains(readme, "replace github.com/contract-to-cash/core") {
		t.Errorf("README should not mention a replace directive without --core-path; got:\n%s", readme)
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
	if !strings.Contains(gomod, `replace github.com/contract-to-cash/core => "`+core+`"`) {
		t.Errorf("go.mod should contain a replace directive to %s; got:\n%s", core, gomod)
	}
}

// TestInitCmd_CorePathWithSpaces guards that a core checkout path containing
// spaces still yields a go.mod the toolchain can parse: an unquoted replace
// path splits into two tokens and silently corrupts the generated module.
func TestInitCmd_CorePathWithSpaces(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}
	core := fakeCoreCheckoutIn(t, filepath.Join(t.TempDir(), "core check out"))
	t.Chdir(t.TempDir())

	if err := runCLI(t, "init", "my-svc", "--no-interactive", "--core-path", core); err != nil {
		t.Fatalf("init returned error: %v", err)
	}

	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, `replace github.com/contract-to-cash/core => "`+core+`"`) {
		t.Errorf("go.mod should contain a quoted replace directive to %s; got:\n%s", core, gomod)
	}

	// The real assertion: the generated go.mod must parse with the go toolchain.
	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Dir = "my-svc"
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated go.mod does not parse (go mod edit -json): %v\n%s\ngo.mod:\n%s", err, out, gomod)
	}
	if !strings.Contains(string(out), core) {
		t.Errorf("parsed go.mod should resolve the replace path to %s; got:\n%s", core, out)
	}
}

func TestInitCmd_CorePathFromEnv(t *testing.T) {
	core := fakeCoreCheckout(t)
	t.Chdir(t.TempDir())

	if err := runCLIWithCoreEnv(t, core, "init", "my-svc", "--no-interactive"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, `replace github.com/contract-to-cash/core => "`+core+`"`) {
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

// TestInitCmd_InvalidModule guards that a malformed --module value is rejected
// with a non-zero exit and no project directory is created. Without validation
// the value is interpolated verbatim into go.mod and produces a module the go
// toolchain cannot parse (issue #9).
func TestInitCmd_InvalidModule(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, mod := range []string{"example.com/foo bar", "example.com/Foo!", "example.com/foo\nbar"} {
		err := runCLI(t, "init", "my-svc", "--no-interactive", "--module", mod)
		if err == nil {
			t.Errorf("expected error for invalid --module %q", mod)
		}
		if _, statErr := os.Stat("my-svc"); !os.IsNotExist(statErr) {
			t.Errorf("no project directory should be created when --module %q is invalid", mod)
		}
	}
}

// TestInitCmd_InvalidCoreVersion guards that a malformed --core-version is
// rejected before any files are created. "latest" and valid semver are the only
// accepted values; anything else would corrupt the go.mod require block (#9).
func TestInitCmd_InvalidCoreVersion(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, ver := range []string{"0.1.0", "not-a-version", "v0.1.0 broken"} {
		err := runCLI(t, "init", "my-svc", "--no-interactive", "--core-version", ver)
		if err == nil {
			t.Errorf("expected error for invalid --core-version %q", ver)
		}
		if _, statErr := os.Stat("my-svc"); !os.IsNotExist(statErr) {
			t.Errorf("no project directory should be created when --core-version %q is invalid", ver)
		}
	}
}

// TestInitCmd_ModuleGoModParses is the positive regression test mirroring
// TestInitCmd_CorePathWithSpaces: a valid --module must yield a go.mod that the
// go toolchain can parse via `go mod edit -json`.
func TestInitCmd_ModuleGoModParses(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}
	t.Chdir(t.TempDir())

	const mod = "example.com/acme/billing"
	if err := runCLI(t, "init", "my-svc", "--no-interactive", "--module", mod, "--core-version", "v0.1.0"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}

	gomod := mustReadFile(t, filepath.Join("my-svc", "go.mod"))
	if !strings.Contains(gomod, "module "+mod) {
		t.Errorf("go.mod should use the --module flag; got:\n%s", gomod)
	}

	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Dir = "my-svc"
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated go.mod does not parse (go mod edit -json): %v\n%s\ngo.mod:\n%s", err, out, gomod)
	}
	if !strings.Contains(string(out), mod) {
		t.Errorf("parsed go.mod should carry the module path %s; got:\n%s", mod, out)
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

// TestInitCmd_InteractiveInvalidCurrency guards that an unsupported --currency
// is rejected before the interactive wizard starts. huh's Select pre-selects
// only on an exact match, so without upfront normalization an invalid value
// would silently fall back to JPY instead of erroring like the
// non-interactive path.
func TestInitCmd_InteractiveInvalidCurrency(t *testing.T) {
	t.Chdir(t.TempDir())

	// No --no-interactive: the currency check must fire before the wizard.
	err := runCLI(t, "init", "my-svc", "--currency", "GBP")
	if err == nil {
		t.Fatal("expected error for unsupported currency in interactive mode")
	}
	if !strings.Contains(err.Error(), "GBP") {
		t.Errorf("error should come from currency validation (mentioning GBP), not the wizard; got: %v", err)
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

// TestInitCmd_FileNameCollision guards issue #12 item 8: when a regular file
// (not a directory) already occupies the target path, the error must say so
// rather than the misleading "directory ... already exists".
func TestInitCmd_FileNameCollision(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("my-svc", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := runCLI(t, "init", "my-svc", "--no-interactive")
	if err == nil {
		t.Fatal("expected error when a file with the service name already exists")
	}
	if !strings.Contains(err.Error(), "a file named") {
		t.Errorf("error should report a file collision, not a directory; got: %v", err)
	}
}

// TestScaffoldProject_CleansUpPartialOnFailure guards issue #12 item 4: a
// mid-scaffold failure must not leave a partial project behind (which would then
// block a re-run with "directory already exists"). A regular file placed where
// Init needs to create the cmd/ directory forces the failure after go.mod and
// main.go are written.
func TestScaffoldProject_CleansUpPartialOnFailure(t *testing.T) {
	base := t.TempDir()
	outputDir := filepath.Join(base, "proj")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "cmd"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}

	data := &scaffold.InitData{
		ServiceName:   "proj",
		ModulePath:    "example.com/proj",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "latest",
		Currency:      "JPY",
		Port:          "8080",
		ContractTypes: []string{"subscription"},
	}

	if err := scaffoldProject(outputDir, data); err == nil {
		t.Fatal("expected scaffold to fail when cmd/ is blocked by a file")
	}
	if _, statErr := os.Stat(outputDir); !os.IsNotExist(statErr) {
		t.Errorf("partial project should be cleaned up on failure; still present: %v", statErr)
	}
}
