package cmd

import (
	"fmt"
	"strings"

	"github.com/contract-to-cash/cli/internal/prompt"
	"github.com/contract-to-cash/cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	gatewayMethods       string
	gatewayNoInteractive bool
)

var addGatewayCmd = &cobra.Command{
	Use:   "gateway <gateway-name>",
	Short: "Add a payment gateway adapter",
	Long:  "Scaffolds a new payment gateway implementation of port.PaymentGateway.",
	Args:  cobra.ExactArgs(1),
	RunE:  runAddGateway,
}

func init() {
	addGatewayCmd.Flags().StringVar(&gatewayMethods, "methods", "", "Comma-separated supported payment methods")
	addGatewayCmd.Flags().BoolVar(&gatewayNoInteractive, "no-interactive", false, "Skip interactive prompts")
	addCmd.AddCommand(addGatewayCmd)
}

func runAddGateway(cmd *cobra.Command, args []string) error {
	if err := requireProject(); err != nil {
		return err
	}
	name := args[0]
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid gateway name %q: must be lowercase alphanumeric with hyphens", name)
	}

	var methods []string

	if gatewayMethods != "" {
		// Non-interactive
		methods = strings.Split(gatewayMethods, ",")
	} else if gatewayNoInteractive {
		methods = []string{"credit_card"}
	} else {
		// Interactive
		answers, err := prompt.RunAddGatewayWizard(name)
		if err != nil {
			return fmt.Errorf("wizard cancelled: %w", err)
		}
		methods = answers.Methods
	}

	methods = normalizeMethods(methods)
	if len(methods) == 0 {
		return fmt.Errorf("no payment methods selected")
	}
	for _, m := range methods {
		if !scaffold.IsSupportedPaymentMethod(m) {
			return fmt.Errorf("unsupported payment method %q: must be one of %s",
				m, strings.Join(scaffold.SupportedPaymentMethods, ", "))
		}
	}

	fmt.Printf("Adding gateway %s with methods: %s\n\n", name, strings.Join(methods, ", "))
	return scaffold.AddGateway(".", name, methods)
}

// normalizeMethods trims, drops empty entries, and de-duplicates payment methods
// while preserving order.
func normalizeMethods(methods []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(methods))
	for _, m := range methods {
		m = strings.TrimSpace(m)
		if m == "" || seen[m] {
			continue
		}
		seen[m] = true
		out = append(out, m)
	}
	return out
}
