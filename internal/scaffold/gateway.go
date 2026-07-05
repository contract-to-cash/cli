package scaffold

import (
	"fmt"
	"path/filepath"
)

// SupportedPaymentMethods lists the payment method identifiers accepted by
// generated gateways. They mirror the subset of core's port.PaymentMethodType
// constants offered by the interactive gateway wizard. Both the wizard options
// and the --methods flag validation are derived from this single list so they
// cannot drift apart.
var SupportedPaymentMethods = []string{
	"credit_card",
	"debit_card",
	"bank_transfer",
	"convenience_store",
	"qr_code",
	"carrier",
}

// IsSupportedPaymentMethod reports whether m is a recognized payment method.
func IsSupportedPaymentMethod(m string) bool {
	for _, v := range SupportedPaymentMethods {
		if v == m {
			return true
		}
	}
	return false
}

// GatewayData holds template data for the add gateway command.
type GatewayData struct {
	Name    string
	Methods []string
}

// AddGateway scaffolds a new payment gateway adapter.
func AddGateway(projectDir string, name string, methods []string) error {
	data := &GatewayData{
		Name:    name,
		Methods: methods,
	}

	infraDir := filepath.Join(projectDir, "internal", "infrastructure")

	files := []struct {
		tmpl   string
		output string
	}{
		{"templates/gateway/gateway.go.tmpl", filepath.Join(infraDir, "gateway_"+name+".go")},
		{"templates/gateway/gateway_test.go.tmpl", filepath.Join(infraDir, "gateway_"+name+"_test.go")},
	}

	for _, f := range files {
		if err := RenderAndWrite(f.tmpl, f.output, data, false); err != nil {
			return fmt.Errorf("scaffold gateway %s: %w", f.output, err)
		}
		rel, _ := filepath.Rel(projectDir, f.output)
		fmt.Printf("  created %s\n", rel)
	}
	return nil
}
