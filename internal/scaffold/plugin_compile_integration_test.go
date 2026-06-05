package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestPluginCompilesAgainstCore generates a plugin that exercises every hook
// shape (money results, error-only with money params) and type-checks it against
// a real contract-to-cash/core checkout. It is skipped unless C2C_CORE_PATH points
// at a local core module, so the default unit-test run stays hermetic.
//
//	C2C_CORE_PATH=/path/to/core go test ./internal/scaffold/ -run TestPluginCompilesAgainstCore
func TestPluginCompilesAgainstCore(t *testing.T) {
	corePath := os.Getenv("C2C_CORE_PATH")
	if corePath == "" {
		t.Skip("set C2C_CORE_PATH to a local contract-to-cash/core checkout to run this test")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}
	abs, err := filepath.Abs(corePath)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	gomod := "module example.com/plugincompile\n\ngo 1.25.8\n\n" +
		"require github.com/contract-to-cash/core v0.0.0\n\n" +
		"replace github.com/contract-to-cash/core => " + abs + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	// Cover both result shapes: money-returning hooks and error-only hooks that
	// take a shared.Money parameter.
	hooks := []string{"discount", "tax", "before-charge", "refund", "after-charge", "contract-activate"}
	if err := AddPlugin(dir, "demo", hooks); err != nil {
		t.Fatalf("AddPlugin returned error: %v", err)
	}

	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("generated plugin failed to compile against core:\n%s", out)
	}
}
