package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/contract-to-cash/cli/internal/prompt"
	"github.com/contract-to-cash/cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	initModule        string
	initCoreVersion   string
	initPort          string
	initNoInteractive bool
)

var initCmd = &cobra.Command{
	Use:   "init <service-name>",
	Short: "Initialize a new service project",
	Long:  "Scaffolds a new service project built on the contract-to-cash/core framework.",
	Args:  cobra.ExactArgs(1),
	RunE:  runInit,
}

func init() {
	initCmd.Flags().StringVarP(&initModule, "module", "m", "", "Go module path (default: github.com/<service-name>)")
	initCmd.Flags().StringVar(&initCoreVersion, "core-version", "latest", "Core library version")
	initCmd.Flags().StringVar(&initPort, "port", "8080", "Default HTTP server port")
	initCmd.Flags().BoolVar(&initNoInteractive, "no-interactive", false, "Skip interactive prompts")
	rootCmd.AddCommand(initCmd)
}

// validName allows lowercase alphanumeric with hyphens, but not starting/ending with hyphen.
var validName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

func validatePort(port string) error {
	n, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("invalid port %q: must be a number", port)
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("invalid port %d: must be between 1 and 65535", n)
	}
	return nil
}

func runInit(cmd *cobra.Command, args []string) error {
	name := args[0]
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid service name %q: must start with a letter, contain only lowercase alphanumeric and hyphens (e.g. 'my-service')", name)
	}

	outputDir, err := filepath.Abs(name)
	if err != nil {
		return err
	}

	if _, err := os.Stat(outputDir); err == nil {
		return fmt.Errorf("directory %s already exists", outputDir)
	}

	var data *scaffold.InitData

	if initNoInteractive {
		if err := validatePort(initPort); err != nil {
			return err
		}

		modulePath := initModule
		if modulePath == "" {
			modulePath = "github.com/" + name
		}
		data = &scaffold.InitData{
			ServiceName:   name,
			ModulePath:    modulePath,
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   initCoreVersion,
			Port:          initPort,
			ContractTypes: []string{"subscription"},
			BillingCycles: []string{"monthly"},
			PricingModels: []string{"flat"},
			WithDocker:    true,
		}
	} else {
		answers, err := prompt.RunInitWizard(name)
		if err != nil {
			return fmt.Errorf("wizard cancelled: %w", err)
		}
		if err := validatePort(answers.Port); err != nil {
			return err
		}
		data = &scaffold.InitData{
			ServiceName:   name,
			ModulePath:    answers.ModulePath,
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   initCoreVersion,
			Port:          answers.Port,
			ContractTypes: answers.ContractTypes,
			BillingCycles: answers.BillingCycles,
			PricingModels: answers.PricingModels,
			Plugins:       answers.Plugins,
			WithDocker:    answers.WithDocker,
		}
	}

	fmt.Printf("\nCreating service %s in %s\n\n", name, outputDir)

	if err := scaffold.Init(outputDir, data); err != nil {
		return err
	}

	fmt.Printf("\nDone! To get started:\n\n")
	fmt.Printf("  cd %s\n", name)
	fmt.Printf("  go mod tidy\n")
	fmt.Printf("  make run\n\n")
	fmt.Printf("Templates compatible with contract-to-cash/core %s\n\n", scaffold.CompatibleCoreVersion)
	return nil
}
