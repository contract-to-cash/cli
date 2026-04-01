package scaffold

// HookMeta describes a plugin hook interface.
type HookMeta struct {
	Name          string // CLI name, e.g. "discount"
	InterfaceName string // Go interface, e.g. "DiscountHook"
	Methods       []HookMethod
}

// HookMethod describes a single method on a hook interface.
type HookMethod struct {
	Name      string
	Signature string // Full method signature (without receiver)
}

// AllHooks is the registry of all known hooks from contract-to-cash/core.
var AllHooks = []HookMeta{
	{
		Name: "discount", InterfaceName: "DiscountHook",
		Methods: []HookMethod{
			{"CalculateDiscount", "CalculateDiscount(ctx *plugin.Context, items []plugin.LineItemForDiscount) ([]plugin.DiscountResult, error)"},
		},
	},
	{
		Name: "tax", InterfaceName: "TaxHook",
		Methods: []HookMethod{
			{"CalculateTax", "CalculateTax(ctx *plugin.Context, items []plugin.LineItemForTax) ([]plugin.TaxResult, error)"},
		},
	},
	{
		Name: "invoice-lifecycle", InterfaceName: "InvoiceLifecycleHook",
		Methods: []HookMethod{
			{"BeforeCalculation", "BeforeCalculation(ctx *plugin.Context, contractID string) error"},
			{"AfterCalculation", "AfterCalculation(ctx *plugin.Context, invoice *plugin.InvoiceData) error"},
		},
	},
	{
		Name: "contract-create", InterfaceName: "OnContractCreateHook",
		Methods: []HookMethod{
			{"OnContractCreate", "OnContractCreate(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-activate", InterfaceName: "OnContractActivateHook",
		Methods: []HookMethod{
			{"OnContractActivate", "OnContractActivate(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-suspend", InterfaceName: "OnContractSuspendHook",
		Methods: []HookMethod{
			{"OnContractSuspend", "OnContractSuspend(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-resume", InterfaceName: "OnContractResumeHook",
		Methods: []HookMethod{
			{"OnContractResume", "OnContractResume(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-cancel", InterfaceName: "OnContractCancelHook",
		Methods: []HookMethod{
			{"OnContractCancel", "OnContractCancel(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-renew", InterfaceName: "OnContractRenewHook",
		Methods: []HookMethod{
			{"OnContractRenew", "OnContractRenew(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "contract-trial-end", InterfaceName: "OnContractTrialEndHook",
		Methods: []HookMethod{
			{"OnContractTrialEnd", "OnContractTrialEnd(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "before-charge", InterfaceName: "BeforeChargeHook",
		Methods: []HookMethod{
			{"BeforeCharge", "BeforeCharge(ctx *plugin.Context, req *plugin.ChargeRequest) error"},
		},
	},
	{
		Name: "after-charge", InterfaceName: "AfterChargeHook",
		Methods: []HookMethod{
			{"AfterCharge", "AfterCharge(ctx *plugin.Context, result *plugin.ChargeResult) error"},
		},
	},
	{
		Name: "payment-failed", InterfaceName: "OnPaymentFailedHook",
		Methods: []HookMethod{
			{"OnPaymentFailed", "OnPaymentFailed(ctx *plugin.Context, failure *plugin.PaymentFailure) error"},
		},
	},
	{
		Name: "refund", InterfaceName: "OnRefundHook",
		Methods: []HookMethod{
			{"OnRefund", "OnRefund(ctx *plugin.Context, refund *plugin.RefundData) error"},
		},
	},
	{
		Name: "contract-change", InterfaceName: "OnContractChangeHook",
		Methods: []HookMethod{
			{"OnContractChange", "OnContractChange(ctx *plugin.Context, aggregate *contract.ContractAggregate) error"},
		},
	},
	{
		Name: "invoice-issued", InterfaceName: "OnInvoiceIssuedHook",
		Methods: []HookMethod{
			{"OnInvoiceIssued", "OnInvoiceIssued(ctx *plugin.Context, invoice *plugin.InvoiceData) error"},
		},
	},
	{
		Name: "payment-processed", InterfaceName: "OnPaymentProcessedHook",
		Methods: []HookMethod{
			{"OnPaymentProcessed", "OnPaymentProcessed(ctx *plugin.Context, payment *plugin.PaymentData) error"},
		},
	},
	{
		Name: "invoice-generation", InterfaceName: "InvoiceGenerationHook",
		Methods: []HookMethod{
			{"OnInvoiceGeneration", "OnInvoiceGeneration(ctx *plugin.Context, invoice *plugin.InvoiceData) error"},
		},
	},
	{
		Name: "credit-note-issued", InterfaceName: "OnCreditNoteIssuedHook",
		Methods: []HookMethod{
			{"OnCreditNoteIssued", "OnCreditNoteIssued(ctx *plugin.Context, creditNote *plugin.CreditNoteData) error"},
		},
	},
	{
		Name: "invoice-revised", InterfaceName: "OnInvoiceRevisedHook",
		Methods: []HookMethod{
			{"OnInvoiceRevised", "OnInvoiceRevised(ctx *plugin.Context, revision *plugin.InvoiceRevisionData) error"},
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
