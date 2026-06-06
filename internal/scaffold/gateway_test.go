package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddGateway(t *testing.T) {
	dir := t.TempDir()

	methods := []string{"credit_card", "bank_transfer"}
	if err := AddGateway(dir, "stripe", methods); err != nil {
		t.Fatalf("AddGateway returned error: %v", err)
	}

	expectedFiles := []string{
		"internal/infrastructure/gateway_stripe.go",
		"internal/infrastructure/gateway_stripe_test.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	parseGoFilesInDir(t, dir)
}

func TestAddGateway_SingleMethod(t *testing.T) {
	dir := t.TempDir()

	if err := AddGateway(dir, "paypal", []string{"credit_card"}); err != nil {
		t.Fatalf("AddGateway returned error: %v", err)
	}

	expectedFiles := []string{
		"internal/infrastructure/gateway_paypal.go",
		"internal/infrastructure/gateway_paypal_test.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	parseGoFilesInDir(t, dir)
}
