package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// readGenerated renders a project into a temp dir and returns the contents of
// the named generated file. It fails the test if Init errors or the file is
// missing.
func readGenerated(t *testing.T, data *InitData, rel string) string {
	t.Helper()
	dir := t.TempDir()
	if err := Init(dir, data); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatalf("reading %s: %v", rel, err)
	}
	return string(b)
}

func baseInitData(plugins []string) *InitData {
	return &InitData{
		ServiceName:   "wire-svc",
		ModulePath:    "example.com/wire",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "v0.1.0",
		Port:          "8080",
		ContractTypes: []string{"subscription"},
		PricingModels: []string{"flat"},
		Plugins:       plugins,
	}
}

// TestInit_RegistersSelectedPlugins is the regression test for issue #11 part 1:
// wizard-selected plugins must be registered in the generated infrastructure, not
// left as a generic TODO. It asserts real Register calls for the selected plugins
// and the absence of registration for unselected ones.
func TestInit_RegistersSelectedPlugins(t *testing.T) {
	setup := readGenerated(t, baseInitData([]string{"tax", "contract-lifecycle"}), "internal/infrastructure/setup.go")

	mustContain := []string{
		`pluginpkg "example.com/wire/internal/plugin"`,
		"registry.Register(pluginpkg.NewTaxPlugin())",
		"registry.Register(pluginpkg.NewLifecyclePlugin())",
		"registry.InitializeAll(context.Background(), nil)",
	}
	for _, s := range mustContain {
		if !strings.Contains(setup, s) {
			t.Errorf("setup.go missing expected registration snippet: %q", s)
		}
	}

	// Unselected plugin groups must not be registered.
	for _, s := range []string{"NewDiscountPlugin", "NewMetricsPlugin", "NewPaymentPlugin", "NewCreditNotesPlugin"} {
		if strings.Contains(setup, s) {
			t.Errorf("setup.go registered an unselected plugin: %q", s)
		}
	}
}

// TestInit_NoPlugins_NoRegistration ensures a project without selected plugins
// does not import the plugin package or emit Register calls (that would not
// compile: the internal/plugin package would be empty), but still guides the user.
func TestInit_NoPlugins_NoRegistration(t *testing.T) {
	setup := readGenerated(t, baseInitData(nil), "internal/infrastructure/setup.go")

	// The plugin package may only be referenced from commented examples, never
	// from active code (the internal/plugin package would be empty and not
	// compile). Reject any non-comment line that references it.
	for _, line := range strings.Split(setup, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.Contains(trimmed, "pluginpkg") || strings.Contains(trimmed, "registry.Register(") {
			t.Errorf("setup.go references the plugin package in active code with no plugins selected: %q", trimmed)
		}
	}
	if !strings.Contains(setup, "c2c add plugin") {
		t.Error("setup.go should guide the user to `c2c add plugin` when no plugins are selected")
	}
}

// TestInit_InfrastructureNamesPaymentAndIdempotency asserts the scaffold points
// at the core contracts it does not fully wire (issue #11 "also" section):
// service.NewPaymentService and inmemory.NewInMemoryIdempotencyStore.
func TestInit_InfrastructureNamesPaymentAndIdempotency(t *testing.T) {
	setup := readGenerated(t, baseInitData([]string{"tax"}), "internal/infrastructure/setup.go")
	for _, s := range []string{
		"inmemory.NewInMemoryIdempotencyStore",
		"service.NewPaymentService",
		"port.PaymentGateway",
	} {
		if !strings.Contains(setup, s) {
			t.Errorf("setup.go should name %q so the scaffold aligns with core contracts", s)
		}
	}
}

// TestInit_HandlerFiringGuidance asserts the generated handler stubs explain the
// integrator firing responsibility and sketch the fire loop (issue #11 part 2).
func TestInit_HandlerFiringGuidance(t *testing.T) {
	handler := readGenerated(t, baseInitData([]string{"contract-lifecycle"}), "internal/handler/handler.go")

	for _, s := range []string{
		"INTEGRATOR-fired",
		"GetOnContractActivateHooks()",
		"GetOnContractCancelHooks()",
		"plugin-system.md",
	} {
		if !strings.Contains(handler, s) {
			t.Errorf("handler.go should sketch the firing loop; missing %q", s)
		}
	}

	// The payment handler previously claimed "using PaymentService" while no
	// PaymentService is constructed. It must now name the constructor to build.
	if !strings.Contains(handler, "service.NewPaymentService") {
		t.Error("handler.go processPayment should name service.NewPaymentService")
	}
	if !strings.Contains(handler, "NewInMemoryIdempotencyStore") {
		t.Error("handler.go should mention the idempotency store required for contract creation")
	}
}

// TestPluginStub_FiringResponsibilityNotes asserts generated plugin stubs carry a
// per-method NOTE for integrator-fired and adapter-fired hooks, and reference the
// correct registry accessor, but do not add a spurious NOTE for core-fired hooks.
func TestPluginStub_FiringResponsibilityNotes(t *testing.T) {
	// Integrator-fired: contract lifecycle.
	dir := t.TempDir()
	if err := AddPlugin(dir, "lifecycle", []string{"contract-activate", "contract-cancel"}); err != nil {
		t.Fatalf("AddPlugin: %v", err)
	}
	lc, err := os.ReadFile(filepath.Join(dir, "internal", "plugin", "lifecycle.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"OnContractActivateHook is INTEGRATOR-fired",
		"registry.GetOnContractActivateHooks()",
		"registry.GetOnContractCancelHooks()",
	} {
		if !strings.Contains(string(lc), s) {
			t.Errorf("lifecycle.go missing integrator NOTE snippet: %q", s)
		}
	}

	// Adapter-fired: invoice generation.
	adir := t.TempDir()
	if err := AddPlugin(adir, "invgen", []string{"invoice-generation"}); err != nil {
		t.Fatalf("AddPlugin: %v", err)
	}
	ig, err := os.ReadFile(filepath.Join(adir, "internal", "plugin", "invgen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ig), "InvoiceGenerationHook is ADAPTER-fired") {
		t.Error("invgen.go should carry the ADAPTER-fired NOTE")
	}

	// Core-fired only: tax. No per-method "is INTEGRATOR-fired" / "ADAPTER-fired"
	// NOTE should be attached to its methods.
	tdir := t.TempDir()
	if err := AddPlugin(tdir, "tax", []string{"tax"}); err != nil {
		t.Fatalf("AddPlugin: %v", err)
	}
	tx, err := os.ReadFile(filepath.Join(tdir, "internal", "plugin", "tax.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(tx), "NOTE: TaxHook is") {
		t.Error("tax.go should not attach an integrator/adapter NOTE to a core-fired hook")
	}
}

// TestGeneratedPluginNames verifies the InitData helper the infrastructure
// template relies on: it maps selected groups to their generated plugin base
// names in selection order and skips groups that generate no plugin.
func TestGeneratedPluginNames(t *testing.T) {
	d := &InitData{Plugins: []string{"tax", "contract-lifecycle", "credit-notes"}}
	got := d.GeneratedPluginNames()
	want := []string{"tax", "lifecycle", "credit-notes"}
	if len(got) != len(want) {
		t.Fatalf("GeneratedPluginNames() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("GeneratedPluginNames()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
