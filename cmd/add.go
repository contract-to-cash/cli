package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/contract-to-cash/cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add components to an existing service",
}

func init() {
	rootCmd.AddCommand(addCmd)
}

// requireProject verifies that the current working directory is a
// contract-to-cash service project before scaffolding a component into it.
// Without this, `c2c add ...` silently writes files into an arbitrary
// directory (e.g. /tmp). It checks that a go.mod exists and that it depends on
// contract-to-cash/core.
func requireProject() error {
	info, err := scaffold.ParseGoMod(".")
	if err != nil {
		// Only a genuinely missing go.mod means "you're not in a project root".
		// A permission/IO/parse error is a real failure and must not be
		// swallowed into the friendly message, which would mislead the user.
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("not a contract-to-cash project: no go.mod in the current directory; " +
				"run this command from your service root (create one with 'c2c init')")
		}
		return fmt.Errorf("not a contract-to-cash project: %w", err)
	}
	if info.CoreModule == "" {
		return fmt.Errorf("current project (%s) does not depend on github.com/contract-to-cash/core; "+
			"run 'c2c add' from a project scaffolded with 'c2c init'", info.ModulePath)
	}
	return nil
}
