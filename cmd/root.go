package cmd

import (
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

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
