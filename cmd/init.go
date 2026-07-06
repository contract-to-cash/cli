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
	initCorePath      string
	initCurrency      string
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
	initCmd.Flags().StringVar(&initCorePath, "core-path", "", "Path to a local contract-to-cash/core checkout; writes a replace directive into the generated go.mod (fallback: C2C_CORE_PATH env var)")
	initCmd.Flags().StringVar(&initCurrency, "currency", scaffold.DefaultCurrency, "Currency for generated plugin code (JPY, USD, EUR); only used when plugins are selected in the wizard")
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

// resolveCorePath resolves the local core checkout path from the --core-path
// flag, falling back to the C2C_CORE_PATH environment variable. It returns an
// empty string when neither is set, and an error when the path is set but does
// not look like a Go module checkout.
func resolveCorePath(flagValue string) (string, error) {
	path := flagValue
	if path == "" {
		path = os.Getenv("C2C_CORE_PATH")
	}
	if path == "" {
		return "", nil
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve core path %q: %w", path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("core path %s: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("core path %s is not a directory", abs)
	}
	if _, err := os.Stat(filepath.Join(abs, "go.mod")); err != nil {
		return "", fmt.Errorf("core path %s does not contain a go.mod (expected a contract-to-cash/core checkout)", abs)
	}
	return abs, nil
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

	// Pre-flight validation for values that are interpolated verbatim into the
	// generated go.mod. Reject bad input before any files are created, and (for
	// the interactive path) before the wizard starts — mirroring the --currency
	// check below. --core-version applies to both paths; a non-empty --module
	// flag is checked here so an invalid value fails fast even in the wizard.
	if err := scaffold.ValidateCoreVersion(initCoreVersion); err != nil {
		return err
	}
	if initModule != "" {
		if err := scaffold.ValidateModulePath(initModule); err != nil {
			return err
		}
	}

	var data *scaffold.InitData

	if initNoInteractive {
		if err := validatePort(initPort); err != nil {
			return err
		}
		currency, err := scaffold.NormalizeCurrency(initCurrency)
		if err != nil {
			return err
		}
		corePath, err := resolveCorePath(initCorePath)
		if err != nil {
			return err
		}

		modulePath := initModule
		if modulePath == "" {
			modulePath = "github.com/" + name
		}
		if err := scaffold.ValidateModulePath(modulePath); err != nil {
			return err
		}
		data = &scaffold.InitData{
			ServiceName:   name,
			ModulePath:    modulePath,
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   initCoreVersion,
			CorePath:      corePath,
			Currency:      currency,
			Port:          initPort,
			ContractTypes: []string{"subscription"},
			BillingCycles: []string{"monthly"},
			PricingModels: []string{"flat"},
			WithDocker:    true,
		}
	} else {
		// Normalize the --currency flag before entering the wizard: huh's
		// Select only pre-selects on an exact match, so a lowercase or
		// unsupported value would otherwise silently fall back to the first
		// option (JPY) instead of failing like the non-interactive path.
		currencyDefault, err := scaffold.NormalizeCurrency(initCurrency)
		if err != nil {
			return err
		}
		answers, err := prompt.RunInitWizard(name, initModule, initPort, initCorePath, currencyDefault)
		if err != nil {
			return fmt.Errorf("wizard cancelled: %w", err)
		}
		// Defensive: the wizard's Validate already rejects malformed input, but
		// re-check the resolved module path (which may have been defaulted).
		if err := scaffold.ValidateModulePath(answers.ModulePath); err != nil {
			return err
		}
		if err := validatePort(answers.Port); err != nil {
			return err
		}
		currency, err := scaffold.NormalizeCurrency(answers.Currency)
		if err != nil {
			return err
		}
		corePath, err := resolveCorePath(answers.CorePath)
		if err != nil {
			return err
		}
		data = &scaffold.InitData{
			ServiceName:   name,
			ModulePath:    answers.ModulePath,
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   initCoreVersion,
			CorePath:      corePath,
			Currency:      currency,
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
	if data.CorePath != "" {
		fmt.Printf("contract-to-cash/core is resolved from the local checkout at\n")
		fmt.Printf("  %s\n", data.CorePath)
		fmt.Printf("(via a replace directive in go.mod).\n\n")
	}
	fmt.Printf("Templates compatible with contract-to-cash/core %s\n\n", scaffold.CompatibleCoreVersion)
	return nil
}
