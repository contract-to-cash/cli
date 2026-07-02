package scaffold

import (
	"fmt"
	"path/filepath"
	"strings"
)

// PluginData holds template data for the add plugin command.
type PluginData struct {
	Name        string
	Hooks       []HookMeta
	Currency    string          // shared.Currency constant suffix, e.g. "JPY"
	NeedsImport map[string]bool // "contract", "invoice", "payment", "shared"
}

// PluginOption customizes AddPlugin output.
type PluginOption func(*PluginData)

// WithPluginCurrency sets the currency used in generated money-returning hook
// stubs. Empty falls back to DefaultCurrency.
func WithPluginCurrency(currency string) PluginOption {
	return func(d *PluginData) { d.Currency = currency }
}

// AddPlugin scaffolds a new plugin in the current project.
func AddPlugin(projectDir string, name string, hookNames []string, opts ...PluginOption) error {
	hooks := make([]HookMeta, 0, len(hookNames))
	needsImport := make(map[string]bool)
	seen := make(map[string]bool)

	for _, hn := range hookNames {
		h := HookByName(hn)
		if h == nil {
			return fmt.Errorf("unknown hook %q; valid hooks: %s", hn, strings.Join(HookNames(), ", "))
		}
		if seen[h.Name] {
			continue // a hook repeated in --hooks must not emit duplicate methods
		}
		seen[h.Name] = true
		hooks = append(hooks, *h)
		for _, ig := range h.ImportGroups {
			needsImport[ig] = true
		}
	}

	data := &PluginData{
		Name:        name,
		Hooks:       hooks,
		NeedsImport: needsImport,
	}
	for _, opt := range opts {
		opt(data)
	}
	currency, err := NormalizeCurrency(data.Currency)
	if err != nil {
		return err
	}
	data.Currency = currency

	pluginDir := filepath.Join(projectDir, "internal", "plugin")

	files := []struct {
		tmpl   string
		output string
	}{
		{"templates/plugin/plugin.go.tmpl", filepath.Join(pluginDir, name+".go")},
		{"templates/plugin/plugin_test.go.tmpl", filepath.Join(pluginDir, name+"_test.go")},
	}

	for _, f := range files {
		if err := RenderAndWrite(f.tmpl, f.output, data, false); err != nil {
			return fmt.Errorf("scaffold plugin %s: %w", f.output, err)
		}
		rel, _ := filepath.Rel(projectDir, f.output)
		fmt.Printf("  created %s\n", rel)
	}
	return nil
}
