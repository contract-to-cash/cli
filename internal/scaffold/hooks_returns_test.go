package scaffold

import "testing"

func TestHookMethod_ReturnsMoney(t *testing.T) {
	cases := []struct {
		name string
		sig  string
		want bool
	}{
		{"discount", "CalculateDiscount(ctx *plugin.CalculationContext) (shared.Money, error)", true},
		{"tax", "CalculateTax(ctx *plugin.CalculationContext) (shared.Money, error)", true},
		// shared.Money appears only as a parameter, not a result.
		{"before-charge", "BeforeCharge(ctx *plugin.PaymentContext, amount shared.Money) error", false},
		{"refund", "OnRefund(ctx *plugin.PaymentContext, refundAmount shared.Money) error", false},
		{"error-only", "AfterCharge(ctx *plugin.PaymentContext) error", false},
		{"lifecycle", "AfterCalculation(ctx *plugin.CalculationContext, inv *invoice.Invoice) error", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := HookMethod{Name: tc.name, Signature: tc.sig}
			if got := m.ReturnsMoney(); got != tc.want {
				t.Errorf("ReturnsMoney(%q) = %v, want %v", tc.sig, got, tc.want)
			}
		})
	}
}
