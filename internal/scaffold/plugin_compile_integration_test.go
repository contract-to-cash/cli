package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// corePathOrSkip returns an absolute path to a local contract-to-cash/core
// checkout from C2C_CORE_PATH, or skips the test.
func corePathOrSkip(t *testing.T) string {
	t.Helper()
	corePath := os.Getenv("C2C_CORE_PATH")
	if corePath == "" {
		t.Skip("set C2C_CORE_PATH to a local contract-to-cash/core checkout to run this test")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}
	abs, err := filepath.Abs(corePath)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// goBuild runs `go build ./...` in dir and fails the test with the compiler
// output if it does not compile.
func goBuild(t *testing.T, dir string) {
	t.Helper()
	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("generated code failed to compile against core:\n%s", out)
	}
}

// TestPluginCompilesAgainstCore generates a plugin implementing *every* hook and
// type-checks it against a real contract-to-cash/core checkout. Covering all
// hooks (not a curated subset) is what catches receiver/parameter collisions and
// signature drift. Skipped unless C2C_CORE_PATH is set.
//
//	C2C_CORE_PATH=/path/to/core go test ./internal/scaffold/ -run CompilesAgainstCore
func TestPluginCompilesAgainstCore(t *testing.T) {
	abs := corePathOrSkip(t)

	dir := t.TempDir()
	gomod := "module example.com/plugincompile\n\ngo 1.25.8\n\n" +
		"require github.com/contract-to-cash/core v0.0.0\n\n" +
		"replace github.com/contract-to-cash/core => " + abs + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := AddPlugin(dir, "demo", HookNames()); err != nil {
		t.Fatalf("AddPlugin returned error: %v", err)
	}
	goBuild(t, dir)
}

// TestComponentsCompilesAgainstCore type-checks generated gateways and
// repositories against core. The gateway's `var _ port.PaymentGateway = ...`
// conformance only fires at compile time, so this guards against drift in core's
// PaymentGateway interface. Skipped unless C2C_CORE_PATH is set.
func TestComponentsCompilesAgainstCore(t *testing.T) {
	abs := corePathOrSkip(t)

	dir := t.TempDir()
	gomod := "module example.com/components\n\ngo 1.25.8\n\n" +
		"require github.com/contract-to-cash/core v0.0.0\n\n" +
		"replace github.com/contract-to-cash/core => " + abs + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := AddGateway(dir, "acme", []string{"credit_card", "bank_transfer"}); err != nil {
		t.Fatalf("AddGateway returned error: %v", err)
	}
	if err := AddRepository(dir, "customer"); err != nil {
		t.Fatalf("AddRepository returned error: %v", err)
	}
	goBuild(t, dir)
}

// TestInitCompilesAgainstCore scaffolds full service projects and type-checks the
// generated infrastructure wiring (service.NewBillingService, inmemory repos) and
// every selected plugin against a real core checkout. Skipped unless C2C_CORE_PATH
// is set.
func TestInitCompilesAgainstCore(t *testing.T) {
	abs := corePathOrSkip(t)

	cases := map[string]*InitData{
		"subscription": {
			ServiceName:   "sub-svc",
			ModulePath:    "example.com/subsvc",
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   "latest",
			Port:          "8080",
			ContractTypes: []string{"subscription"},
			PricingModels: []string{"flat"},
		},
		"full-usage-based": {
			ServiceName:   "full-svc",
			ModulePath:    "example.com/fullsvc",
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   "latest",
			Port:          "9090",
			ContractTypes: []string{"subscription", "usage-based", "one-time"},
			PricingModels: []string{"flat", "usage"},
			Plugins:       []string{"tax", "discount", "contract-lifecycle", "payment-hooks", "metrics", "invoice-lifecycle", "credit-notes"},
			WithDocker:    true,
		},
		"one-time-only": {
			ServiceName:   "ot-svc",
			ModulePath:    "example.com/otsvc",
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   "latest",
			Port:          "8080",
			ContractTypes: []string{"one-time"},
			PricingModels: []string{"flat"},
		},
		"usage-only": {
			ServiceName:   "uo-svc",
			ModulePath:    "example.com/uosvc",
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   "latest",
			Port:          "8080",
			ContractTypes: []string{"usage-based"},
			PricingModels: []string{"usage"},
		},
		"empty-contract-types": {
			ServiceName:   "e-svc",
			ModulePath:    "example.com/esvc",
			CoreModule:    "github.com/contract-to-cash/core",
			CoreVersion:   "latest",
			Port:          "8080",
			ContractTypes: []string{},
			PricingModels: []string{},
		},
	}

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := Init(dir, data); err != nil {
				t.Fatalf("Init returned error: %v", err)
			}
			// Point the generated module at the local core checkout.
			gomodPath := filepath.Join(dir, "go.mod")
			f, err := os.OpenFile(gomodPath, os.O_APPEND|os.O_WRONLY, 0o644)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.WriteString("\nreplace github.com/contract-to-cash/core => " + abs + "\n"); err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			goBuild(t, dir)
		})
	}
}
