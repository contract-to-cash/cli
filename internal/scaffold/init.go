package scaffold

import (
	"fmt"
	"path/filepath"
	"strconv"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

// InitData holds template data for the init command.
type InitData struct {
	ServiceName   string
	ModulePath    string
	CoreModule    string
	CoreVersion   string
	CorePath      string // absolute path to a local core checkout; emits a go.mod replace directive when set
	Currency      string // currency code for generated code (e.g. "JPY"); defaults to JPY when empty
	Port          string
	ContractTypes []string // "subscription", "usage-based", "one-time"
	BillingCycles []string // "monthly", "yearly", "weekly", "daily"
	PricingModels []string // "flat", "usage", "tiered-graduated", "tiered-volume"
	Plugins       []string // plugin group keys from prompt
	WithDocker    bool
}

// CoreRequire returns the version to pin contract-to-cash/core to in the
// generated go.mod. "latest" is not a valid module version (it makes every go
// command fail to parse go.mod), so an empty or "latest" value falls back to the
// templates' known-compatible pinned version.
func (d *InitData) CoreRequire() string {
	if d.CoreVersion == "" || d.CoreVersion == "latest" {
		return CompatibleCoreVersion
	}
	return d.CoreVersion
}

// ValidateModulePath reports whether path is a well-formed Go module path.
// The value is interpolated verbatim into the generated go.mod `module`
// directive, so an unchecked value (e.g. one containing a space or newline)
// produces a go.mod that no go command can parse. module.CheckPath is the
// canonical validator the toolchain itself uses.
func ValidateModulePath(path string) error {
	if path == "" {
		return fmt.Errorf("module path must not be empty")
	}
	if err := module.CheckPath(path); err != nil {
		return fmt.Errorf("invalid module path %q: %w", path, err)
	}
	return nil
}

// ValidateCoreVersion reports whether v is an acceptable --core-version value.
// It accepts "latest" and the empty string (both fall back to
// CompatibleCoreVersion in CoreRequire) or a valid semantic version carrying a
// leading "v" (e.g. v0.1.0). Anything else — a bare "0.1.0", whitespace, or a
// newline — would corrupt the generated go.mod require block.
func ValidateCoreVersion(v string) error {
	if v == "" || v == "latest" {
		return nil
	}
	if !semver.IsValid(v) {
		return fmt.Errorf("invalid core version %q: must be \"latest\" or a valid semantic version with a leading 'v' (e.g. v0.1.0)", v)
	}
	return nil
}

// CorePathQuoted returns CorePath as a double-quoted go.mod string token.
// An unquoted path containing a space silently splits into two tokens and the
// generated go.mod no longer parses. The modfile parser unquotes string
// tokens with Go string syntax (strconv.Unquote), so strconv.Quote produces
// exactly the right escaping for any path (spaces, quotes, backslashes, ...).
func (d *InitData) CorePathQuoted() string {
	return strconv.Quote(d.CorePath)
}

// HasContractType checks if a contract type was selected.
func (d *InitData) HasContractType(t string) bool {
	for _, ct := range d.ContractTypes {
		if ct == t {
			return true
		}
	}
	return false
}

// HasPricingModel checks if a pricing model was selected.
func (d *InitData) HasPricingModel(m string) bool {
	for _, pm := range d.PricingModels {
		if pm == m {
			return true
		}
	}
	return false
}

// HasPlugin checks if a plugin group was selected.
func (d *InitData) HasPlugin(p string) bool {
	for _, pl := range d.Plugins {
		if pl == p {
			return true
		}
	}
	return false
}

// GeneratedPluginNames returns the plugin file/type base names for the selected
// plugin groups that actually produce a plugin under internal/plugin (i.e. groups
// with at least one hook). Init generates a `New<toCamel(name)>Plugin` constructor
// for each; the infrastructure template threads these names into real
// registry.Register calls so wizard-selected plugins are wired, not dead code.
// The order mirrors data.Plugins so registration order is deterministic.
func (d *InitData) GeneratedPluginNames() []string {
	var names []string
	for _, pg := range d.Plugins {
		if len(pluginGroupHooks(pg)) == 0 {
			continue
		}
		names = append(names, pluginGroupName(pg))
	}
	return names
}

type initFile struct {
	tmpl      string // template path relative to templates/
	output    string // output path relative to project root
	condition func(*InitData) bool
}

var initFiles = []initFile{
	{"templates/init/go.mod.tmpl", "go.mod", nil},
	{"templates/init/main.go.tmpl", "main.go", nil},
	{"templates/init/cmd_root.go.tmpl", "cmd/root.go", nil},
	{"templates/init/cmd_serve.go.tmpl", "cmd/serve.go", nil},
	{"templates/init/config.go.tmpl", "internal/config/config.go", nil},
	{"templates/init/handler.go.tmpl", "internal/handler/handler.go", nil},
	{"templates/init/infrastructure.go.tmpl", "internal/infrastructure/setup.go", nil},
	{"templates/init/Makefile.tmpl", "Makefile", nil},
	{"templates/init/Dockerfile.tmpl", "Dockerfile", func(d *InitData) bool { return d.WithDocker }},
	{"templates/init/gitignore.tmpl", ".gitignore", nil},
	{"templates/init/README.md.tmpl", "README.md", nil},
}

// Init scaffolds a new service project.
func Init(outputDir string, data *InitData) error {
	for _, f := range initFiles {
		if f.condition != nil && !f.condition(data) {
			continue
		}
		outPath := filepath.Join(outputDir, f.output)
		if err := RenderAndWrite(f.tmpl, outPath, data, false); err != nil {
			return fmt.Errorf("scaffold %s: %w", f.output, err)
		}
		fmt.Printf("  created %s\n", f.output)
	}

	// Generate selected plugins
	for _, pg := range data.Plugins {
		hooks := pluginGroupHooks(pg)
		if len(hooks) > 0 {
			name := pluginGroupName(pg)
			if err := AddPlugin(outputDir, name, hooks, WithPluginCurrency(data.Currency)); err != nil {
				return fmt.Errorf("scaffold plugin %s: %w", name, err)
			}
		}
	}

	return nil
}

// pluginGroupHooks maps a plugin group key to its hook names.
func pluginGroupHooks(group string) []string {
	switch group {
	case "tax":
		return []string{"tax"}
	case "discount":
		return []string{"discount"}
	case "contract-lifecycle":
		return []string{"contract-activate", "contract-suspend", "contract-resume", "contract-cancel"}
	case "payment-hooks":
		return []string{"before-charge", "after-charge", "payment-failed"}
	case "metrics":
		return []string{"invoice-issued", "payment-processed", "contract-change"}
	case "invoice-lifecycle":
		return []string{"invoice-lifecycle"}
	case "credit-notes":
		return []string{"credit-note-issued", "invoice-revised"}
	}
	return nil
}

// pluginGroupName maps a plugin group key to a plugin file name.
func pluginGroupName(group string) string {
	switch group {
	case "tax":
		return "tax"
	case "discount":
		return "discount"
	case "contract-lifecycle":
		return "lifecycle"
	case "payment-hooks":
		return "payment"
	case "metrics":
		return "metrics"
	case "invoice-lifecycle":
		return "invoice-lifecycle"
	case "credit-notes":
		return "credit-notes"
	}
	return group
}
