package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddRepository(t *testing.T) {
	dir := t.TempDir()

	if err := AddRepository(dir, "order"); err != nil {
		t.Fatalf("AddRepository returned error: %v", err)
	}

	expectedFiles := []string{
		"internal/infrastructure/order_repository.go",
		"internal/infrastructure/order_repository_test.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	parseGoFilesInDir(t, dir)
}

func TestAddRepository_DifferentEntity(t *testing.T) {
	dir := t.TempDir()

	if err := AddRepository(dir, "customer"); err != nil {
		t.Fatalf("AddRepository returned error: %v", err)
	}

	expectedFiles := []string{
		"internal/infrastructure/customer_repository.go",
		"internal/infrastructure/customer_repository_test.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	parseGoFilesInDir(t, dir)
}
