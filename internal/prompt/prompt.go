package prompt

import (
	"github.com/charmbracelet/huh"
	"github.com/contract-to-cash/cli/internal/scaffold"
)

// InitAnswers holds all answers from the interactive init wizard.
type InitAnswers struct {
	ServiceName   string
	ModulePath    string
	CorePath      string
	Currency      string
	Port          string
	ContractTypes []string
	BillingCycles []string
	PricingModels []string
	Plugins       []string
	WithDocker    bool
}

// RunInitWizard runs the interactive init prompts. defaultModule, defaultPort,
// defaultCorePath and defaultCurrency pre-fill the corresponding fields
// (typically from the --module / --port / --core-path / --currency flags).
func RunInitWizard(serviceName, defaultModule, defaultPort, defaultCorePath, defaultCurrency string) (*InitAnswers, error) {
	a := &InitAnswers{
		ServiceName: serviceName,
		ModulePath:  defaultModule,
		CorePath:    defaultCorePath,
		Currency:    defaultCurrency,
		Port:        defaultPort,
		WithDocker:  true,
	}
	if a.Currency == "" {
		a.Currency = scaffold.DefaultCurrency
	}
	if a.Port == "" {
		a.Port = "8080"
	}

	// Placeholder module path shown when the field is left empty.
	defaultModule = "github.com/" + serviceName

	err := huh.NewForm(
		// Group 1: Basic settings
		huh.NewGroup(
			huh.NewNote().
				Title("🚀 Contract-to-Cash Service Setup").
				Description("Let's configure your new service."),

			huh.NewInput().
				Title("Go module path").
				Placeholder(defaultModule).
				Validate(func(s string) error {
					// Empty is allowed: it defaults to github.com/<service-name>
					// after the form completes.
					if s == "" {
						return nil
					}
					return scaffold.ValidateModulePath(s)
				}).
				Value(&a.ModulePath),

			huh.NewInput().
				Title("HTTP server port").
				Placeholder("8080").
				Validate(func(s string) error {
					// Empty is allowed: it defaults to 8080 after the form
					// completes. Otherwise validate inline so a typo is caught
					// here instead of discarding every answer at the end.
					if s == "" {
						return nil
					}
					return scaffold.ValidatePort(s)
				}).
				Value(&a.Port),

			huh.NewInput().
				Title("Local path to a contract-to-cash/core checkout").
				Description("Optional: only for developing against a local core checkout (adds a go.mod replace directive). Pre-filled from --core-path / C2C_CORE_PATH when set; clear it to use the published module.").
				Placeholder("/path/to/core").
				Validate(func(s string) error {
					// Empty means "use the published module". A non-empty path
					// is validated inline (must be a core checkout with go.mod).
					if s == "" {
						return nil
					}
					_, err := scaffold.ResolveCorePath(s)
					return err
				}).
				Value(&a.CorePath),

			huh.NewSelect[string]().
				Title("Currency for generated code").
				Options(currencyOptions()...).
				Value(&a.Currency),
		),

		// Group 2: Contract types
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which contract types will you support?").
				Options(
					huh.NewOption("Subscription (recurring billing)", "subscription"),
					huh.NewOption("Usage-based (metered billing)", "usage-based"),
					huh.NewOption("One-time (single charge)", "one-time"),
				).
				Value(&a.ContractTypes),
		),

		// Group 3: Billing cycles
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which billing cycles will you use?").
				Description("Documentation only: recorded in the generated README, not wired into code generation.").
				Options(
					huh.NewOption("Monthly", "monthly"),
					huh.NewOption("Yearly", "yearly"),
					huh.NewOption("Weekly", "weekly"),
					huh.NewOption("Daily", "daily"),
				).
				Value(&a.BillingCycles),
		),

		// Group 4: Pricing models
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which pricing models will you use?").
				Description("Documentation only: recorded in the generated README, not wired into code generation.").
				Options(
					huh.NewOption("Flat price (fixed amount)", "flat"),
					huh.NewOption("Usage-based (per-unit pricing)", "usage"),
					huh.NewOption("Tiered - graduated (each tier at its own rate)", "tiered-graduated"),
					huh.NewOption("Tiered - volume (single rate for all units)", "tiered-volume"),
				).
				Value(&a.PricingModels),
		),

		// Group 5: Plugins
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which plugins do you want to include?").
				Description("You can add more later with 'c2c add plugin'.").
				Options(buildPluginOptions()...).
				Value(&a.Plugins),
		),

		// Group 6: Docker
		huh.NewGroup(
			huh.NewConfirm().
				Title("Include Dockerfile?").
				Value(&a.WithDocker),
		),
	).WithTheme(huh.ThemeCharm()).Run()

	if err != nil {
		return nil, err
	}

	// Apply defaults for empty values
	if a.ModulePath == "" {
		a.ModulePath = defaultModule
	}
	if a.Port == "" {
		a.Port = "8080"
	}

	return a, nil
}

// currencyOptions builds select options from the currencies supported by
// core's shared package.
func currencyOptions() []huh.Option[string] {
	opts := make([]huh.Option[string], len(scaffold.SupportedCurrencies))
	for i, c := range scaffold.SupportedCurrencies {
		opts[i] = huh.NewOption(c, c)
	}
	return opts
}

func buildPluginOptions() []huh.Option[string] {
	type pluginChoice struct {
		label string
		value string
	}
	choices := []pluginChoice{
		{"Tax calculation (Japanese consumption tax)", "tax"},
		{"Discount / Coupon", "discount"},
		{"Contract lifecycle (provisioning on activate/suspend/cancel)", "contract-lifecycle"},
		{"Payment hooks (before/after charge, failure handling)", "payment-hooks"},
		{"Metrics (invoice issued, payment processed events)", "metrics"},
		{"Invoice lifecycle (before/after calculation)", "invoice-lifecycle"},
		{"Credit note handling", "credit-notes"},
	}
	opts := make([]huh.Option[string], len(choices))
	for i, c := range choices {
		opts[i] = huh.NewOption(c.label, c.value)
	}
	return opts
}

// PluginAddAnswers holds answers from the interactive add plugin wizard.
type PluginAddAnswers struct {
	Name  string
	Hooks []string
}

// RunAddPluginWizard runs interactive prompts for adding a plugin.
func RunAddPluginWizard(name string) (*PluginAddAnswers, error) {
	a := &PluginAddAnswers{Name: name}

	hookOpts := make([]huh.Option[string], len(scaffold.AllHooks))
	for i, h := range scaffold.AllHooks {
		hookOpts[i] = huh.NewOption(h.InterfaceName+" ("+h.Name+")", h.Name)
	}

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which hooks should this plugin implement?").
				Options(hookOpts...).
				Validate(func(v []string) error {
					if len(v) == 0 {
						return huh.ValidateNotEmpty()("")
					}
					return nil
				}).
				Value(&a.Hooks),
		),
	).WithTheme(huh.ThemeCharm()).Run()

	if err != nil {
		return nil, err
	}
	return a, nil
}

// paymentMethodOptions builds the gateway wizard select options from the
// canonical scaffold.SupportedPaymentMethods list, so the wizard choices and
// the --methods flag validation share one source of truth.
func paymentMethodOptions() []huh.Option[string] {
	labels := map[string]string{
		"credit_card":       "Credit Card",
		"debit_card":        "Debit Card",
		"bank_transfer":     "Bank Transfer",
		"convenience_store": "Convenience Store",
		"qr_code":           "QR Code",
		"carrier":           "Carrier",
	}
	opts := make([]huh.Option[string], len(scaffold.SupportedPaymentMethods))
	for i, m := range scaffold.SupportedPaymentMethods {
		label := labels[m]
		if label == "" {
			label = m
		}
		opts[i] = huh.NewOption(label, m)
	}
	return opts
}

// GatewayAddAnswers holds answers from the interactive add gateway wizard.
type GatewayAddAnswers struct {
	Name    string
	Methods []string
}

// RunAddGatewayWizard runs interactive prompts for adding a gateway.
func RunAddGatewayWizard(name string) (*GatewayAddAnswers, error) {
	a := &GatewayAddAnswers{Name: name}

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which payment methods will this gateway support?").
				// Values must match core's port.PaymentMethodType constants and
				// stay in sync with the --methods flag allow list.
				Options(paymentMethodOptions()...).
				Value(&a.Methods),
		),
	).WithTheme(huh.ThemeCharm()).Run()

	if err != nil {
		return nil, err
	}
	return a, nil
}
