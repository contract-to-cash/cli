package scaffold

import (
	"strings"
	"testing"
)

// TestInitGoMod_GoDirectiveMatchesCore guards that scaffolded projects declare a
// Go version new enough for contract-to-cash/core. core requires go >= 1.25.x, so
// a generated `go 1.24` directive makes `go build`/`go mod tidy` fail under
// GOTOOLCHAIN=local.
func TestInitGoMod_GoDirectiveMatchesCore(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		CoreModule:  "github.com/contract-to-cash/core",
		CoreVersion: "v0.1.0",
	}
	out, err := Render("templates/init/go.mod.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := string(out)
	if strings.Contains(got, "go 1.24") {
		t.Errorf("generated go.mod declares go 1.24, which is older than core's requirement; got:\n%s", got)
	}
	if !strings.Contains(got, "go 1.25") {
		t.Errorf("generated go.mod should declare go 1.25; got:\n%s", got)
	}
}

func TestValidateModulePath(t *testing.T) {
	valid := []string{
		"github.com/example/svc",
		"github.com/my-svc",
		"example.com/acme/billing",
		"gopkg.in/yaml.v2",
	}
	for _, p := range valid {
		if err := ValidateModulePath(p); err != nil {
			t.Errorf("ValidateModulePath(%q) = %v, want nil", p, err)
		}
	}

	invalid := []string{
		"",                     // empty
		"example.com/foo bar",  // space -> corrupts go.mod module directive
		"example.com/foo\nbar", // newline
		"example.com/Foo!",     // invalid char
		"-badstart",
	}
	for _, p := range invalid {
		if err := ValidateModulePath(p); err == nil {
			t.Errorf("ValidateModulePath(%q) = nil, want error", p)
		}
	}
}

func TestValidateCoreVersion(t *testing.T) {
	valid := []string{"", "latest", "v0.1.0", "v1.2.3", "v0.3.0-rc.1"}
	for _, v := range valid {
		if err := ValidateCoreVersion(v); err != nil {
			t.Errorf("ValidateCoreVersion(%q) = %v, want nil", v, err)
		}
	}

	invalid := []string{"0.1.0", "abc", "v0.1.0 broken", "latest\n", "1.2.3-beta"}
	for _, v := range invalid {
		if err := ValidateCoreVersion(v); err == nil {
			t.Errorf("ValidateCoreVersion(%q) = nil, want error", v)
		}
	}
}

func TestInitData_CoreRequire(t *testing.T) {
	cases := map[string]string{
		"":       CompatibleCoreVersion,
		"latest": CompatibleCoreVersion,
		"v0.3.0": "v0.3.0",
		"v1.2.3": "v1.2.3",
	}
	for in, want := range cases {
		d := &InitData{CoreVersion: in}
		if got := d.CoreRequire(); got != want {
			t.Errorf("CoreRequire(CoreVersion=%q) = %q, want %q", in, got, want)
		}
	}
}

// TestInitGoMod_CorePathReplace guards the --core-path behavior: when a local
// core checkout is provided, the generated go.mod must contain a replace
// directive pointing at it so local core changes are picked up without
// publishing a new version.
func TestInitGoMod_CorePathReplace(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		CoreModule:  "github.com/contract-to-cash/core",
		CoreVersion: "latest",
		CorePath:    "/opt/src/core",
	}
	out, err := Render("templates/init/go.mod.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, `replace github.com/contract-to-cash/core => "/opt/src/core"`) {
		t.Errorf("go.mod should contain a replace directive for CorePath; got:\n%s", got)
	}
}

// TestInitGoMod_CorePathReplaceQuoting guards that the replace path is always
// emitted as a quoted go.mod string token. An unquoted path containing a space
// splits into two tokens and the generated go.mod silently fails to parse.
func TestInitGoMod_CorePathReplaceQuoting(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		CoreModule:  "github.com/contract-to-cash/core",
		CoreVersion: "latest",
		CorePath:    "/opt/src/my core/check out",
	}
	out, err := Render("templates/init/go.mod.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, `replace github.com/contract-to-cash/core => "/opt/src/my core/check out"`) {
		t.Errorf("go.mod should quote the replace path so paths with spaces stay a single token; got:\n%s", got)
	}
}

// TestInitGoMod_NoCorePathNoReplace guards that without --core-path the
// generated go.mod contains no replace directive.
func TestInitGoMod_NoCorePathNoReplace(t *testing.T) {
	data := &InitData{
		ServiceName: "svc",
		ModulePath:  "github.com/example/svc",
		CoreModule:  "github.com/contract-to-cash/core",
		CoreVersion: "latest",
	}
	out, err := Render("templates/init/go.mod.tmpl", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if strings.Contains(string(out), "replace ") {
		t.Errorf("go.mod should not contain a replace directive without CorePath; got:\n%s", out)
	}
}

// TestInitGoMod_NoLatestVersion guards that the core require line never contains
// the literal "latest", which is not a valid module version and makes every go
// command fail to parse the generated go.mod.
func TestInitGoMod_NoLatestVersion(t *testing.T) {
	for _, ver := range []string{"latest", ""} {
		data := &InitData{
			ServiceName: "svc",
			ModulePath:  "github.com/example/svc",
			CoreModule:  "github.com/contract-to-cash/core",
			CoreVersion: ver,
		}
		out, err := Render("templates/init/go.mod.tmpl", data)
		if err != nil {
			t.Fatalf("Render(%q) failed: %v", ver, err)
		}
		got := string(out)
		if strings.Contains(got, "core latest") {
			t.Errorf("CoreVersion=%q: go.mod contains invalid version 'latest':\n%s", ver, got)
		}
		if !strings.Contains(got, "core "+CompatibleCoreVersion) {
			t.Errorf("CoreVersion=%q: expected fallback to %s; got:\n%s", ver, CompatibleCoreVersion, got)
		}
	}
}
