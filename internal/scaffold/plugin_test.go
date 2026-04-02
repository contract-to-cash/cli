package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddPlugin_Discount(t *testing.T) {
	dir := t.TempDir()

	if err := AddPlugin(dir, "discount", []string{"discount"}); err != nil {
		t.Fatalf("AddPlugin returned error: %v", err)
	}

	expectedFiles := []string{
		"internal/plugin/discount.go",
		"internal/plugin/discount_test.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	parseGoFilesInDir(t, dir)
}

func TestAddPlugin_MultipleHooks(t *testing.T) {
	dir := t.TempDir()

	hooks := []string{"contract-activate", "contract-suspend", "contract-resume", "contract-cancel"}
	if err := AddPlugin(dir, "lifecycle", hooks); err != nil {
		t.Fatalf("AddPlugin returned error: %v", err)
	}

	expectedFiles := []string{
		"internal/plugin/lifecycle.go",
		"internal/plugin/lifecycle_test.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	parseGoFilesInDir(t, dir)
}

func TestAddPlugin_UnknownHook(t *testing.T) {
	dir := t.TempDir()

	err := AddPlugin(dir, "bad", []string{"nonexistent-hook"})
	if err == nil {
		t.Fatal("expected error for unknown hook, got nil")
	}
}
