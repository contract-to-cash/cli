package scaffold

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// parseGoFilesInDir walks dir and parses every .go file with go/parser.
// It returns an error on the first file that fails to parse.
func parseGoFilesInDir(t *testing.T, dir string) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}
		_, parseErr := parser.ParseFile(fset, path, nil, parser.AllErrors)
		if parseErr != nil {
			t.Errorf("invalid Go syntax in %s: %v", path, parseErr)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking directory %s: %v", dir, err)
	}
}

func TestInit_Minimal(t *testing.T) {
	dir := t.TempDir()
	data := &InitData{
		ServiceName:   "test-svc",
		ModulePath:    "github.com/test/test-svc",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "v0.1.0",
		Port:          "8080",
		ContractTypes: []string{"subscription"},
		BillingCycles: []string{"monthly"},
		PricingModels: []string{"flat"},
		Plugins:       nil,
		WithDocker:    false,
	}

	if err := Init(dir, data); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}

	// Expected files (no Dockerfile, no plugins)
	expectedFiles := []string{
		"go.mod",
		"main.go",
		"cmd/root.go",
		"cmd/serve.go",
		"internal/config/config.go",
		"internal/handler/handler.go",
		"internal/infrastructure/setup.go",
		"Makefile",
		".gitignore",
		"README.md",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	// Dockerfile should NOT exist
	if _, err := os.Stat(filepath.Join(dir, "Dockerfile")); !os.IsNotExist(err) {
		t.Error("Dockerfile should not exist when WithDocker=false")
	}

	// Parse all .go files for valid syntax
	parseGoFilesInDir(t, dir)

	// UsageRepo should NOT appear in infrastructure/setup.go
	content, err := os.ReadFile(filepath.Join(dir, "internal/infrastructure/setup.go"))
	if err != nil {
		t.Fatalf("reading setup.go: %v", err)
	}
	if strings.Contains(string(content), "UsageRepo") {
		t.Error("setup.go should not contain UsageRepo when usage-based is not selected")
	}
}

func TestInit_Full(t *testing.T) {
	dir := t.TempDir()
	data := &InitData{
		ServiceName:   "billing-svc",
		ModulePath:    "github.com/acme/billing-svc",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "v0.2.0",
		Port:          "9090",
		ContractTypes: []string{"subscription", "usage-based", "one-time"},
		BillingCycles: []string{"monthly", "yearly", "weekly", "daily"},
		PricingModels: []string{"flat", "usage", "tiered-graduated", "tiered-volume"},
		Plugins:       []string{"tax", "discount", "contract-lifecycle", "payment-hooks", "metrics", "invoice-lifecycle", "credit-notes"},
		WithDocker:    true,
	}

	if err := Init(dir, data); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}

	// All init files plus Dockerfile
	expectedFiles := []string{
		"go.mod",
		"main.go",
		"cmd/root.go",
		"cmd/serve.go",
		"internal/config/config.go",
		"internal/handler/handler.go",
		"internal/infrastructure/setup.go",
		"Makefile",
		"Dockerfile",
		".gitignore",
		"README.md",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	// Plugin files should exist
	pluginFiles := []string{
		"internal/plugin/tax.go",
		"internal/plugin/tax_test.go",
		"internal/plugin/discount.go",
		"internal/plugin/discount_test.go",
		"internal/plugin/lifecycle.go",
		"internal/plugin/lifecycle_test.go",
		"internal/plugin/payment.go",
		"internal/plugin/payment_test.go",
		"internal/plugin/metrics.go",
		"internal/plugin/metrics_test.go",
		"internal/plugin/invoice-lifecycle.go",
		"internal/plugin/invoice-lifecycle_test.go",
		"internal/plugin/credit-notes.go",
		"internal/plugin/credit-notes_test.go",
	}
	for _, f := range pluginFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected plugin file %s to exist", f)
		}
	}

	// Parse all .go files
	parseGoFilesInDir(t, dir)

	// UsageRepo SHOULD appear in infrastructure/setup.go
	content, err := os.ReadFile(filepath.Join(dir, "internal/infrastructure/setup.go"))
	if err != nil {
		t.Fatalf("reading setup.go: %v", err)
	}
	if !strings.Contains(string(content), "UsageRepo") {
		t.Error("setup.go should contain UsageRepo when usage-based is selected")
	}
}

func TestInit_UsageBasedOnly(t *testing.T) {
	dir := t.TempDir()
	data := &InitData{
		ServiceName:   "usage-svc",
		ModulePath:    "github.com/test/usage-svc",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "v0.1.0",
		Port:          "8080",
		ContractTypes: []string{"usage-based"},
		BillingCycles: []string{"monthly"},
		PricingModels: []string{"usage"},
		Plugins:       nil,
		WithDocker:    false,
	}

	if err := Init(dir, data); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}

	// Parse all .go files
	parseGoFilesInDir(t, dir)

	// UsageRepo SHOULD appear
	content, err := os.ReadFile(filepath.Join(dir, "internal/infrastructure/setup.go"))
	if err != nil {
		t.Fatalf("reading setup.go: %v", err)
	}
	if !strings.Contains(string(content), "UsageRepo") {
		t.Error("setup.go should contain UsageRepo when usage-based is selected")
	}
	if !strings.Contains(string(content), "usageRepo") {
		t.Error("setup.go should contain usageRepo variable when usage-based is selected")
	}
}
