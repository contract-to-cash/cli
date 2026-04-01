package cmd

import "github.com/spf13/cobra"

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add components to an existing service",
}

func init() {
	rootCmd.AddCommand(addCmd)
}
