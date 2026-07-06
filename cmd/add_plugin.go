package cmd

import (
	"fmt"
	"strings"

	"github.com/contract-to-cash/cli/internal/prompt"
	"github.com/contract-to-cash/cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	pluginHooks         string
	pluginCurrency      string
	pluginNoInteractive bool
)

var addPluginCmd = &cobra.Command{
	Use:   "plugin <plugin-name>",
	Short: "Add a plugin skeleton",
	Long:  "Scaffolds a new plugin that implements the specified hooks from contract-to-cash/core.",
	Args:  cobra.ExactArgs(1),
	RunE:  runAddPlugin,
}

func init() {
	addPluginCmd.Flags().StringVar(&pluginHooks, "hooks", "", "Comma-separated hooks to implement (e.g. discount,tax,contract-activate)")
	addPluginCmd.Flags().StringVar(&pluginCurrency, "currency", scaffold.DefaultCurrency, "Currency for generated hook stubs (JPY, USD, EUR)")
	addPluginCmd.Flags().BoolVar(&pluginNoInteractive, "no-interactive", false, "Skip interactive prompts (requires --hooks)")
	addCmd.AddCommand(addPluginCmd)
}

func runAddPlugin(cmd *cobra.Command, args []string) error {
	if err := requireProject(); err != nil {
		return err
	}
	name := args[0]
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid plugin name %q: must be lowercase alphanumeric with hyphens", name)
	}

	currency, err := scaffold.NormalizeCurrency(pluginCurrency)
	if err != nil {
		return err
	}

	var hookList []string

	if pluginHooks != "" {
		// Non-interactive: use --hooks flag. normalizeMethods trims, drops
		// empty entries (so `--hooks "discount,"` no longer fails on an empty
		// element), and de-duplicates — matching add_gateway.go's --methods.
		hookList = normalizeMethods(strings.Split(pluginHooks, ","))
	} else if pluginNoInteractive {
		// Skip the wizard but there is no sensible default hook set, so require
		// an explicit --hooks (mirrors init / add gateway's --no-interactive).
		return fmt.Errorf("no hooks specified: pass --hooks when using --no-interactive")
	} else {
		// Interactive: show hook selector
		answers, err := prompt.RunAddPluginWizard(name)
		if err != nil {
			return fmt.Errorf("wizard cancelled: %w", err)
		}
		hookList = answers.Hooks
	}

	if len(hookList) == 0 {
		return fmt.Errorf("no hooks selected")
	}

	fmt.Printf("Adding plugin %s with hooks: %s\n\n", name, strings.Join(hookList, ", "))
	return scaffold.AddPlugin(".", name, hookList, scaffold.WithPluginCurrency(currency))
}
