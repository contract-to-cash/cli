package cmd

import (
	"fmt"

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
		return fmt.Errorf("not a contract-to-cash project: no go.mod in the current directory; " +
			"run this command from your service root (create one with 'c2c init')")
	}
	if info.CoreModule == "" {
		return fmt.Errorf("current project (%s) does not depend on github.com/contract-to-cash/core; "+
			"run 'c2c add' from a project scaffolded with 'c2c init'", info.ModulePath)
	}
	return nil
}
