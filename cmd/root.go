package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:     "c2c",
	Short:   "Contract-to-Cash service scaffolding tool",
	Long:    "c2c generates service projects built on the contract-to-cash/core framework.",
	Version: version,
	// Errors and usage are printed once by Execute below. Without these,
	// cobra prints "Error: ..." plus the full usage text, and Execute then
	// prints the same error a second time.
	SilenceErrors: true,
	SilenceUsage:  true,
}

func init() {
	// Tag flag-parsing failures (unknown flag, bad value) so Execute can add a
	// "--help" hint for these usage errors while runtime errors stay terse. The
	// func is inherited by every subcommand.
	rootCmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return usageError{err}
	})
}

// usageError marks an error that stems from misusing the CLI (bad flags), as
// opposed to a runtime failure. Execute appends a --help hint for these.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// Execute runs the root command, printing any error and exiting non-zero.
func Execute() {
	if code := execute(); code != 0 {
		os.Exit(code)
	}
}

// execute runs the root command and returns the process exit code. It writes to
// the command's configured error writer (rootCmd.ErrOrStderr, overridable in
// tests via SetErr) rather than os.Stderr directly, so captured output does not
// leak to the real stderr.
func execute() int {
	cmd, err := rootCmd.ExecuteC()
	if err == nil {
		return 0
	}
	// cmd is the command that actually failed (e.g. "c2c init"); use its error
	// writer, which inherits rootCmd's when unset.
	out := cmd.ErrOrStderr()
	_, _ = fmt.Fprintln(out, "Error:", err)
	if isUsageError(err) {
		_, _ = fmt.Fprintf(out, "Run '%s --help' for usage.\n", cmd.CommandPath())
	}
	return 1
}

func isUsageError(err error) bool {
	var ue usageError
	return errors.As(err, &ue)
}
