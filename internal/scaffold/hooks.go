package scaffold

import "strings"

// HookMeta describes a plugin hook interface.
type HookMeta struct {
	Name          string   // CLI name, e.g. "discount"
	InterfaceName string   // Go interface, e.g. "DiscountHook"
	ImportGroups  []string // additional import groups: "contract", "invoice", "payment", "shared"
	Methods       []HookMethod
	// FiredBy records who invokes the hook, per core plugin-system.md §5.3.
	// "core" (default when empty): the core fires it automatically once the
	// plugin is registered. "integrator": the generated service must fire it
	// itself after the corresponding contract state transition. "adapter": an
	// invoice-generation adapter fires it. Non-"core" hooks compile and register
	// but stay dead code unless the integrator wires the firing loop, so the
	// generated stubs surface a prominent NOTE for them.
	FiredBy string
}

// HookMethod describes a single method on a hook interface.
type HookMethod struct {
	Name      string
	Signature string // Full method signature (without receiver)
}

// ReturnsMoney reports whether the method's result list contains shared.Money.
// It inspects only the return clause, so a shared.Money *parameter* (as on
// BeforeCharge or OnRefund, which return only error) is not mistaken for a
// shared.Money result.
func (m HookMethod) ReturnsMoney() bool {
	return strings.Contains(returnClause(m.Signature), "shared.Money")
}

// returnClause returns the portion of a method signature after the parameter
// list, i.e. its result types. For "Foo(a, b) (X, error)" it returns
// " (X, error)"; for "Foo(a) error" it returns " error".
func returnClause(sig string) string {
	start := strings.IndexByte(sig, '(')
	if start < 0 {
		return ""
	}
	depth := 0
	for i := start; i < len(sig); i++ {
		switch sig[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return sig[i+1:]
			}
		}
	}
	return ""
}

// AllHooks is the registry of all known hooks from contract-to-cash/core.
// Signatures are taken directly from the core source.
var AllHooks = []HookMeta{
	// --- Billing hooks (use *plugin.CalculationContext) ---
	{
		Name: "discount", InterfaceName: "DiscountHook",
		ImportGroups: []string{"shared"},
		Methods: []HookMethod{
			{"CalculateDiscount", "CalculateDiscount(ctx *plugin.CalculationContext) (shared.Money, error)"},
		},
	},
	{
		Name: "tax", InterfaceName: "TaxHook",
		ImportGroups: []string{"shared"},
		Methods: []HookMethod{
			{"CalculateTax", "CalculateTax(ctx *plugin.CalculationContext) (shared.Money, error)"},
		},
	},
	{
		Name: "invoice-lifecycle", InterfaceName: "InvoiceLifecycleHook",
		ImportGroups: []string{"invoice"},
		Methods: []HookMethod{
			{"BeforeCalculation", "BeforeCalculation(ctx *plugin.CalculationContext) error"},
			{"AfterCalculation", "AfterCalculation(ctx *plugin.CalculationContext, inv *invoice.Invoice) error"},
		},
	},

	// --- Contract lifecycle hooks (use *plugin.Context) ---
	{
		Name: "contract-create", InterfaceName: "OnContractCreateHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractCreate", "OnContractCreate(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-activate", InterfaceName: "OnContractActivateHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractActivate", "OnContractActivate(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-suspend", InterfaceName: "OnContractSuspendHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractSuspend", "OnContractSuspend(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-resume", InterfaceName: "OnContractResumeHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractResume", "OnContractResume(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-cancel", InterfaceName: "OnContractCancelHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractCancel", "OnContractCancel(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-cancel-scheduled", InterfaceName: "OnContractCancelScheduledHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractCancelScheduled", "OnContractCancelScheduled(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-cancel-unscheduled", InterfaceName: "OnContractCancelUnscheduledHook",
		ImportGroups: []string{"contract"}, FiredBy: "integrator",
		Methods: []HookMethod{
			{"OnContractCancelUnscheduled", "OnContractCancelUnscheduled(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-renew", InterfaceName: "OnContractRenewHook",
		ImportGroups: []string{"contract"},
		Methods: []HookMethod{
			{"OnContractRenew", "OnContractRenew(ctx *plugin.Context, c *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-trial-end", InterfaceName: "OnContractTrialEndHook",
		ImportGroups: []string{"contract"},
		Methods: []HookMethod{
			{"OnContractTrialEnd", "OnContractTrialEnd(ctx *plugin.Context, c *contract.ContractAggregate, converted bool) error"},
		},
	},

	// --- Payment hooks (use *plugin.PaymentContext) ---
	{
		Name: "before-charge", InterfaceName: "BeforeChargeHook",
		ImportGroups: []string{"shared"},
		Methods: []HookMethod{
			{"BeforeCharge", "BeforeCharge(ctx *plugin.PaymentContext, amount shared.Money) error"},
		},
	},
	{
		Name: "after-charge", InterfaceName: "AfterChargeHook",
		Methods: []HookMethod{
			{"AfterCharge", "AfterCharge(ctx *plugin.PaymentContext) error"},
		},
	},
	{
		Name: "payment-failed", InterfaceName: "OnPaymentFailedHook",
		Methods: []HookMethod{
			{"OnPaymentFailed", "OnPaymentFailed(ctx *plugin.PaymentContext, err error) error"},
		},
	},
	{
		Name: "refund", InterfaceName: "OnRefundHook",
		ImportGroups: []string{"shared"},
		Methods: []HookMethod{
			{"OnRefund", "OnRefund(ctx *plugin.PaymentContext, refundAmount shared.Money) error"},
		},
	},
	{
		Name: "compensation-executed", InterfaceName: "OnCompensationExecutedHook",
		Methods: []HookMethod{
			{"OnCompensationExecuted", "OnCompensationExecuted(ctx *plugin.PaymentContext, result plugin.CompensationResult) error"},
		},
	},

	// --- Metrics hooks (use *plugin.Context) ---
	{
		Name: "contract-change", InterfaceName: "OnContractChangeHook",
		Methods: []HookMethod{
			{"OnContractChange", "OnContractChange(ctx *plugin.Context, event plugin.ContractChangeEvent) error"},
		},
	},
	{
		Name: "invoice-issued", InterfaceName: "OnInvoiceIssuedHook",
		ImportGroups: []string{"invoice"},
		Methods: []HookMethod{
			{"OnInvoiceIssued", "OnInvoiceIssued(ctx *plugin.Context, inv *invoice.Invoice) error"},
		},
	},
	{
		Name: "payment-processed", InterfaceName: "OnPaymentProcessedHook",
		ImportGroups: []string{"payment"},
		Methods: []HookMethod{
			{"OnPaymentProcessed", "OnPaymentProcessed(ctx *plugin.Context, pmt *payment.Payment) error"},
		},
	},

	// --- Invoice generation hook ---
	{
		Name: "invoice-generation", InterfaceName: "InvoiceGenerationHook",
		ImportGroups: []string{"invoice"}, FiredBy: "adapter",
		Methods: []HookMethod{
			{"BuildDocument", "BuildDocument(ctx *plugin.Context, inv *invoice.Invoice, doc *plugin.InvoiceDocument) error"},
			{"AfterRender", "AfterRender(ctx *plugin.Context, doc *plugin.InvoiceDocument, rendered []byte) error"},
			{"AfterDelivery", "AfterDelivery(ctx *plugin.Context, doc *plugin.InvoiceDocument, result *plugin.DeliveryResult) error"},
		},
	},

	// --- Credit note hooks ---
	{
		Name: "credit-note-issued", InterfaceName: "OnCreditNoteIssuedHook",
		ImportGroups: []string{"invoice"},
		Methods: []HookMethod{
			{"OnCreditNoteIssued", "OnCreditNoteIssued(ctx *plugin.Context, creditNote *invoice.CreditNote) error"},
		},
	},
	{
		Name: "invoice-revised", InterfaceName: "OnInvoiceRevisedHook",
		ImportGroups: []string{"invoice"},
		Methods: []HookMethod{
			{"OnInvoiceRevised", "OnInvoiceRevised(ctx *plugin.Context, original *invoice.Invoice, replacement *invoice.Invoice) error"},
		},
	},
}

// HookByName finds a hook by its CLI name.
func HookByName(name string) *HookMeta {
	for i := range AllHooks {
		if AllHooks[i].Name == name {
			return &AllHooks[i]
		}
	}
	return nil
}

// HookNames returns all valid hook names.
func HookNames() []string {
	names := make([]string, len(AllHooks))
	for i, h := range AllHooks {
		names[i] = h.Name
	}
	return names
}
