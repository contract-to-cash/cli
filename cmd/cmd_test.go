package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// resetFlags restores all package-level flag variables to their defaults.
// Cobra flag variables persist across Execute calls within a test binary, so
// every test run must start from a clean slate.
func resetFlags(t *testing.T) {
	t.Helper()
	initModule = ""
	initCoreVersion = "latest"
	initCorePath = ""
	initCurrency = "JPY"
	initPort = "8080"
	initNoInteractive = false
	pluginHooks = ""
	pluginCurrency = "JPY"
	pluginNoInteractive = false
	gatewayMethods = ""
	gatewayNoInteractive = false
}

// runCLI executes the root command with the given args and returns the error.
// Output is captured to keep test logs quiet. C2C_CORE_PATH is pinned to empty
// so tests stay hermetic when the developer's shell exports it (e.g. for the
// CompilesAgainstCore integration tests); use runCLIWithCoreEnv to exercise
// the env-var fallback.
func runCLI(t *testing.T, args ...string) error {
	t.Helper()
	return runCLIWithCoreEnv(t, "", args...)
}

// runCLIWithCoreEnv is runCLI with C2C_CORE_PATH set to corePath for the
// duration of the test.
func runCLIWithCoreEnv(t *testing.T, corePath string, args ...string) error {
	t.Helper()
	t.Setenv("C2C_CORE_PATH", corePath)
	resetFlags(t)
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	rootCmd.SetArgs(nil)
	return err
}

// fakeCoreCheckout creates a directory that looks like a Go module checkout
// (contains a go.mod), suitable for --core-path validation.
func fakeCoreCheckout(t *testing.T) string {
	t.Helper()
	return fakeCoreCheckoutIn(t, t.TempDir())
}

// fakeCoreCheckoutIn writes a minimal go.mod into dir (created if needed) so
// it passes --core-path validation.
func fakeCoreCheckoutIn(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gomod := "module github.com/contract-to-cash/core\n\ngo 1.25.8\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// chdirProject chdirs into a temp dir that looks like a contract-to-cash
// service project (has a go.mod depending on core), so `c2c add` project
// validation passes.
func chdirProject(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	gomod := "module github.com/example/svc\n\ngo 1.25.8\n\n" +
		"require github.com/contract-to-cash/core v0.1.0\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}
