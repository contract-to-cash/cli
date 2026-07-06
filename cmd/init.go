package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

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

// corePathEnv is the environment variable consulted as a fallback for the
// --core-path flag. It only applies to the flag (non-interactive) path; the
// wizard pre-fills its core-path field from it instead, so an intentionally
// empty wizard answer is honored rather than silently overridden (issue #12).
const corePathEnv = "C2C_CORE_PATH"

// resolveCorePathFlag resolves the local core checkout path from the
// --core-path flag, falling back to the C2C_CORE_PATH environment variable
// when the flag is empty. It returns an empty string when neither is set, and
// an error when the path is set but does not look like a Go module checkout.
func resolveCorePathFlag(flagValue string) (string, error) {
	path := flagValue
	if path == "" {
		path = os.Getenv(corePathEnv)
	}
	return scaffold.ResolveCorePath(path)
}

// scaffoldProject runs the scaffolder and, on failure, removes the partial
// project directory it created so a re-run isn't blocked by "directory already
// exists" (issue #12). runInit only calls this after confirming outputDir did
// not previously exist, so the directory is ours to remove.
func scaffoldProject(outputDir string, data *scaffold.InitData) error {
	if err := scaffold.Init(outputDir, data); err != nil {
		if rmErr := os.RemoveAll(outputDir); rmErr != nil {
			return fmt.Errorf("%w\n(failed to clean up the partial project at %s: %v; remove it manually and re-run)", err, outputDir, rmErr)
		}
		return err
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

	if info, err := os.Stat(outputDir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("a file named %s already exists; choose a different service name", name)
		}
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
		if err := scaffold.ValidatePort(initPort); err != nil {
			return err
		}
		currency, err := scaffold.NormalizeCurrency(initCurrency)
		if err != nil {
			return err
		}
		corePath, err := resolveCorePathFlag(initCorePath)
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
		// Pre-fill the wizard's core-path field from the flag, falling back to
		// C2C_CORE_PATH. Doing the env fallback here (rather than after the
		// wizard) makes the value visible and editable, and lets an
		// intentionally-cleared field mean "use the published module" — the
		// env var no longer silently overrides an empty answer (issue #12).
		corePathDefault := initCorePath
		if corePathDefault == "" {
			corePathDefault = os.Getenv(corePathEnv)
		}
		answers, err := prompt.RunInitWizard(name, initModule, initPort, corePathDefault, currencyDefault)
		if err != nil {
			return fmt.Errorf("wizard cancelled: %w", err)
		}
		// Defensive: the wizard's Validate already rejects malformed input, but
		// re-check the resolved module path (which may have been defaulted).
		if err := scaffold.ValidateModulePath(answers.ModulePath); err != nil {
			return err
		}
		if err := scaffold.ValidatePort(answers.Port); err != nil {
			return err
		}
		currency, err := scaffold.NormalizeCurrency(answers.Currency)
		if err != nil {
			return err
		}
		// No env fallback here: the answer is taken literally so a cleared
		// field is honored. The env var already pre-filled corePathDefault.
		corePath, err := scaffold.ResolveCorePath(answers.CorePath)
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

	if err := scaffoldProject(outputDir, data); err != nil {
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
