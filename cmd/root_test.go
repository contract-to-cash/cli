package cmd

import (
	"bytes"
	"strings"
	"testing"
)

// TestExecute_UsageErrorHint guards issue #12 item 5: a flag-parsing (usage)
// error is written to the command's configured error writer and carries a
// "--help" hint pointing at the failing subcommand.
func TestExecute_UsageErrorHint(t *testing.T) {
	resetFlags(t)
	t.Setenv("C2C_CORE_PATH", "")

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"init", "--nonexistent-flag"})
	code := execute()
	rootCmd.SetArgs(nil)

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	out := buf.String()
	if !strings.Contains(out, "Error:") {
		t.Errorf("error should be written to the configured writer; got:\n%s", out)
	}
	if !strings.Contains(out, "--help") {
		t.Errorf("usage error should carry a --help hint; got:\n%s", out)
	}
	if !strings.Contains(out, "c2c init") {
		t.Errorf("hint should reference the failing subcommand 'c2c init'; got:\n%s", out)
	}
}

// TestExecute_RuntimeErrorNoHint guards that a runtime error (not a flag misuse)
// is reported to the configured writer without the --help hint, and does not
// leak to os.Stderr.
func TestExecute_RuntimeErrorNoHint(t *testing.T) {
	resetFlags(t)
	t.Setenv("C2C_CORE_PATH", "")
	t.Chdir(t.TempDir())

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	// A bad --port value fails validation inside runInit — a runtime error, not
	// a flag-parse error.
	rootCmd.SetArgs([]string{"init", "my-svc", "--no-interactive", "--port", "abc"})
	code := execute()
	rootCmd.SetArgs(nil)

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	out := buf.String()
	if !strings.Contains(out, "Error:") {
		t.Errorf("error should be written to the configured writer; got:\n%s", out)
	}
	if strings.Contains(out, "--help") {
		t.Errorf("runtime error should not carry a usage hint; got:\n%s", out)
	}
}
