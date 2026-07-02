package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeCurrency(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "JPY", false}, // empty falls back to the default
		{"JPY", "JPY", false},
		{"usd", "USD", false}, // case-insensitive
		{" eur ", "EUR", false},
		{"GBP", "", true}, // not a shared.Currency constant in core
		{"yen", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizeCurrency(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("NormalizeCurrency(%q) = %q, want error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("NormalizeCurrency(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("NormalizeCurrency(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// readGeneratedPlugin generates a plugin and returns the source of <name>.go.
func readGeneratedPlugin(t *testing.T, name string, hooks []string, opts ...PluginOption) string {
	t.Helper()
	dir := t.TempDir()
	if err := AddPlugin(dir, name, hooks, opts...); err != nil {
		t.Fatalf("AddPlugin returned error: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "internal", "plugin", name+".go"))
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

// TestAddPlugin_CurrencyDefaultsToJPY guards backward compatibility: without an
// explicit currency, money-returning stubs use shared.CurrencyJPY.
func TestAddPlugin_CurrencyDefaultsToJPY(t *testing.T) {
	got := readGeneratedPlugin(t, "discount", []string{"discount"})
	if !strings.Contains(got, "shared.Zero(shared.CurrencyJPY)") {
		t.Errorf("expected shared.Zero(shared.CurrencyJPY) in generated plugin; got:\n%s", got)
	}
}

// TestAddPlugin_CurrencyOption verifies WithPluginCurrency threads the currency
// into money-returning hook stubs.
func TestAddPlugin_CurrencyOption(t *testing.T) {
	got := readGeneratedPlugin(t, "discount", []string{"discount", "tax"}, WithPluginCurrency("usd"))
	if !strings.Contains(got, "shared.Zero(shared.CurrencyUSD)") {
		t.Errorf("expected shared.Zero(shared.CurrencyUSD) in generated plugin; got:\n%s", got)
	}
	if strings.Contains(got, "CurrencyJPY") {
		t.Errorf("generated plugin should not reference CurrencyJPY when USD was requested; got:\n%s", got)
	}
}

// TestAddPlugin_InvalidCurrency verifies unsupported currencies are rejected
// before any file is written.
func TestAddPlugin_InvalidCurrency(t *testing.T) {
	dir := t.TempDir()
	err := AddPlugin(dir, "discount", []string{"discount"}, WithPluginCurrency("GBP"))
	if err == nil {
		t.Fatal("expected error for unsupported currency, got nil")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "internal", "plugin", "discount.go")); !os.IsNotExist(statErr) {
		t.Error("no plugin file should be written when the currency is invalid")
	}
}

// TestInit_CurrencyPropagatesToPlugins verifies InitData.Currency reaches the
// plugins generated as part of init.
func TestInit_CurrencyPropagatesToPlugins(t *testing.T) {
	dir := t.TempDir()
	data := &InitData{
		ServiceName:   "cur-svc",
		ModulePath:    "github.com/test/cur-svc",
		CoreModule:    "github.com/contract-to-cash/core",
		CoreVersion:   "v0.1.0",
		Currency:      "EUR",
		Port:          "8080",
		ContractTypes: []string{"subscription"},
		PricingModels: []string{"flat"},
		Plugins:       []string{"tax"},
	}
	if err := Init(dir, data); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "internal", "plugin", "tax.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "shared.Zero(shared.CurrencyEUR)") {
		t.Errorf("expected shared.Zero(shared.CurrencyEUR) in init-generated plugin; got:\n%s", src)
	}
}
