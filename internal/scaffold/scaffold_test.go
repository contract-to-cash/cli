package scaffold

import (
	"errors"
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
	// The message must not reference a --force flag: none of the commands
	// implement one (issue #6).
	if strings.Contains(err.Error(), "--force") {
		t.Errorf("error = %q should not reference the nonexistent --force flag", err)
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

// TestParseGoMod_WithReplaceDirective guards that a go.mod generated with
// --core-path still reports the require line's module path as CoreModule. Such
// a go.mod mentions contract-to-cash/core three times (require, a comment, and
// the replace directive); the comment and replace lines must not overwrite the
// require's module path.
func TestParseGoMod_WithReplaceDirective(t *testing.T) {
	dir := t.TempDir()
	gomod := `module github.com/example/svc

go 1.25.8

require (
	github.com/contract-to-cash/core v0.1.0
	github.com/spf13/cobra v1.10.2
)

// contract-to-cash/core is resolved from a local checkout (c2c init --core-path).
// Remove this directive to use the published module instead.
replace github.com/contract-to-cash/core => "/opt/core check out"
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := ParseGoMod(dir)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}

	if info.ModulePath != "github.com/example/svc" {
		t.Errorf("ModulePath = %q, want %q", info.ModulePath, "github.com/example/svc")
	}
	if info.CoreModule != "github.com/contract-to-cash/core" {
		t.Errorf("CoreModule = %q, want %q", info.CoreModule, "github.com/contract-to-cash/core")
	}
}

// TestParseGoMod_SingleLineRequire covers the form `go mod tidy` emits when core
// is the only direct dependency (also the form used by the cmd test helper).
// The old substring/field parser misparsed this as CoreModule == "require".
func TestParseGoMod_SingleLineRequire(t *testing.T) {
	dir := t.TempDir()
	gomod := `module github.com/example/svc

go 1.25.8

require github.com/contract-to-cash/core v0.1.0
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := ParseGoMod(dir)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}
	if info.ModulePath != "github.com/example/svc" {
		t.Errorf("ModulePath = %q, want %q", info.ModulePath, "github.com/example/svc")
	}
	if info.CoreModule != "github.com/contract-to-cash/core" {
		t.Errorf("CoreModule = %q, want %q", info.CoreModule, "github.com/contract-to-cash/core")
	}
}

// TestParseGoMod_ReplaceOnly covers a go.mod that depends on core solely via a
// replace directive (local checkout) with no matching require line. A local
// replace of core must still count as depending on core.
func TestParseGoMod_ReplaceOnly(t *testing.T) {
	dir := t.TempDir()
	gomod := `module github.com/example/svc

go 1.25.8

replace github.com/contract-to-cash/core => ../core
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := ParseGoMod(dir)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}
	if info.ModulePath != "github.com/example/svc" {
		t.Errorf("ModulePath = %q, want %q", info.ModulePath, "github.com/example/svc")
	}
	if info.CoreModule != "github.com/contract-to-cash/core" {
		t.Errorf("CoreModule = %q, want %q", info.CoreModule, "github.com/contract-to-cash/core")
	}
}

// TestParseGoMod_FalsePositiveModulePath is the regression guard for issue #10:
// a project whose own module path merely contains the substring
// "contract-to-cash/core" but which does NOT depend on core must be reported as
// not depending on core (CoreModule empty), so `c2c add` rejects it.
func TestParseGoMod_FalsePositiveModulePath(t *testing.T) {
	dir := t.TempDir()
	gomod := `module github.com/acme/contract-to-cash/core-tools

go 1.25.8

require github.com/spf13/cobra v1.10.2
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := ParseGoMod(dir)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}
	if info.ModulePath != "github.com/acme/contract-to-cash/core-tools" {
		t.Errorf("ModulePath = %q, want %q", info.ModulePath, "github.com/acme/contract-to-cash/core-tools")
	}
	if info.CoreModule != "" {
		t.Errorf("CoreModule = %q, want empty (project does not depend on core)", info.CoreModule)
	}
}

func TestParseGoMod_MissingFile(t *testing.T) {
	dir := t.TempDir()

	_, err := ParseGoMod(dir)
	if err == nil {
		t.Fatal("expected error for missing go.mod")
	}
	// The missing-file case must surface as os.ErrNotExist so callers can
	// distinguish it from a read/parse failure.
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error should wrap os.ErrNotExist; got: %v", err)
	}
}

// TestParseGoMod_UnreadableFile covers an existing but unreadable go.mod: the
// error must propagate and must NOT be a not-exist error (so requireProject
// does not misreport it as "no go.mod").
func TestParseGoMod_UnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: file mode permission checks do not apply")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(path, []byte("module github.com/example/svc\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	_, err := ParseGoMod(dir)
	if err == nil {
		t.Fatal("expected error for unreadable go.mod")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Errorf("unreadable file must not be reported as not-exist; got: %v", err)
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
