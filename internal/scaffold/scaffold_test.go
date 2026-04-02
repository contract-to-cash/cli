package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFile_CreatesFileAndDirs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "dir", "test.txt")
	content := []byte("hello world")

	if err := WriteFile(path, content, false); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back failed: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("content = %q, want %q", got, content)
	}
}

func TestWriteFile_RefusesOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.txt")

	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := WriteFile(path, []byte("new content"), false)
	if err == nil {
		t.Fatal("expected error when overwriting without force")
	}
	if !strings.Contains(err.Error(), "file already exists") {
		t.Errorf("error = %q, want it to contain 'file already exists'", err)
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Errorf("error = %q, want it to contain '--force'", err)
	}

	// Verify original content is preserved.
	got, _ := os.ReadFile(path)
	if string(got) != "original" {
		t.Errorf("file content changed to %q, should remain 'original'", got)
	}
}

func TestWriteFile_OverwritesWithForce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.txt")

	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	newContent := []byte("overwritten")
	if err := WriteFile(path, newContent, true); err != nil {
		t.Fatalf("WriteFile with force failed: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "overwritten" {
		t.Errorf("content = %q, want %q", got, "overwritten")
	}
}

func TestParseGoMod_Valid(t *testing.T) {
	dir := t.TempDir()
	gomod := `module github.com/example/billing-service

go 1.22.0

require (
	github.com/contract-to-cash/core v0.5.0
	github.com/spf13/cobra v1.8.0
)
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := ParseGoMod(dir)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}

	if info.ModulePath != "github.com/example/billing-service" {
		t.Errorf("ModulePath = %q, want %q", info.ModulePath, "github.com/example/billing-service")
	}
	if info.CoreModule != "github.com/contract-to-cash/core" {
		t.Errorf("CoreModule = %q, want %q", info.CoreModule, "github.com/contract-to-cash/core")
	}
}

func TestParseGoMod_ContractBillingCore(t *testing.T) {
	dir := t.TempDir()
	gomod := `module github.com/example/svc

go 1.22.0

require (
	github.com/foo/Contract-Billing-Core v1.0.0
)
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := ParseGoMod(dir)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}

	if info.CoreModule != "github.com/foo/Contract-Billing-Core" {
		t.Errorf("CoreModule = %q, want %q", info.CoreModule, "github.com/foo/Contract-Billing-Core")
	}
}

func TestParseGoMod_MissingFile(t *testing.T) {
	dir := t.TempDir()

	_, err := ParseGoMod(dir)
	if err == nil {
		t.Fatal("expected error for missing go.mod")
	}
}

func TestRender_GitignoreTemplate(t *testing.T) {
	data := struct {
		ServiceName string
	}{
		ServiceName: "billing-api",
	}

	out, err := Render("templates/init/gitignore.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	result := string(out)
	if !strings.Contains(result, "billing-api") {
		t.Errorf("rendered output should contain ServiceName 'billing-api', got:\n%s", result)
	}
	if !strings.Contains(result, ".DS_Store") {
		t.Errorf("rendered output should contain '.DS_Store', got:\n%s", result)
	}
}

func TestRender_InvalidTemplate(t *testing.T) {
	_, err := Render("templates/nonexistent.tmpl", nil)
	if err == nil {
		t.Fatal("expected error for nonexistent template")
	}
}

func TestRenderAndWrite(t *testing.T) {
	dir := t.TempDir()
	outputPath := filepath.Join(dir, ".gitignore")

	data := struct {
		ServiceName string
	}{
		ServiceName: "my-service",
	}

	if err := RenderAndWrite("templates/init/gitignore.tmpl", outputPath, data, false); err != nil {
		t.Fatalf("RenderAndWrite failed: %v", err)
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "my-service") {
		t.Errorf("output should contain 'my-service', got:\n%s", got)
	}

	// Second call without force should fail.
	err = RenderAndWrite("templates/init/gitignore.tmpl", outputPath, data, false)
	if err == nil {
		t.Fatal("expected error on second call without force")
	}

	// With force should succeed.
	if err := RenderAndWrite("templates/init/gitignore.tmpl", outputPath, data, true); err != nil {
		t.Fatalf("RenderAndWrite with force failed: %v", err)
	}
}
