package cmd

import (
	"fmt"

	"github.com/contract-to-cash/cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var addRepositoryCmd = &cobra.Command{
	Use:   "repository <entity-name>",
	Short: "Add a repository implementation",
	Long:  "Scaffolds a new in-memory repository for the specified entity.",
	Args:  cobra.ExactArgs(1),
	RunE:  runAddRepository,
}

func init() {
	addCmd.AddCommand(addRepositoryCmd)
}

func runAddRepository(cmd *cobra.Command, args []string) error {
	if err := requireProject(); err != nil {
		return err
	}
	name := args[0]
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid entity name %q: must be lowercase alphanumeric with hyphens", name)
	}

	fmt.Printf("Adding repository for %s\n\n", name)
	return scaffold.AddRepository(".", name)
}
