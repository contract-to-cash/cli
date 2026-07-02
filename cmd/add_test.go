package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddPluginCmd_HooksFlag(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "plugin", "my-discount", "--hooks", "discount, tax"); err != nil {
		t.Fatalf("add plugin returned error: %v", err)
	}

	src := mustReadFile(t, filepath.Join("internal", "plugin", "my-discount.go"))
	for _, want := range []string{
		"CalculateDiscount",
		"CalculateTax",
		"shared.Zero(shared.CurrencyJPY)", // default currency
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated plugin should contain %q; got:\n%s", want, src)
		}
	}
	if _, err := os.Stat(filepath.Join("internal", "plugin", "my-discount_test.go")); err != nil {
		t.Errorf("expected generated plugin test file: %v", err)
	}
}

func TestAddPluginCmd_CurrencyFlag(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "plugin", "my-tax", "--hooks", "tax", "--currency", "usd"); err != nil {
		t.Fatalf("add plugin returned error: %v", err)
	}
	src := mustReadFile(t, filepath.Join("internal", "plugin", "my-tax.go"))
	if !strings.Contains(src, "shared.Zero(shared.CurrencyUSD)") {
		t.Errorf("generated plugin should use CurrencyUSD; got:\n%s", src)
	}
}

func TestAddPluginCmd_InvalidCurrency(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "plugin", "my-tax", "--hooks", "tax", "--currency", "GBP"); err == nil {
		t.Fatal("expected error for unsupported currency")
	}
}

func TestAddPluginCmd_UnknownHook(t *testing.T) {
	t.Chdir(t.TempDir())

	err := runCLI(t, "add", "plugin", "my-plugin", "--hooks", "nonexistent-hook")
	if err == nil {
		t.Fatal("expected error for unknown hook")
	}
	if !strings.Contains(err.Error(), "nonexistent-hook") {
		t.Errorf("error should mention the unknown hook; got: %v", err)
	}
}

func TestAddPluginCmd_InvalidName(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "plugin", "My_Plugin", "--hooks", "tax"); err == nil {
		t.Fatal("expected error for invalid plugin name")
	}
}

func TestAddGatewayCmd_MethodsFlag(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "gateway", "acme", "--methods", "credit_card, bank_transfer, credit_card"); err != nil {
		t.Fatalf("add gateway returned error: %v", err)
	}

	src := mustReadFile(t, filepath.Join("internal", "infrastructure", "gateway_acme.go"))
	if !strings.Contains(src, "credit_card") || !strings.Contains(src, "bank_transfer") {
		t.Errorf("generated gateway should list the selected methods; got:\n%s", src)
	}
	// De-duplication: "credit_card" was passed twice.
	if n := strings.Count(src, `"credit_card"`); n != 1 {
		t.Errorf("credit_card should appear once in the methods list, got %d occurrences:\n%s", n, src)
	}
	if _, err := os.Stat(filepath.Join("internal", "infrastructure", "gateway_acme_test.go")); err != nil {
		t.Errorf("expected generated gateway test file: %v", err)
	}
}

func TestAddGatewayCmd_NoInteractiveDefaults(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "gateway", "acme", "--no-interactive"); err != nil {
		t.Fatalf("add gateway returned error: %v", err)
	}
	src := mustReadFile(t, filepath.Join("internal", "infrastructure", "gateway_acme.go"))
	if !strings.Contains(src, "credit_card") {
		t.Errorf("default gateway should support credit_card; got:\n%s", src)
	}
}

func TestAddGatewayCmd_EmptyMethods(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "gateway", "acme", "--methods", " , , "); err == nil {
		t.Fatal("expected error when all methods are empty")
	}
}

func TestAddGatewayCmd_InvalidName(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "gateway", "Acme!", "--no-interactive"); err == nil {
		t.Fatal("expected error for invalid gateway name")
	}
}

func TestAddRepositoryCmd(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "repository", "customer"); err != nil {
		t.Fatalf("add repository returned error: %v", err)
	}
	src := mustReadFile(t, filepath.Join("internal", "infrastructure", "customer_repository.go"))
	if !strings.Contains(src, "CustomerRepository") {
		t.Errorf("generated repository should define CustomerRepository; got:\n%s", src)
	}
	if _, err := os.Stat(filepath.Join("internal", "infrastructure", "customer_repository_test.go")); err != nil {
		t.Errorf("expected generated repository test file: %v", err)
	}
}

func TestAddRepositoryCmd_InvalidName(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "repository", "Customer"); err == nil {
		t.Fatal("expected error for invalid entity name")
	}
}

func TestAddRepositoryCmd_ExistingFile(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := runCLI(t, "add", "repository", "customer"); err != nil {
		t.Fatalf("first add repository returned error: %v", err)
	}
	if err := runCLI(t, "add", "repository", "customer"); err == nil {
		t.Fatal("expected error when the repository file already exists")
	}
}
