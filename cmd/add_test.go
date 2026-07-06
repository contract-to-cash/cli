package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddPluginCmd_HooksFlag(t *testing.T) {
	chdirProject(t)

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
	chdirProject(t)

	if err := runCLI(t, "add", "plugin", "my-tax", "--hooks", "tax", "--currency", "usd"); err != nil {
		t.Fatalf("add plugin returned error: %v", err)
	}
	src := mustReadFile(t, filepath.Join("internal", "plugin", "my-tax.go"))
	if !strings.Contains(src, "shared.Zero(shared.CurrencyUSD)") {
		t.Errorf("generated plugin should use CurrencyUSD; got:\n%s", src)
	}
}

func TestAddPluginCmd_InvalidCurrency(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "plugin", "my-tax", "--hooks", "tax", "--currency", "GBP"); err == nil {
		t.Fatal("expected error for unsupported currency")
	}
}

func TestAddPluginCmd_UnknownHook(t *testing.T) {
	chdirProject(t)

	err := runCLI(t, "add", "plugin", "my-plugin", "--hooks", "nonexistent-hook")
	if err == nil {
		t.Fatal("expected error for unknown hook")
	}
	if !strings.Contains(err.Error(), "nonexistent-hook") {
		t.Errorf("error should mention the unknown hook; got: %v", err)
	}
}

func TestAddPluginCmd_InvalidName(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "plugin", "My_Plugin", "--hooks", "tax"); err == nil {
		t.Fatal("expected error for invalid plugin name")
	}
}

// TestAddPluginCmd_HooksTrailingComma guards issue #12: a trailing comma (or any
// empty element) in --hooks must be dropped, not rejected as an unknown ""
// hook, matching add gateway's --methods handling.
func TestAddPluginCmd_HooksTrailingComma(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "plugin", "my-discount", "--hooks", "discount,"); err != nil {
		t.Fatalf("trailing comma in --hooks should be tolerated: %v", err)
	}
	if _, err := os.Stat(filepath.Join("internal", "plugin", "my-discount.go")); err != nil {
		t.Errorf("expected generated plugin: %v", err)
	}
}

// TestAddPluginCmd_NoInteractiveRequiresHooks guards issue #12: --no-interactive
// (added to mirror init / add gateway) must not launch the wizard; without
// --hooks there is no default hook set, so it errors clearly.
func TestAddPluginCmd_NoInteractiveRequiresHooks(t *testing.T) {
	chdirProject(t)

	err := runCLI(t, "add", "plugin", "my-plugin", "--no-interactive")
	if err == nil {
		t.Fatal("expected error: --no-interactive without --hooks")
	}
	if !strings.Contains(err.Error(), "hooks") {
		t.Errorf("error should mention hooks; got: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join("internal", "plugin")); statErr == nil {
		t.Error("no plugin should be scaffolded when hooks are missing")
	}
}

func TestAddPluginCmd_NoInteractiveWithHooks(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "plugin", "my-tax", "--no-interactive", "--hooks", "tax"); err != nil {
		t.Fatalf("--no-interactive with --hooks should work: %v", err)
	}
	if _, err := os.Stat(filepath.Join("internal", "plugin", "my-tax.go")); err != nil {
		t.Errorf("expected generated plugin: %v", err)
	}
}

func TestAddGatewayCmd_MethodsFlag(t *testing.T) {
	chdirProject(t)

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
	chdirProject(t)

	if err := runCLI(t, "add", "gateway", "acme", "--no-interactive"); err != nil {
		t.Fatalf("add gateway returned error: %v", err)
	}
	src := mustReadFile(t, filepath.Join("internal", "infrastructure", "gateway_acme.go"))
	if !strings.Contains(src, "credit_card") {
		t.Errorf("default gateway should support credit_card; got:\n%s", src)
	}
}

func TestAddGatewayCmd_EmptyMethods(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "gateway", "acme", "--methods", " , , "); err == nil {
		t.Fatal("expected error when all methods are empty")
	}
}

func TestAddGatewayCmd_InvalidName(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "gateway", "Acme!", "--no-interactive"); err == nil {
		t.Fatal("expected error for invalid gateway name")
	}
}

func TestAddRepositoryCmd(t *testing.T) {
	chdirProject(t)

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
	chdirProject(t)

	if err := runCLI(t, "add", "repository", "Customer"); err == nil {
		t.Fatal("expected error for invalid entity name")
	}
}

func TestAddRepositoryCmd_ExistingFile(t *testing.T) {
	chdirProject(t)

	if err := runCLI(t, "add", "repository", "customer"); err != nil {
		t.Fatalf("first add repository returned error: %v", err)
	}
	if err := runCLI(t, "add", "repository", "customer"); err == nil {
		t.Fatal("expected error when the repository file already exists")
	}
}

// TestAddCmd_RejectsNonProjectDir guards that `c2c add` refuses to scaffold in
// a directory with no go.mod (e.g. /tmp), instead of silently creating files.
func TestAddCmd_RejectsNonProjectDir(t *testing.T) {
	t.Chdir(t.TempDir()) // no go.mod

	cases := [][]string{
		{"add", "plugin", "my-plugin", "--hooks", "tax"},
		{"add", "gateway", "acme", "--methods", "credit_card"},
		{"add", "repository", "customer"},
	}
	for _, args := range cases {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			err := runCLI(t, args...)
			if err == nil {
				t.Fatalf("expected error running %v outside a project", args)
			}
			if !strings.Contains(err.Error(), "go.mod") {
				t.Errorf("error should mention the missing go.mod; got: %v", err)
			}
			// Nothing should have been scaffolded.
			if _, statErr := os.Stat(filepath.Join("internal")); statErr == nil {
				t.Error("no files should be created when the directory is not a project")
			}
		})
	}
}

// TestAddCmd_RejectsFalsePositiveProject guards issue #10: a project whose own
// module path merely contains the substring "contract-to-cash/core" but which
// does not depend on core must be rejected, not silently scaffolded into.
func TestAddCmd_RejectsFalsePositiveProject(t *testing.T) {
	dir := t.TempDir()
	gomod := "module github.com/acme/contract-to-cash/core-tools\n\ngo 1.25.8\n\n" +
		"require github.com/spf13/cobra v1.10.2\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	err := runCLI(t, "add", "repository", "customer")
	if err == nil {
		t.Fatal("expected error: project does not depend on core")
	}
	if !strings.Contains(err.Error(), "does not depend on") {
		t.Errorf("error should explain the project does not depend on core; got: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join("internal")); statErr == nil {
		t.Error("no files should be created for a non-core project")
	}
}

// TestAddCmd_PropagatesReadError guards issue #10: a real IO error reading
// go.mod (here, unreadable) must not be swallowed into the friendly
// "no go.mod in the current directory" message.
func TestAddCmd_PropagatesReadError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: file mode permission checks do not apply")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(path, []byte("module github.com/example/svc\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
	t.Chdir(dir)

	err := runCLI(t, "add", "repository", "customer")
	if err == nil {
		t.Fatal("expected error for unreadable go.mod")
	}
	if strings.Contains(err.Error(), "no go.mod in the current directory") {
		t.Errorf("read error must not be reported as a missing go.mod; got: %v", err)
	}
}

// TestAddCmd_RejectsProjectWithoutCore guards that a go.mod that does not
// depend on contract-to-cash/core is rejected.
func TestAddCmd_RejectsProjectWithoutCore(t *testing.T) {
	dir := t.TempDir()
	gomod := "module github.com/example/unrelated\n\ngo 1.25.8\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	err := runCLI(t, "add", "repository", "customer")
	if err == nil {
		t.Fatal("expected error in a project without a core dependency")
	}
	if !strings.Contains(err.Error(), "contract-to-cash/core") {
		t.Errorf("error should mention the missing core dependency; got: %v", err)
	}
}

// TestAddGatewayCmd_UnsupportedMethod guards that --methods rejects values
// outside the wizard's allow list (core's port.PaymentMethodType subset).
func TestAddGatewayCmd_UnsupportedMethod(t *testing.T) {
	chdirProject(t)

	err := runCLI(t, "add", "gateway", "acme", "--methods", "credit_card,bitcoin")
	if err == nil {
		t.Fatal("expected error for an unsupported payment method")
	}
	if !strings.Contains(err.Error(), "bitcoin") {
		t.Errorf("error should mention the rejected method; got: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join("internal", "infrastructure", "gateway_acme.go")); statErr == nil {
		t.Error("no gateway file should be created when a method is invalid")
	}
}
