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
	gatewayMethods = ""
	gatewayNoInteractive = false
}

// runCLI executes the root command with the given args and returns the error.
// Output is captured to keep test logs quiet.
func runCLI(t *testing.T, args ...string) error {
	t.Helper()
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
	dir := t.TempDir()
	gomod := "module github.com/contract-to-cash/core\n\ngo 1.25.8\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}
